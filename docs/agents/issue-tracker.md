# Issue tracker: GitHub

Track issues and specs in GitHub Issues. Use `gh` from the repository root.
In PowerShell, if `gh` is missing from PATH, invoke it with
`& 'C:\Program Files\GitHub CLI\gh.exe'`.

Before creating the first issue of a session, run `gh repo view --json nameWithOwner`.
If the target differs from `Filimon4/HookRelay`, confirm it with the user.

## Issue operations

- To publish a ticket or spec, use `gh issue create --title "..." --body "..."`.
  Use a PowerShell here-string for multiline bodies.
- To fetch a ticket, use `gh issue view <number> --json number,title,body,labels,comments`.
- List open issues with `gh issue list --state open --json number,title,body,labels,comments`.
  Adjust the state and label filters as needed.
- Comment with `gh issue comment <number> --body "..."`.
- Change labels with `gh issue edit <number> --add-label "..."` or `--remove-label "..."`.
- Post a closing explanation before running `gh issue close <number>`.
  If already closed, post the explanation separately.

## Relationships

Use `gh issue create --parent <parent>` or `gh issue edit <parent> --add-sub-issue <child>`.
If unavailable, use the GitHub sub-issues API with the child's database ID.
If sub-issues are unavailable, start the child body with `Part of #<parent>`.

Use `gh issue edit <child> --add-blocked-by <blocker>` for dependencies.
If unavailable, use the GitHub dependencies API with the blocker's database ID.
Get database IDs with `gh api repos/{owner}/{repo}/issues/<number> --jq .id`.
If dependencies are unavailable, start the child body with `Blocked by: #<n>, #<n>`.

Count open blockers with
`gh api repos/{owner}/{repo}/issues/<number> --jq .issue_dependencies_summary.blocked_by`.
Work can start when all blockers are closed.

## Pull requests

**PRs as a request surface: no.**

Issues and PRs share numbers. Resolve ambiguous references with `gh pr view <number>`,
then fall back to `gh issue view <number>`.

## Wayfinding

Keep Notes, Decisions-so-far and Fog in one issue labelled `wayfinder:map`.
Link child issues as sub-issues or use a task list in the map with `Part of #<map>`
in each child. Label children `wayfinder:research`, `wayfinder:prototype`,
`wayfinder:grilling` or `wayfinder:task`.

In map order, select the first open, unassigned child with zero open blockers.
Claim it with `gh issue edit <number> --add-assignee @me` as the first write.
To resolve it, comment with the answer, close it and link the result in Decisions-so-far.
