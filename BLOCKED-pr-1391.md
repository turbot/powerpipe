## Kind: environment

PR #1391 owes one proof row, `show:shots`. The screenshots are taken and current for head
86ddeef1ce5c54310db7a0795cc02180c8f3335e, but GitHub will not take them from a run.

## The refusal (2026-12-24, one attempt this round, uploader exit 5)

```
could not upload .../dashboard__text-blocks-before-light.png: attaching files requires write access to the repository
no comment was posted
NOTE: GitHub refused the screenshots with this item's App token; handing them to the dispatcher, which posts them.
shots-to-dispatcher: not posted — GitHub did not take the screenshots (uploader exit 1): attaching files requires write access to the repository (502)
```

## Why the run cannot fix it

Both the run's App token and the dispatcher's posting user lack write access for attachments,
and `gates skip show:shots` is refused on a PR that changes a surface.

## What a person does

On this worker, with your own `gh` login (one with write access to turbot/powerpipe), in a
checkout of `fix/issue-1390-dependabot-alerts`:

```bash
cd /Users/mike/.fleet/slots/turbot/powerpipe/powerpipe-1 && git fetch origin && git checkout fix/issue-1390-dependabot-alerts && \
E=/Users/mike/.fleet/evidence/turbot__powerpipe/1390 && \
FLEET_PROOF_DIR=/Users/mike/.fleet/wip/turbot-powerpipe-1391 fleet gates show shots --upload "$E" \
  --before "dashboard=$E/dashboard__home-before-light.png,$E/dashboard__home-before-dark.png" --state "dashboard list" \
  --pair "dashboard=$E/dashboard__home-after-light.png,$E/dashboard__home-after-dark.png" --state "dashboard list" \
  --unchanged "only build tools moved; the built UI is byte-identical" \
  --before "dashboard=$E/dashboard__text-blocks-before-light.png,$E/dashboard__text-blocks-before-dark.png" --state "dashboard page" \
  --pair "dashboard=$E/dashboard__text-blocks-after-light.png,$E/dashboard__text-blocks-after-dark.png" --state "dashboard page" \
  --unchanged "only build tools moved; the built UI is byte-identical" \
  --before "dashboard=$E/dashboard__no-match-before-light.png,$E/dashboard__no-match-before-dark.png" --state "search with no match" \
  --pair "dashboard=$E/dashboard__no-match-after-light.png,$E/dashboard__no-match-after-dark.png" --state "search with no match" \
  --unchanged "only build tools moved; the built UI is byte-identical"
```

It posts the Visual proof comment on #1391 and records it. If the record folder is gone, run
`fleet gates import --pr 1391` first.

## Recommendation

Run the command above. To stop this recurring, give the dispatcher's screenshot user
(`FLEET_SHOTS_TOKEN`) write access to turbot/powerpipe; the next round then posts them itself.
