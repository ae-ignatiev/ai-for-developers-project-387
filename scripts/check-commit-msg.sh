#!/usr/bin/env bash
# Enforce the repository's commit-message convention: every commit references
# the ticket it implements, e.g. "feat: add booking wizard (#14)".
#
# Installed by hk as a `commit-msg` hook. Git hands the commit-msg hook the
# path to the message file as its first argument; hk runs this script from the
# repository root, so when no path is given we resolve the canonical message
# file for the current repository and worktree.
#
# Exit code 0 when the message references a ticket `#<number>`; nonzero with a
# hint otherwise. The hint names the exact shape so the failing pattern is
# obvious and mechanical.

set -euo pipefail

if [[ $# -ge 1 && -n "$1" ]]; then
  msg_file="$1"
elif msg_file="$(git rev-parse --git-path COMMIT_EDITMSG 2>/dev/null)"; then
  : # resolved the worktree-specific message file
else
  echo "check-commit-msg: cannot locate the commit message file" >&2
  exit 1
fi

if [[ ! -f "$msg_file" ]]; then
  echo "check-commit-msg: commit message file not found: $msg_file" >&2
  exit 1
fi

# Reference at least one GitHub issue/ticket number anywhere in the message.
if grep -qE '#[0-9]+' "$msg_file"; then
  exit 0
fi

# First line (the subject) is what CI and tooling skim; describe the problem
# with that line when we can, so the fix is a one-line edit.
subject="$(head -n1 "$msg_file")"

cat >&2 <<EOF
commit message must reference the ticket it implements, e.g.
  feat: add booking wizard (#14)

Add a "#<number>" reference (usually the issue number) to the subject line of
the message file "$msg_file".

  got: $subject
EOF

exit 1