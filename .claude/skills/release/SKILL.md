---
name: release
description: Release powerpipe through the shared release workflows - the prep file, the cut and the release PR, the approval, watching the ship (tag, Homebrew, powerpipe.io page, distro test, merge-back), a re-ship, and the hand-over to the Pipes release.
---

# Release powerpipe

powerpipe releases through Turbot's shared release workflows (turbot/shipyard-workflows, called at `v0`). Its whole release
config is `.github/shipyard.yml`, and one fixed workflow, `.github/workflows/shipyard-release.yml`, runs every step. Nobody
types a version, pushes a tag, edits `CHANGELOG.md` or opens a Homebrew or powerpipe.io PR by hand. Every PR into `develop`
that ships carries a `Changelog:` line, and those lines are the release's changelog.

Powerpipe ships two things under one version: the CLI binary, and the dashboard UI built from `ui/dashboard/` and embedded
in it. `make dashboard_assets_archive` builds the UI before goreleaser, in the release PR's results and in the ship build.

## 1. Start and prep

The central weekly start files a prep job (an issue labelled `agent:release`) when a shipped change waits. A person starts
one sooner with the `release:now` label on a PR into `develop`. Dependency bumps alone start nothing, unless one fixes an
advisory.

Write the prep file with the skill the prep job names, for the commit it names. Then a person runs `shipyard-release.yml` on
`develop` with the action `prep`, and `args` one JSON object with the commit (the full id) and the prep file:

```bash
gh workflow run shipyard-release.yml --repo turbot/powerpipe --ref develop \
  -f action=prep -f args="$(jq -cn --arg commit "$COMMIT" --slurpfile prep prep.json '{commit: $commit, prep: $prep[0]}')"
```

The run checks the prep file, then the cut makes `release/<version>` with the CHANGELOG section, and the fleet's release-PR
hook opens the release PR into `main` as the fleet App. Never open it by hand: the tag refuses a release PR from any other
account.

## 2. The release PR

`shipyard-release.yml` tests the candidate (`make release_test`), builds a snapshot, installs it and writes the record. The
record also runs `test-pr.yml` (lint and acceptance) on the PR's head when it has not run there. With a SHIP record, the
record marks the PR ready for review and starts the ask in #powerpipe.
`main` accepts the merge only when the record's `shipyard/release` status passes.
One approver of `turbot/pipelings-release-approvers` approves it. Merge with a merge commit.

## 3. Watch the ship

`shipyard-release.yml` runs on the merge:

```
ship (build at the merge) ──► tag (tag, GitHub Release with the archives)
                                ├──► merge-back (PR from main into develop) ──► announce
                                ├──► homebrew (turbot/homebrew-tap: powerpipe.rb and powerpipe@<version>.rb)
                                ├──► page (turbot/powerpipe.io: content/changelog/powerpipe-cli-v<x-y-z>.md)
                                └──► afterShip: 12 - Test: Linux Distros (Post-release), with the tag
```

```bash
gh run list --repo turbot/powerpipe --workflow shipyard-release.yml --branch main --limit 1
gh release view v{x.y.z} --repo turbot/powerpipe
brew update && brew install turbot/tap/powerpipe && powerpipe --version
```

It is done when Homebrew installs the new version, `powerpipe server` loads a dashboard, and the page is live at
`https://powerpipe.io/changelog/powerpipe-cli-v{x}-{y}-{z}`. A failed `homebrew` or `page` job is finished by running it
again; it writes nothing twice. If the page job passed and the page is still not live, run the `Trigger Vercel deploy (prod)`
workflow in turbot/powerpipe.io from `main`.

**A release merged but not shipped** (the ship job itself is broken): `main` takes only release PRs, so run
`shipyard-release.yml` on `develop` with the action `reship` and `args` `{"commit": "<tip of main>", "reship": "X.Y.Z",
"fixes": "<sha> <sha>"}` (`fixes`: the merge commits of the fix on `develop`, when there is one). A fix that changes
`.github/workflows/` cannot go in `fixes`: the cut says how to pick it by hand.

## 4. Hand over

Tell whoever runs the Turbot Pipes release that the new version is live, with its tag (`v{x.y.z}`). Pipes pins both the
CLI and the dashboard UI by that tag, and the new version ships in the next Pipes release.
