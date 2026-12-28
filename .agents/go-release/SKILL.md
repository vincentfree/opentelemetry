---
name: go-release
description: Plan and release changed Go modules from main using this repository's independent Git tag conventions; use when asked to assess, prepare, or publish a module release.
---

# Release Go modules

Use the repository script as the source of truth for module discovery, changed-file ownership, stable tag history, and version suggestions. Modules are independent: a release may contain one module or any group of changed modules.

## Procedure

1. Preview the merged `origin/main` history:

   ```sh
   python3 scripts/go_release.py
   ```

   The preview compares each module's own files with its latest stable tag, excluding nested modules. It suggests a patch version by default; `--bump minor` requests minor suggestions. A module with no stable tag starts at `v0.1.0`. Review every changed module, its diff, and whether dependent modules need to ship together.

2. Select all suggested modules or a comma-separated subset using module directory paths (`.` names the root module). The script rejects a selection that is unknown or unchanged. A release runs `go build -v ./...` and `go test -v ./...` in every selected module, then creates annotated tags and pushes them in one atomic Git push.

3. Publish only after explicit human approval. For a local release, use `--release` and the selected module list, for example:

   ```sh
   python3 scripts/go_release.py --release --modules otelslog,otelzerolog
   ```

   The release command fetches `origin/main` and tags, and requires a clean worktree with `HEAD` exactly equal to the freshly fetched remote `main`. Run the preview first so the proposed versions and module set are reviewed before invoking `--release`.

4. Alternatively, run **Go module release** from GitHub Actions on `main`. `preview` is the default mode; choose `release` only after reviewing a preview. An empty module list selects all changed modules. The workflow invokes this same script and grants tag-push permission only to the release job.

## Release rules

- Root module tags use `vX.Y.Z`. Nested modules use `<module-directory>/vX.Y.Z`, matching the existing Git tags. Only stable semantic versions participate in suggestions; prereleases and major-version path transitions require a separate manual release.
- A module is changed only when files it owns differ from its latest stable tag. Ownership goes to the deepest containing module, so changes under nested modules do not independently count as changes to their parent module.
- Version suggestions are conservative: patch by default or minor when requested. Review API compatibility and adjust the release decision before publishing; the script does not infer a major bump.
- Modules with local `replace` directives are built and tested against this checkout. Downstream users resolve published module versions instead, so review dependency tags and release related modules together when the API or required version changes.
- The script never updates `VERSIONS.md`; Git tags are authoritative. Update version documentation separately if the release requires it.
