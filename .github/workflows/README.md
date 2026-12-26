# Automatic tests

After completing all the steps in the project, automatic tests will become
available to you. Tests are run on each commit - once all tasks in the Hexlet
interface are completed, make a commit, and the tests will run automatically.

The hexlet-check.yml file is responsible for running these tests - do not delete
this file, edit it, or rename the repository.

## OpenCode and Render MCP

Set the repository Actions secret `RENDER_API_KEY` to enable Render MCP for
`/oc` and `/opencode`. Only the `Run OpenCode` step in
[`opencode.yml`](opencode.yml) receives the key.

## Releases

Set the repository Actions secret `RELEASE_PLEASE_TOKEN` before merging the
release workflow. Use a fine-grained personal access token scoped to this
repository with write access to Contents, Issues, and Pull requests. Using a
separate token lets the generated release PR trigger the repository's CI.

Release Please uses Conventional Commits on `main` to update one release PR
for the entire application. For the first release, check that the PR
proposes `0.1.0` and includes the expected changelog. Once CI passes, a
maintainer merges the PR. Verify that the next Release Please run publishes
the `v0.1.0` tag and a GitHub Release with the changelog notes.
