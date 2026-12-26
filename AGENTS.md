# Repository checks

## Project overview

Регистратура is a meeting-booking service; `README.md` is its specification.

## Required checks

- Run `mise run check` before completing a change; every check must pass.
- Generate `api/openapi.json` and `web/src/api.generated.ts` from
  `api/main.tsp` with `mise run generate`; never edit the outputs by hand.
  Add both outputs to Git so the generation-drift check can verify them.
- `.github/workflows/hexlet-check.yml` is generated and owned by Hexlet.
  Leave it unchanged; its upstream instructions forbid editing it.
- Keep lint rules enabled. Exceptions require a human decision, a specific
  path and rule, and a reason. Security exceptions also need an enforced
  expiry date.

## Browser evidence for PRs and issues

When creating or editing a PR or issue whose scope leaves browser behavior
unchanged, include exactly one line in its description starting with
`Не применимо:` followed by a concrete reason on the same line. For example:

```text
Не применимо: изменены только инструкции для авторов PR.
```

In the PR template, fill the existing `Не применимо:` line and leave `Issue:`,
`Основной:`, and `Соседний:` empty. If browser behavior changes, use the
template's scenario fields instead.

## Commit messages

- Follow [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/)
  for all commit messages. Use `<type>[optional scope][!]: <description>`.
- Use `feat` for new features and `fix` for bug fixes. Other types are allowed.
- Mark breaking changes with `!` before the colon, a `BREAKING CHANGE:` footer,
  or both.

## Agent skills

### Issue tracker

Track specs and tickets in GitHub Issues. For creating, linking, and
updating issues, see [the issue tracker guide](docs/agents/issue-tracker.md).

### Triage labels

Use the five default GitHub issue labels. For their meanings, see
[triage labels](docs/agents/triage-labels.md).

### Domain docs

Регистратура has one booking domain. Before exploring it, follow
[the domain guide](docs/agents/domain.md).
