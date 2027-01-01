#!/usr/bin/env python3
"""Suggest and safely publish tags for changed Go modules in this repository."""

from __future__ import annotations

import argparse
import dataclasses
import re
import subprocess
import sys
import tempfile
from pathlib import Path
from typing import Sequence


STABLE_VERSION = re.compile(r"v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$")
MODULE_DIRECTIVE = re.compile(r"(?m)^\s*module\s+(\S+)")
LOCAL_REPLACE = re.compile(r"=>\s*(?:\.{1,2}/|/)")


class ReleaseError(Exception):
    """An expected release validation or Git operation failure."""


@dataclasses.dataclass(frozen=True)
class Module:
    path: str
    import_path: str
    go_mod: str

    @property
    def label(self) -> str:
        return self.path or "."

    @property
    def tag_prefix(self) -> str:
        return f"{self.path}/" if self.path else ""


@dataclasses.dataclass(frozen=True)
class Candidate:
    module: Module
    changed_files: tuple[str, ...]
    latest_tag: str | None
    latest_version: tuple[int, int, int] | None
    suggested_tag: str
    local_replace: bool


def git(*args: str, cwd: Path, check: bool = True) -> str:
    result = subprocess.run(
        ["git", *args], cwd=cwd, text=True, stdout=subprocess.PIPE,
        stderr=subprocess.PIPE, check=False,
    )
    if check and result.returncode:
        detail = result.stderr.strip() or result.stdout.strip()
        raise ReleaseError(f"git {' '.join(args)} failed: {detail}")
    return result.stdout.strip()


def repository_root(start: Path) -> Path:
    try:
        return Path(git("rev-parse", "--show-toplevel", cwd=start)).resolve()
    except ReleaseError as error:
        raise ReleaseError("run this command from inside a Git repository") from error


def resolve_commit(ref: str, root: Path) -> str:
    return git("rev-parse", "--verify", f"{ref}^{{commit}}", cwd=root)


def discover_modules(base: str, root: Path) -> list[Module]:
    paths = git("ls-tree", "-r", "--name-only", base, cwd=root).splitlines()
    modules: list[Module] = []
    for path in paths:
        if Path(path).name != "go.mod":
            continue
        content = git("show", f"{base}:{path}", cwd=root)
        match = MODULE_DIRECTIVE.search(content)
        if not match:
            raise ReleaseError(f"cannot find a module directive in {path} at {base}")
        module_dir = "" if path == "go.mod" else path.removesuffix("/go.mod")
        modules.append(Module(module_dir, match.group(1), path))
    if not modules:
        raise ReleaseError(f"no Go modules found at {base}")
    modules.sort(key=lambda module: (module.path.count("/"), module.path))
    return modules


def stable_tags(module: Module, root: Path) -> list[tuple[tuple[int, int, int], str, str]]:
    tags = git("tag", "--list", cwd=root).splitlines()
    result: list[tuple[tuple[int, int, int], str, str]] = []
    prefix = module.tag_prefix
    for tag in tags:
        if not tag.startswith(prefix):
            continue
        version_text = tag[len(prefix):]
        match = STABLE_VERSION.fullmatch(version_text)
        if not match:
            continue
        version = tuple(int(part) for part in match.groups())
        commit = resolve_commit(tag, root)
        result.append((version, tag, commit))
    result.sort(key=lambda entry: entry[0])
    return result


def is_ancestor(ancestor: str, descendant: str, root: Path) -> bool:
    result = subprocess.run(
        ["git", "merge-base", "--is-ancestor", ancestor, descendant],
        cwd=root, text=True, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False,
    )
    if result.returncode not in (0, 1):
        raise ReleaseError(f"git merge-base failed: {result.stderr.strip()}")
    return result.returncode == 0


def check_tag_history(module: Module, tags: list[tuple[tuple[int, int, int], str, str]], base_commit: str, root: Path) -> None:
    previous: tuple[tuple[int, int, int], str, str] | None = None
    for tag in tags:
        version, name, commit = tag
        if not is_ancestor(commit, base_commit, root):
            raise ReleaseError(f"{module.label}: stable tag {name} is not an ancestor of the selected main commit")
        if previous and not is_ancestor(previous[2], commit, root):
            raise ReleaseError(
                f"{module.label}: tag history is incompatible: {previous[1]} does not lead to {name}"
            )
        previous = tag


def bump(version: tuple[int, int, int] | None, kind: str) -> str:
    if version is None:
        return "v0.1.0"
    major, minor, patch = version
    if kind == "minor":
        return f"v{major}.{minor + 1}.0"
    return f"v{major}.{minor}.{patch + 1}"


def candidates(base: str, bump_kind: str, root: Path) -> list[Candidate]:
    base_commit = resolve_commit(base, root)
    modules = discover_modules(base, root)
    changed_by_module: dict[str, list[str]] = {module.path: [] for module in modules}
    histories: dict[str, list[tuple[tuple[int, int, int], str, str]]] = {}
    base_files = git("ls-tree", "-r", "--name-only", base, cwd=root).splitlines()
    for module in modules:
        tags = stable_tags(module, root)
        check_tag_history(module, tags, base_commit, root)
        histories[module.path] = tags
        if tags:
            changed_files = git(
                "diff", "--name-only", "--no-renames", tags[-1][1], base, "--", cwd=root
            ).splitlines()
        else:
            changed_files = base_files
        for path in changed_files:
            owners = [candidate for candidate in modules if not candidate.path or path == candidate.path or path.startswith(candidate.path + "/")]
            if owners:
                owner = max(owners, key=lambda candidate: len(candidate.path))
                if owner.path == module.path:
                    changed_by_module[module.path].append(path)

    result: list[Candidate] = []
    for module in modules:
        changed_files = tuple(sorted(set(changed_by_module[module.path])))
        if not changed_files:
            continue
        tags = histories[module.path]
        latest = tags[-1] if tags else None
        old_version = latest[0] if latest else None
        latest_tag = latest[1] if latest else None
        contents = git("show", f"{base}:{module.go_mod}", cwd=root)
        result.append(Candidate(
            module=module,
            changed_files=changed_files,
            latest_tag=latest_tag,
            latest_version=old_version,
            suggested_tag=f"{module.tag_prefix}{bump(old_version, bump_kind)}",
            local_replace=bool(LOCAL_REPLACE.search(contents)),
        ))
    return result


def select_candidates(all_candidates: list[Candidate], requested: str | None) -> list[Candidate]:
    if not requested:
        return all_candidates
    names = [name.strip() for name in requested.split(",")]
    if any(not name for name in names):
        raise ReleaseError("module selection contains an empty name")
    if len(set(names)) != len(names):
        raise ReleaseError("module selection contains duplicates")
    by_name = {candidate.module.label: candidate for candidate in all_candidates}
    unavailable = sorted(set(names) - set(by_name))
    if unavailable:
        raise ReleaseError(
            "selected module(s) are unknown or unchanged since their latest stable tag: "
            + ", ".join(unavailable)
        )
    return [by_name[name] for name in names]


def show_plan(base: str, base_commit: str, selected: Sequence[Candidate]) -> None:
    print(f"Base: {base} ({base_commit[:12]})")
    if not selected:
        print("No changed Go modules since their latest stable tags; nothing to release.")
        return
    print("Release suggestions (select any changed modules, or release all):")
    for candidate in selected:
        previous = candidate.latest_tag or "no stable tag"
        print(
            f"  {candidate.module.label}: {previous} -> {candidate.suggested_tag} "
            f"({len(candidate.changed_files)} changed file(s))"
        )
    if any(candidate.local_replace for candidate in selected):
        print(
            "NOTE: validation uses this checkout, including local replace directives; "
            "review published dependency versions before releasing."
        )
    print("Module tags are independent; review dependent modules and select them together when needed.")


def validate_release_checkout(remote: str, root: Path) -> tuple[str, str]:
    remote_main = f"refs/remotes/{remote}/main"
    git("fetch", "--tags", remote, f"+refs/heads/main:{remote_main}", cwd=root)
    base_commit = resolve_commit(remote_main, root)
    head = resolve_commit("HEAD", root)
    status = git("status", "--porcelain", "--untracked-files=all", cwd=root)
    if status:
        raise ReleaseError("release requires a clean working tree (tracked and untracked changes are present)")
    if head != base_commit:
        raise ReleaseError("release requires HEAD to match the freshly fetched remote main exactly")
    return remote_main, base_commit


def validate_modules(selected: Sequence[Candidate], root: Path) -> None:
    for candidate in selected:
        module_dir = root / candidate.module.path
        list_command = ("go", "list", "-f", '{{if eq .Name "main"}}main{{end}}', "./...")
        listed = subprocess.run(
            list_command, cwd=module_dir, text=True, stdout=subprocess.PIPE,
            stderr=subprocess.PIPE, check=False,
        )
        if listed.returncode:
            detail = listed.stderr.strip() or listed.stdout.strip()
            raise ReleaseError(f"{' '.join(list_command)} failed for {candidate.module.label}: {detail}")
        if "main" in listed.stdout.splitlines():
            with tempfile.TemporaryDirectory(prefix="go-release-build-") as build_dir:
                build_command = ("go", "build", "-v", "-o", build_dir, "./...")
                print(f"$ {' '.join(build_command)}  (in {candidate.module.label})", flush=True)
                result = subprocess.run(build_command, cwd=module_dir, check=False)
                if result.returncode:
                    raise ReleaseError(f"{' '.join(build_command)} failed for {candidate.module.label}")
        else:
            build_command = ("go", "build", "-v", "./...")
            print(f"$ {' '.join(build_command)}  (in {candidate.module.label})", flush=True)
            result = subprocess.run(build_command, cwd=module_dir, check=False)
            if result.returncode:
                raise ReleaseError(f"{' '.join(build_command)} failed for {candidate.module.label}")

        test_command = ("go", "test", "-v", "./...")
        print(f"$ {' '.join(test_command)}  (in {candidate.module.label})", flush=True)
        result = subprocess.run(test_command, cwd=module_dir, check=False)
        if result.returncode:
            raise ReleaseError(f"{' '.join(test_command)} failed for {candidate.module.label}")


def create_and_push_tags(selected: Sequence[Candidate], base_commit: str, remote: str, root: Path) -> None:
    names = [candidate.suggested_tag for candidate in selected]
    existing = set(git("tag", "--list", cwd=root).splitlines())
    conflicts = sorted(existing.intersection(names))
    if conflicts:
        raise ReleaseError("release tag(s) already exist: " + ", ".join(conflicts))
    created: list[str] = []
    try:
        for candidate in selected:
            tag = candidate.suggested_tag
            git(
                "-c", "tag.gpgSign=false",
                "-c", "user.name=github-actions[bot]",
                "-c", "user.email=41898282+github-actions[bot]@users.noreply.github.com",
                "tag", "-a", tag, base_commit,
                "-m", f"Release {candidate.module.label} {tag}", cwd=root,
            )
            created.append(tag)
        git("push", "--atomic", remote, *created, cwd=root)
    except ReleaseError:
        if created:
            git("tag", "-d", *created, cwd=root, check=False)
        raise
    print("Published tags atomically: " + ", ".join(created))


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", default="origin/main", help="Git ref used for preview (default: origin/main)")
    parser.add_argument("--modules", help="comma-separated module directories; empty means all changed modules")
    parser.add_argument("--bump", choices=("patch", "minor"), default="patch", help="version suggestion (default: patch)")
    parser.add_argument("--release", action="store_true", help="validate and publish tags; this is the explicit approval")
    parser.add_argument("--remote", default="origin", help="Git remote for --release (default: origin)")
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    try:
        root = repository_root(Path.cwd())
        base = args.base
        if args.release:
            base, base_commit = validate_release_checkout(args.remote, root)
        else:
            base_commit = resolve_commit(base, root)
        all_candidates = candidates(base, args.bump, root)
        selected = select_candidates(all_candidates, args.modules)
        show_plan(base, base_commit, selected)
        if not args.release or not selected:
            return 0
        validate_modules(selected, root)
        create_and_push_tags(selected, base_commit, args.remote, root)
        return 0
    except ReleaseError as error:
        print(f"release error: {error}", file=sys.stderr)
        return 1
    except FileNotFoundError as error:
        print(f"release error: required executable not found: {error.filename}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
