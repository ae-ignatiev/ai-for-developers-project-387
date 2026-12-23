"""Reconcile PR attempts from Actions and reserve one of three durable slots."""

import json
import os
import re
import subprocess


def api(token, *args, check=True):
    env = {**os.environ, "GH_TOKEN": token}
    env.pop("BUDGET_TOKEN", None)
    return subprocess.run(
        ["gh", "api", *args], env=env, text=True, capture_output=True, check=check
    )


def candidates(repo, pr, token):
    attempts = set()
    title = f"OpenCode PR #{pr}"
    for workflow in ("opencode.yml", "opencode-review.yml"):
        response = api(
            token,
            "--paginate",
            "--slurp",
            f"repos/{repo}/actions/workflows/{workflow}/runs?per_page=100",
        )
        for page in json.loads(response.stdout):
            for run in page["workflow_runs"]:
                if run["display_title"] == title:
                    attempts.update(
                        (run["id"], attempt)
                        for attempt in range(1, run["run_attempt"] + 1)
                    )
    return attempts


def reserve(repo, pr, token, identity):
    endpoint = f"repos/{repo}/actions/variables"
    value = f"{identity[0]}:{identity[1]}"
    for slot in range(1, 4):
        name = f"OPENCODE_PR_{pr}_ATTEMPT_{slot}"
        # Creating a name is atomic. Never patch or delete a reservation.
        created = api(
            token, "--method", "POST", endpoint,
            "-f", f"name={name}", "-f", f"value={value}", check=False,
        )
        if created.returncode == 0:
            return True
        existing = api(token, f"{endpoint}/{name}")
        owner = json.loads(existing.stdout)["value"]
        if not re.fullmatch(r"[1-9]\d*:[1-9]\d*", owner):
            raise RuntimeError(f"Invalid reservation: {name}")
        if owner == value:
            return True
    return False


def main():
    repo = os.environ["GITHUB_REPOSITORY"]
    pr = int(os.environ["PR_NUMBER"])
    current = (int(os.environ["GITHUB_RUN_ID"]), int(os.environ["GITHUB_RUN_ATTEMPT"]))
    attempts = candidates(repo, pr, os.environ["GH_TOKEN"])
    attempts.add(current)
    token = os.environ["BUDGET_TOKEN"]
    if not token:
        raise RuntimeError("Missing OPENCODE_BUDGET_TOKEN")
    admitted = False
    for identity in sorted(attempts):
        allowed = reserve(repo, pr, token, identity)
        if identity == current:
            admitted = allowed
            break
        if not allowed:
            # All slots exist; still look for the current identity in them.
            admitted = reserve(repo, pr, token, current)
            break
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
        print(f"admitted={str(admitted).lower()}", file=output)
        print(f"attempt={current[1]}", file=output)


if __name__ == "__main__":
    main()
