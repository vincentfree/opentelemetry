"""Integration tests for the Go module release planner and publisher."""

from __future__ import annotations

import os
import subprocess
import tempfile
import unittest
from pathlib import Path


SCRIPT = Path(__file__).with_name("go_release.py").resolve()


class ReleaseScriptTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temporary_directory = tempfile.TemporaryDirectory()
        self.root = Path(self.temporary_directory.name) / "repo"
        self.root.mkdir()
        self.git("init", "--initial-branch=main", check=True)
        self.git("config", "user.name", "Release Test")
        self.git("config", "user.email", "release-test@example.com")
        self.git("config", "tag.gpgSign", "false")
        self.git("config", "commit.gpgSign", "false")

    def tearDown(self) -> None:
        self.temporary_directory.cleanup()

    def git(self, *args: str, check: bool = True, cwd: Path | None = None) -> subprocess.CompletedProcess[str]:
        result = subprocess.run(
            ["git", *args], cwd=cwd or self.root, text=True,
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False,
        )
        if check and result.returncode:
            self.fail(f"git {' '.join(args)} failed: {result.stderr}")
        return result

    def commit(self, message: str) -> str:
        self.git("add", "-A")
        self.git("commit", "-m", message)
        return self.git("rev-parse", "HEAD").stdout.strip()

    def write_module(self, directory: str, package: str) -> None:
        module_path = "example.test/root" if not directory else f"example.test/root/{directory}"
        module_dir = self.root / directory
        module_dir.mkdir(parents=True, exist_ok=True)
        (module_dir / "go.mod").write_text(f"module {module_path}\n\ngo 1.20\n")
        (module_dir / "package.go").write_text(f"package {package}\n\nconst Value = 1\n")

    def add_tag(self, tag: str, commit: str) -> None:
        self.git("tag", "-a", tag, commit, "-m", tag)

    def invoke(self, *args: str, env: dict[str, str] | None = None) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            ["python3", str(SCRIPT), *args], cwd=self.root, text=True,
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False, env=env,
        )

    def make_base(self) -> str:
        self.write_module("", "root")
        self.write_module("a", "a")
        self.write_module("a/nested", "nested")
        return self.commit("initial modules")

    def test_discovers_root_and_nested_ownership_and_sorts_semver_tags(self) -> None:
        initial = self.make_base()
        self.add_tag("v0.0.9", initial)
        self.add_tag("v0.0.10", initial)
        self.add_tag("a/v0.1.0", initial)
        self.add_tag("a/nested/v0.1.0", initial)
        (self.root / "package.go").write_text("package root\n\nconst Value = 2\n")
        (self.root / "a/package.go").write_text("package a\n\nconst Value = 2\n")
        (self.root / "a/nested/package.go").write_text("package nested\n\nconst Value = 2\n")
        base = self.commit("change a")

        result = self.invoke("--base", base)

        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn(".: v0.0.10 -> v0.0.11", result.stdout)
        self.assertIn("a: a/v0.1.0 -> a/v0.1.1 (1 changed file(s))", result.stdout)
        self.assertIn("a/nested: a/nested/v0.1.0 -> a/nested/v0.1.1", result.stdout)

    def test_untagged_module_gets_initial_version_and_minor_suggestion(self) -> None:
        initial = self.make_base()
        self.add_tag("v0.0.1", initial)
        (self.root / "a/package.go").write_text("package a\n\nconst Value = 2\n")
        self.write_module("newmod", "newmod")
        base = self.commit("change and add module")

        result = self.invoke("--base", base, "--bump", "minor")

        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("newmod: no stable tag -> newmod/v0.1.0", result.stdout)
        self.assertIn("a: no stable tag -> a/v0.1.0", result.stdout)

    def test_explicit_unchanged_or_unknown_selection_fails(self) -> None:
        initial = self.make_base()
        self.add_tag("v0.0.1", initial)
        self.add_tag("a/v0.1.0", initial)
        self.add_tag("a/nested/v0.1.0", initial)
        (self.root / "a/package.go").write_text("package a\n\nconst Value = 2\n")
        base = self.commit("change a")

        unchanged = self.invoke("--base", base, "--modules", "a/nested")
        unknown = self.invoke("--base", base, "--modules", "missing")

        self.assertNotEqual(unchanged.returncode, 0)
        self.assertIn("unknown or unchanged", unchanged.stderr)
        self.assertNotEqual(unknown.returncode, 0)
        self.assertIn("unknown or unchanged", unknown.stderr)

    def test_preview_ignores_uncommitted_worktree_changes(self) -> None:
        initial = self.make_base()
        self.add_tag("v0.0.1", initial)
        self.add_tag("a/v0.1.0", initial)
        self.add_tag("a/nested/v0.1.0", initial)
        (self.root / "package.go").write_text("package root\n\nconst Value = 2\n")
        base = self.commit("change root")
        (self.root / "a/package.go").write_text("package a\n\nconst Value = 2\n")

        result = self.invoke("--base", base)

        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn(".: v0.0.1 -> v0.0.2", result.stdout)
        self.assertNotIn("a: a/", result.stdout)

    def test_incompatible_stable_tag_history_is_rejected(self) -> None:
        initial = self.make_base()
        self.add_tag("v0.0.1", initial)
        self.add_tag("a/v0.1.0", initial)
        self.add_tag("a/nested/v0.1.0", initial)
        self.git("checkout", "-b", "side")
        (self.root / "a/package.go").write_text("package a\n\nconst Value = 2\n")
        side = self.commit("side change")
        self.add_tag("a/v0.2.0", side)
        self.git("checkout", "main")
        (self.root / "package.go").write_text("package root\n\nconst Value = 2\n")
        base = self.commit("main change")

        result = self.invoke("--base", base)

        self.assertNotEqual(result.returncode, 0)
        self.assertIn("not an ancestor", result.stderr)

    def setup_remote(self, changed_modules: tuple[str, ...] = ("a", "a/nested")) -> Path:
        initial = self.make_base()
        self.add_tag("v0.0.1", initial)
        self.add_tag("a/v0.1.0", initial)
        self.add_tag("a/nested/v0.1.0", initial)
        remote = Path(self.temporary_directory.name) / "remote.git"
        self.git("init", "--bare", str(remote), cwd=Path(self.temporary_directory.name))
        self.git("remote", "add", "origin", str(remote))
        self.git("push", "-u", "origin", "main")
        self.git("push", "origin", "--tags")
        for module in changed_modules:
            source = self.root / module / "package.go"
            source.write_text(source.read_text().replace("Value = 1", "Value = 2"))
        self.commit("release changes")
        self.git("push", "origin", "main")
        return remote

    def fake_go(self) -> tuple[Path, dict[str, str]]:
        directory = Path(self.temporary_directory.name) / "bin"
        directory.mkdir(exist_ok=True)
        executable = directory / "go"
        executable.write_text("#!/bin/sh\nexit 0\n")
        executable.chmod(0o755)
        env = os.environ.copy()
        env["PATH"] = str(directory) + os.pathsep + env["PATH"]
        return executable, env

    def test_release_creates_and_pushes_selected_tags_atomically(self) -> None:
        remote = self.setup_remote()
        _, env = self.fake_go()

        result = self.invoke("--release", "--modules", "a,a/nested", env=env)

        self.assertEqual(result.returncode, 0, result.stderr)
        listed = self.git("ls-remote", "--tags", str(remote), cwd=self.root).stdout
        self.assertIn("refs/tags/a/v0.1.1", listed)
        self.assertIn("refs/tags/a/nested/v0.1.1", listed)
        self.assertIn("Published tags atomically", result.stdout)

    def test_atomic_push_failure_publishes_no_partial_tags(self) -> None:
        remote = self.setup_remote()
        hook = remote / "hooks/pre-receive"
        hook.write_text(
            "#!/bin/sh\nwhile read old new ref; do\n"
            "  case \"$ref\" in refs/tags/a/nested/v0.1.1) exit 1;; esac\n"
            "done\nexit 0\n"
        )
        hook.chmod(0o755)
        _, env = self.fake_go()

        result = self.invoke("--release", "--modules", "a,a/nested", env=env)

        self.assertNotEqual(result.returncode, 0)
        listed = self.git("ls-remote", "--tags", str(remote), cwd=self.root).stdout
        self.assertNotIn("refs/tags/a/v0.1.1", listed)
        self.assertNotIn("refs/tags/a/nested/v0.1.1", listed)
        local_tags = self.git("tag", "--list").stdout
        self.assertNotIn("a/v0.1.1", local_tags)
        self.assertNotIn("a/nested/v0.1.1", local_tags)

    def test_release_requires_a_clean_checkout(self) -> None:
        self.setup_remote()
        (self.root / "a/package.go").write_text("package a\n\nconst Value = 3\n")

        result = self.invoke("--release", "--modules", "a")

        self.assertNotEqual(result.returncode, 0)
        self.assertIn("clean working tree", result.stderr)

    def test_release_requires_head_to_match_fresh_remote_main(self) -> None:
        remote = self.setup_remote(changed_modules=("a",))
        clone = Path(self.temporary_directory.name) / "advance"
        self.git("clone", "--branch", "main", str(remote), str(clone), cwd=Path(self.temporary_directory.name))
        self.git("config", "user.name", "Release Test", cwd=clone)
        self.git("config", "user.email", "release-test@example.com", cwd=clone)
        (clone / "main-only.txt").write_text("advance remote main\n")
        self.git("add", "main-only.txt", cwd=clone)
        self.git("commit", "-m", "advance remote main", cwd=clone)
        self.git("push", "origin", "HEAD:refs/heads/main", cwd=clone)

        result = self.invoke("--release", "--modules", "a")

        self.assertNotEqual(result.returncode, 0)
        self.assertIn("HEAD to match the freshly fetched remote main", result.stderr)


if __name__ == "__main__":
    unittest.main()
