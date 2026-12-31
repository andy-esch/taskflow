# One open PR per routine

Shared procedure for every routine in this directory. Each spec says when to run
ADOPT and PUBLISH, and what the PR title and body contain.

A routine keeps at most one open PR, labelled `routine:<name>`. If the previous
run's PR is still open, this run adds to it instead of opening another PR from
`main`, which would conflict with it and repeat work it already holds.
`scripts/routine-pr.py` does the git and GitHub work; you write the content.
Run it from the repository root. `<name>` is the `name:` in the spec's frontmatter.

## A. ADOPT — before the build and before reading any planning state

The checkout must be clean. Then:

    python3 scripts/routine-pr.py adopt --routine <name> > /tmp/open-pr.json

Act on `mode` in the JSON it prints:

- `fresh`: no open PR. Work on your session branch; PUBLISH opens the PR.
- `stack`: you are now on PR #`pr`'s branch with `main` merged in. `runs` lists
  the run dates it already holds. Its current description is at `body_file`; you
  extend it when you publish.

Exit code 3 means merging `main` into the PR branch conflicted; the files are in
`conflicts`. Resolve task files with these rules only:

- Both sides added log entries or dated sections: keep both, in date order.
- Competing `audited` / `updated_at` dates: keep the newest.
- Different `audit_sources` entries: keep all of them.
- One side completed or otherwise moved the task: that side's `status` and
  lifecycle dates win; keep the other side's notes in the body.

Then `git add` the files, `git commit --no-edit`, and after the build run
`./bin/tskflwctl lint`. If any other file conflicts, or these rules don't settle
it, `git merge --abort`, STOP, post a Slack message naming the PR and the files,
and exit.

Any other non-zero exit: STOP, post its stderr to Slack, and exit.

## B. While you work

Never rebase, reset, amend, or force-push. The PR branch may carry commits the
owner pushed by hand; build on top of them. Push nothing before PUBLISH.

If a run ends without publishing (nothing to change, or STOP), the open PR stays
exactly as it was.

## C. PUBLISH — after every validation in the spec is green

Commit this run's changes on the current branch, with the PR title as the commit
title. Write the PR description to `/tmp/pr-body.md`; it must be outside the
repository, because publish refuses uncommitted files. Then:

    python3 scripts/routine-pr.py publish --routine <name> \
      --branch <your session branch> --title "<title>" --body-file /tmp/pr-body.md

`--branch` is the branch this session was told to develop on. A fresh PR opens
from it. If the push to an open PR's branch is refused, the script moves the PR
there: a new PR with every commit, and the old one closed with a pointer to it.

Use the `pr`, `url`, `action` and `run_count` it prints in the Slack message.

- `action: updated`: add ` (updated, <run_count> runs)` after the PR link.
- `action: superseded`: add ` (replaces PR #<superseded>)` after the PR link.
- Exit code 4: the PR was merged, closed or unlabelled while you worked. Nothing
  was published. Post a Slack message saying so and exit; the next run starts
  from `main`.
- Any other non-zero exit: STOP, post its stderr to Slack, and exit.

## Describing a PR that holds several runs

- **Title:** the spec's title, with the date replaced by `<runs[0]> … YYYY-MM-DD`
  (first run to today). If the title names a lens, list every lens in the PR,
  comma-separated, first run first, without repeats.
- **Description:** start from `body_file`. Rewrite the TL;DR to cover every run,
  then add this run as `## Run YYYY-MM-DD` above the earlier ones, using the
  spec's body template one heading level down. If the existing description has no
  run heading, put its content under `## Run <runs[0]>` first. Leave earlier runs
  as they are; if today contradicts one, add `> Update YYYY-MM-DD: <what changed>`
  under it.
- Leave out the `routine-pr` marker comment. Publish maintains it.
