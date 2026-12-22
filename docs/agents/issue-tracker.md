# Issue tracker: GitHub

Publish specs and tickets as GitHub issues in
`ae-ignatiev/ai-for-developers-project-387`. Before filing the first issue
in a session, verify the target with `gh repo view --json nameWithOwner`.

- Create an issue with `gh issue create --title "..." --body-file -`.
- Fetch a ticket with `gh issue view <number> --json number,title,body,labels,comments`.
- Find open tickets with `gh issue list --state open`; filter with `--label`.
- Apply or remove [triage labels](triage-labels.md) with `gh issue edit`.
- Record discussion with `gh issue comment`. When closing a ticket, post
  the reason before running `gh issue close`.

Link implementation tickets to their spec as sub-issues. Record blockers
with GitHub issue dependencies. If these features are unavailable, put
`Part of #<parent>` and `Blocked by: #<number>` at the top of the ticket
body. A ticket is unblocked when every blocker is closed.

**PRs as a request surface: no.**

## Wayfinding

Keep the map in one issue labelled `wayfinder:map`, with sections for
Notes, Decisions so far, and Fog. Give each question a child issue labelled
`wayfinder:<type>`, where the type is `research`, `prototype`, `grilling`,
or `task`. If sub-issues are unavailable, list the children in map order
in a task list on the map.

Take the first open, unassigned child in map order whose blockers are
closed. Claim it with `gh issue edit <number> --add-assignee @me`.
To resolve it, post the answer as a comment, close the child, and add
a one-line finding and issue link to Decisions so far.
