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

CMake downloads QtKeychain, libpng and QtApng, each with a fixed version and SHA-256, and applies the patches in
`third_party/apng` to the last two. The build stops when a patch did not go in, so CI and releases always have them.
aolib is in `third_party/aolib`. Nothing checks these versions for known security holes: look at their releases before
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
version (`v2.1.0-test.1`) publishes a prerelease and may come from any branch:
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

The updater looks for a file by its name (`src/update/release.cpp`): the Windows zip and the Linux AppImage. The names
have `Qt` in them, so that AsyncAO 2 does not install this program as its own update. A release has to keep them, and
the program has to be at the top of the zip.

On macOS players update by hand: the updater refuses archives with links in them, and Qt's frameworks need links. The
disk image therefore does not have the name that the updater looks for.

## Requiring manual approval later

The publish job already runs in the `release` environment. A repo admin can add a
required reviewer there, and every release then waits for that approval before
publishing.
