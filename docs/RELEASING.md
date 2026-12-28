# CI and releases

## What runs when

Contributor CI and releases are separate pipelines that share only `lint.yml`, `checks.yml` and `build.yml`.

| Event | What runs |
|---|---|
| Push to a branch with no open PR | Lint, then, only when it passes, package on Windows, Linux and macOS, with no smoke test. Test builds appear under Actions, the run, Artifacts, for 14 days, one file per platform with no extra zip around it, and never look for updates. Run the local checks in `CLAUDE.md` yourself. |
| Draft PR commit | The same lint and packaging. |
| Commit on a PR that is ready for review, manual CI run | Lint first; only when it passes, the tests on all three systems, a build with clang-tidy and warnings as errors, packaging and a smoke test on all three systems. |
| Merge or push to `main` | Nothing, unless it releases (below). |
| Only docs changed (`docs/`, root `*.md`, `LICENSE`) | Nothing. |
| A release starts (below) | All the checks again, then packaging, then publishing. |

`ci-ok` summarises PR CI. It is the status to require on PRs, and it keeps working
when the jobs behind it change. Requiring it takes repo admin access. Branch pushes
never report it, so a commit has one result for it. Opening a PR on a commit that was
already pushed builds that commit a second time; later pushes build once.

## Layout

- `.github/workflows/ci.yml` chooses the checks for PRs; `branch-build.yml` packages branches with no open PR.
- `.github/workflows/lint.yml` checks the format; `checks.yml` runs it, then the tests and clang-tidy; `build.yml` makes
  the packages. Every build waits for lint, so that a mistake in the format starts nothing slower.
- `.github/workflows/release.yml` publishes.
- `.github/actions/setup-build` installs Qt and the compilers. It is the one place where CI's versions are set. Windows
  uses Qt's llvm-mingw 22, Linux the clang of AlmaLinux 9 with libstdc++ 14, macOS the clang in Xcode.
- `scripts/package.sh build|pack|smoke` is the one way to a package, also at home.
- Linux is built in a container with AlmaLinux 9, so that the packages start on every distribution that Qt 6.12 supports.
  `build.yml` then starts the AppImage on Ubuntu 22.04, Debian 12 and Fedora, and makes the Flatpak out of it.
- `packaging/release-assets.txt` lists every file a release publishes.

## Libraries from outside

CMake downloads aolib, QtKeychain, libpng and QtApng, each with a fixed version and SHA-256, and applies the patches in
`third_party/apng` to the last two. The build stops when a patch did not go in, so CI and releases always have them.
Nothing checks these versions for known security holes: look at their releases before
one of ours.

## Cutting a release

Normally, add a `## vX.Y.Z - date` section at the top of
`CHANGELOG.md` in a PR. Then use any of these. They all start
the same pipeline:

- **Merge it to `main`.** A CHANGELOG change with a new newest version releases
  right away. Merges that don't touch the file start nothing.
- **Push a tag:** `git tag vX.Y.Z && git push origin vX.Y.Z`.
- **Press the button:** Actions, Release, Run workflow, or
  `gh workflow run release.yml -f version=vX.Y.Z`. Use this for prereleases and retries.

The pipeline runs the checks, builds and signs every platform, checks
the assets against the manifest, uploads them to a draft and publishes it.
Publishing creates the tag, if a pushed tag didn't already.

A stable version must be on `main`. Without a CHANGELOG section it still releases,
with a warning: the notes fall back to the tag annotation, and the program shows
those when it offers the update. A hyphenated
version (`v3.0.0-test.1`) publishes a prerelease and may come from any branch:
only players who turned on pre-releases get it.

The checks run again because a green PR only tested its own merge: several PRs
together may never have run, and a direct push to `main` never ran at all.

## Rules

- **A published version is never replaced.** Fix forward with a new patch version.
- **Retrying:** re-run the failed jobs, or run the workflow again. A failed run leaves at most a draft, which the next attempt replaces.
- **Every platform must build.**
- **Signing** is skipped without certificates, and fails the release if a certificate exists and signing breaks. See `docs/CODE-SIGNING.md`.
- **Who can release:** anyone with write access.

## Asset names

The updater looks for a file by its name (`src/update/release.cpp`). The names are those of AsyncAO 2, so **the first
stable release of this program is offered to every player of AsyncAO 2**, and installed over it on Windows and macOS. A
pre-release is offered to those who turned pre-releases on. There is no way back: this program ignores releases below
2.9.9, and CMake refuses to build one. 2.9.9 stands for the end of AsyncAO 2: it only has pre-releases, and the first
stable version is 3.0.0.

What AsyncAO 2 can install decides how the packages look:

- **Windows:** a zip without folders. Those of the package are in `asyncao.files` in it, which the program unpacks at
  its first start. That name has to sort after `asyncao.exe`.
- **macOS:** a program and a folder `lib`, without links. The program is `packaging/macos-upgrade.sh`, which unpacks the
  app out of `lib` and opens it. New players get the disk image.
- **Linux:** AsyncAO 2 cannot replace its AppImage and opens the release page.
- At most 256 MiB, downloaded within 5 minutes.

AsyncAO 2 is moved into a folder of its own by `src/update/version2.cpp`.

On macOS players of this program update by hand: its updater refuses archives with links, and Qt's frameworks need them.

## Requiring manual approval later

The publish job already runs in the `release` environment. A repo admin can add a
required reviewer there, and every release then waits for that approval before
publishing.
