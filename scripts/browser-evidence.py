"""Prepare and verify the two PR-selected scenarios using Playwright's JSON report."""

import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile


def field(body, name):
    matches = re.findall(rf"^{name}:[ \t]*(.*)$", body, re.MULTILINE)
    if len(matches) > 1:
        raise ValueError(f"Поле «{name}» указано несколько раз")
    return matches[0].strip() if matches else ""


def specs(suites):
    for suite in suites:
        yield from suite.get("specs", [])
        yield from specs(suite.get("suites", []))


def verify(rows, directory):
    tags = [row["tag"] for row in rows]
    pattern = rf"(?:^|\s)(?:{'|'.join(map(re.escape, tags))})(?=\s|$)"
    with tempfile.TemporaryDirectory() as tmp:
        report = Path(tmp, "report.json")
        command = ["node_modules/.bin/playwright", "test", "--project=desktop-chromium",
                   "--grep", pattern, "--reporter=json", "--forbid-only",
                   "--trace=on", f"--output={tmp}/results"]
        env = {**os.environ, "PLAYWRIGHT_JSON_OUTPUT_FILE": str(report)}
        for listing in (True, False):
            run = subprocess.run(command + (["--list"] if listing else []), env=env)
            data = json.loads(report.read_text())
            report.unlink()
            selected = list(specs(data["suites"]))
            for spec in selected:
                spec["tags"] = {"@" + tag.removeprefix("@") for tag in spec["tags"]}
            if len(selected) != 2 or any(
                sum(tag in s["tags"] for s in selected) != 1 for tag in tags
            ) or any(len(set(tags).intersection(s["tags"])) != 1 or len(s["tests"]) != 1
                     for s in selected):
                raise ValueError("Каждая метка должна выбирать отдельный единственный тест")
            if listing:
                run.check_returncode()
                continue
            for row in rows:
                test = next(s for s in selected if row["tag"] in s["tags"])["tests"][0]
                for result in test["results"]:
                    if any(a["type"] == "app-ready" for a in test["annotations"]):
                        row["status"] = "ошибка"
                    for attachment in result["attachments"]:
                        if attachment["name"] == "trace":
                            target = directory / (row["tag"][1:] + ".zip")
                            shutil.copyfile(attachment["path"], target)
                            row["trace"] = f"[trace]({target.name})"
                    if (len(test["results"]) == 1 and test["expectedStatus"] == "passed"
                            and result["status"] == "passed" and row["trace"] != "—"
                            and row["status"] == "ошибка"):
                        row["status"] = "пройден"
            run.check_returncode()
            if any(row["status"] != "пройден" for row in rows):
                raise ValueError("Требуются два успешных результата с trace")


def main(mode, directory):
    directory.mkdir(parents=True, exist_ok=True)
    pr = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_text())["pull_request"]
    sha = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
    body = re.sub(r"<!--.*?-->", "", pr.get("body") or "", flags=re.S).replace("\r", "")
    issue = ""
    rows = []
    summary = "Проверка не завершена: см. журнал подготовки и запуска."
    try:
        issue = field(body, "Issue")
        reason = field(body, "Не применимо")
        for role in ("Основной", "Соседний"):
            value = field(body, role)
            tag, _, expected = value.partition("|")
            rows.append(dict(role=role, tag=tag.strip(), expected=expected.strip(),
                             status="не выполнен", trace="—"))
        if sha != pr["head"]["sha"]:
            raise ValueError("Фактический HEAD не совпадает с head SHA события PR")
        if reason and not any(row["tag"] or row["expected"] for row in rows):
            summary = "Не применимо: " + reason
        else:
            if reason or not re.fullmatch(r"https://github\.com/[\w.-]+/[\w.-]+/issues/[1-9]\d*", issue):
                raise ValueError("Укажите Issue для сценариев либо только причину «Не применимо»")
            if any(not re.fullmatch(r"@[A-Za-z0-9][A-Za-z0-9_-]*", row["tag"])
                   or not row["expected"] for row in rows) or rows[0]["tag"] == rows[1]["tag"]:
                raise ValueError("Укажите две разные метки и ожидаемые результаты")
            if mode == "run":
                verify(rows, directory)
                summary = "Оба сценария пройдены."
        if mode == "prepare" and "GITHUB_OUTPUT" in os.environ:
            with open(os.environ["GITHUB_OUTPUT"], "a") as out:
                print("applicable=" + ("false" if reason else "true"), file=out)
    except Exception as error:
        summary = f"Ошибка проверки: {error}. Подробности в журнале задания."
        raise
    finally:
        lines = ["# Проверка работающей версии", "", f"HEAD: `{sha}`", f"Issue: {issue}", "",
                 summary, ""]
        for row in rows:
            lines.append("{role}: `{tag}` → {expected} → **{status}** → {trace}".format(**row))
            lines.append("")
        (directory / "result.md").write_text("\n".join(lines))


if __name__ == "__main__":
    main(sys.argv[1], Path(sys.argv[2]))
