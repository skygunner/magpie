#!/usr/bin/env python3
"""Read-only upstream review. Fetch objects into a private namespace, never merge."""

import argparse
import datetime as dt
import json
import os
import re
import subprocess as sp
import sys
import tempfile
from pathlib import Path

from forkctl import RELEASE, load, need

ROOT = Path(__file__).resolve().parents[1]


def run(*cmd):
    return sp.check_output(cmd, text=True, timeout=140, stderr=sp.PIPE).strip()


def git(*cmd):
    return run("git", *cmd)


def candidates(p, paths, titles):
    hits = sorted(
        f
        for f in paths
        if any(f == k or k.endswith("/") and f.startswith(k) for k in p["paths"])
    )
    terms = [
        re.compile(
            r"(?<!\d)" + re.escape(t) + r"(?!\d)" if t.isdigit() else re.escape(t),
            re.IGNORECASE,
        )
        for t in p["terms"]
    ]
    matches = [
        identifier for identifier, text in titles if any(t.search(text) for t in terms)
    ]
    return hits, matches


def fetch():
    rows = git(
        "ls-remote", "--refs", "upstream", "refs/heads/main", "refs/tags/v*"
    ).splitlines()
    releases = []
    main = None
    for row in rows:
        sha, ref = row.split()
        if ref == "refs/heads/main":
            main = sha
        m = re.fullmatch(r"refs/tags/v(\d+)\.(\d+)\.(\d+)", ref)
        if m:
            releases.append(
                (tuple(map(int, m.groups())), ref.removeprefix("refs/tags/"), sha)
            )
    need(releases and main, "missing upstream tags or main")
    _, latest, tag_sha = max(releases)
    for sha, ref in [(tag_sha, "refs/tags/" + latest), (main, "refs/heads/main")]:
        need(re.fullmatch("[0-9a-f]{40}", sha), "bad ref")
        dest = "refs/magpie-watch/" + sha
        if not git("for-each-ref", "--format=%(objectname)", dest):
            git(
                "fetch",
                "--no-tags",
                "--no-write-fetch-head",
                "upstream",
                ref + ":" + dest,
            )
        need(git("rev-parse", dest) == sha, "upstream moved during fetch")
    return latest, git("rev-parse", tag_sha + "^{commit}"), main


def report():
    data = load()
    version, target, main = fetch()
    base = data["commit"]
    git("merge-base", "--is-ancestor", base, target)
    git("merge-base", "--is-ancestor", base, main)
    rows = []
    warnings = []
    r = json.loads(RELEASE.read_text())
    refs = {
        "refs/heads/production/stable": r["build"],
        "refs/tags/deployed/" + r["version"]: r["build"],
        "refs/heads/integration/nightly": git("rev-parse", "HEAD"),
    }
    origin = {
        name: sha
        for sha, name in (
            l.split() for l in git("ls-remote", "--refs", "origin", *refs).splitlines()
        )
    }
    for name, sha in refs.items():
        if origin.get(name) != sha:
            warnings.append("origin 引用偏离 " + name)
    try:
        state = run(
            "ssh",
            "-oBatchMode=yes",
            "-oConnectTimeout=6",
            "docker1",
            'docker inspect magpie --format "{{.Image}} {{.State.Health.Status}} {{.RestartCount}} {{.State.OOMKilled}}" && docker exec magpie /magpie version',
        )
        if state.split() != [
            r["image"],
            "healthy",
            "0",
            "false",
            "magpie",
            r["version"],
        ]:
            warnings.append("线上镜像、版本、重启次数或健康与晋级记录不符")
    except (OSError, sp.SubprocessError):
        warnings.append("docker1 状态未知")
    try:
        run(sys.executable, "-B", "scripts/forkctl.py", "status")
    except sp.SubprocessError:
        warnings.append(
            "本地台账、工作树或生产引用未通过检查，请运行 forkctl.py status"
        )
    issues = []
    try:
        for page in range(1, 4):
            items = json.loads(
                run(
                    "gh",
                    "api",
                    f"repos/yetone/magpie/issues?state=all&sort=updated&per_page=100&page={page}",
                    "--jq",
                    "[.[]|{number,title}]",
                )
            )
            issues.extend(
                (
                    f"[#{x['number']}](https://github.com/yetone/magpie/issues/{x['number']})",
                    x["title"],
                )
                for x in items
            )
            if len(items) < 100:
                break
    except (OSError, sp.SubprocessError, ValueError):
        warnings.append("Issue/PR 标题扫描不完整，不能据此决定吸收")
    rows += [
        "# Magpie 上游复评",
        "",
        f"基线 {data['upstream']}，最新数字标签 {version}，main {main[:12]}。",
        f"检查最近更新的 {len(issues)} 条 Issue/PR 标题。文件交集及关键词只供复评，不能判定上游已吸收。",
        "",
    ]
    for label, end in [(version, target), ("main", main)]:
        if label == "main" and main == target:
            rows.append("main 与标签提交相同。")
            continue
        changes = git("diff", "--name-only", base, end).splitlines()
        titles = [
            (f"[{s[:9]}](https://github.com/yetone/magpie/commit/{s})", t)
            for s, t in (
                line.split("\t", 1)
                for line in git(
                    "log", "--format=%H%x09%s", base + ".." + end
                ).splitlines()
                if "\t" in line
            )
        ]
        rows.extend(
            [
                f"## {label} · {end}",
                "",
                f"{len(titles)} 个提交，{len(changes)} 个文件。",
                "",
            ]
        )
        preview = sp.run(
            ["git", "merge-tree", "--write-tree", "--name-only", "HEAD", end],
            capture_output=True,
            text=True,
            timeout=90,
            check=False,
        )
        need(preview.returncode in (0, 1), "merge preview failed")
        conflicts = (
            preview.stdout.split("\n\n")[0].splitlines()[1:]
            if preview.returncode
            else []
        )
        rows += ["合并冲突文件：" + ("、".join(conflicts) or "无"), ""]
        for p in data["patches"]:
            hits, matched = candidates(p, changes, titles + issues)
            if hits or matched:
                rows += [
                    f"### {p['id']} ({p['status']})",
                    "",
                    "同路径：" + ("、".join(hits) or "无"),
                    "关键词命中：" + (" ".join(dict.fromkeys(matched)) or "无"),
                    "",
                ]
    return "\n".join(rows + ["## 运行检查", "", *warnings]) + "\n", warnings


def main():
    os.chdir(ROOT)
    os.umask(0o077)
    os.environ.update(
        GIT_TERMINAL_PROMPT="0", GH_PROMPT_DISABLED="1", GIT_OPTIONAL_LOCKS="0"
    )
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--out",
        type=Path,
        default=Path.home() / ".local/state/magpie-rounds/upstream.md",
    )
    args = parser.parse_args()
    out = args.out
    out.parent.mkdir(parents=True, exist_ok=True)
    prior = out.read_text().split("\n", 1)[-1] if out.exists() else ""
    try:
        content, warnings = report()
    except (
        OSError,
        sp.SubprocessError,
        ValueError,
        KeyError,
        TypeError,
        IndexError,
    ) as exc:
        warnings = [type(exc).__name__]
        content = (
            "上游扫描失败，状态未知。检查 Git、网络及台账。上次成功报告保存在 upstream-last-ok.md。\n"
            + str(warnings)
        )
    with tempfile.NamedTemporaryFile(mode="w", dir=out.parent, delete=False) as f:
        f.write(dt.datetime.now().astimezone().isoformat() + "\n" + content)
    os.replace(f.name, out)
    if not warnings:
        out.with_name("upstream-last-ok.md").write_text(out.read_text())
    if prior != content:
        print("Review updated:", out, warnings)
        try:
            sp.run(
                [
                    "notify-send",
                    "Magpie 上游复评" + ("（需检查）" if warnings else ""),
                    str(out),
                ],
                timeout=6,
                check=False,
            )
        except (OSError, sp.SubprocessError):
            pass
    if warnings:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
