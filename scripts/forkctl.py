#!/usr/bin/env python3
"""Manage fork patches at repository root with Python 3 and PyYAML."""

import argparse
import hashlib
import json
import re
import subprocess
from pathlib import Path

import yaml

REG = Path("patches.yaml")
RELEASE = Path("docs/fork/production.json")
LOCK = Path("docs/fork/patch-lock.json")
DOC = Path("PATCHES.md")
STATES = {"active", "suspended", "absorbed", "external"}


def git(*args):
    return subprocess.check_output(["git", *args], text=True).rstrip("\n")


def need(ok, why):
    if not ok:
        raise ValueError(why)


def check_test(test):
    name, sep, symbol = test.partition("#")
    path = Path(name)
    need(path.is_file() and path.stat().st_size > 0, "missing test " + name)
    if sep:
        need(
            re.search(
                r"(?m)^\s*(?:func|def)\s+" + re.escape(symbol) + r"\s*\(",
                path.read_text(),
            ),
            "missing regression " + test,
        )


def load():
    data = yaml.safe_load(REG.read_text())
    need(
        data["schema"] == 1 and re.fullmatch(r"v\d+\.\d+\.\d+", data["upstream"]),
        "bad pinned release",
    )
    need(
        git("rev-parse", "refs/tags/" + data["upstream"] + "^{commit}")
        == data["commit"],
        "upstream tag moved",
    )
    git("merge-base", "--is-ancestor", data["commit"], "HEAD")
    ids = set()
    for p in data["patches"]:
        k = p["id"]
        need(re.fullmatch("[a-z0-9-]+", k) and k not in ids, "invalid/duplicate " + k)
        ids.add(k)
        need(
            p["status"] in STATES and p["reason"].strip() and p["terms"] and p["paths"],
            k,
        )
        if p["status"] == "active":
            need(p["tests"], "no tests for " + k)
        for t in p["tests"]:
            check_test(t)
        for c in p["commits"]:
            need(re.fullmatch("[0-9a-f]{9,40}", c), "invalid source " + c)
            git("merge-base", "--is-ancestor", c, "HEAD")
    return data


def scope(paths, entries):
    covered = {f for p in entries if p["status"] == "active" for f in p["paths"]}
    docs = {"AGENTS.md", "README.md", "README.zh-CN.md", str(DOC), str(REG)}
    unknown = sorted(
        f
        for f in paths
        if f not in covered
        and f not in docs
        and not (
            f.startswith("docs/") and (f.endswith(".md") or f.startswith("docs/fork/"))
        )
    )
    need(not unknown, "unregistered changes: " + ", ".join(unknown))


def fingerprints(data):
    raw = git(
        "diff", "--no-renames", "--raw", "--no-abbrev", data["commit"], "HEAD"
    ).splitlines()
    changed = {row.split("\t", 1)[1]: row.split("\t", 1)[0] for row in raw}
    scope(changed, data["patches"])
    result = {}
    for p in data["patches"]:
        files = {f: changed[f] for f in p["paths"] if f in changed}
        if p["status"] == "active":
            need(files, p["id"] + " has no remaining delta; review status")
        payload = json.dumps([p, files], sort_keys=True).encode()
        result[p["id"]] = hashlib.sha256(payload).hexdigest()
    return {"upstream": data["commit"], "patches": result}


def render(data, prod):
    lines = [
        "# Magpie 补丁与发布台账",
        "",
        "由 ~python3 scripts/forkctl.py sync~ 生成。改动请登记在 [patches.yaml](patches.yaml)。",
        "",
        f"当前正式生产为 **{prod['version']}**，构建 ~{prod['build']}~，镜像 ~{prod['image']}~。",
        f"集成基线为 ~{data['upstream']}~，提交 ~{data['commit']}~。",
        "生产引用只指向构建提交。即时验收后须通过独立十分钟观察，保留原始 ACCEPTED 回执。",
        (
            "[晋级证据](docs/fork/production.json) · [流程](docs/fork/README.md) · "
            "[部署报告](docs/fork/evidence/) · [迁移前台账](docs/fork/archive/patches-through-7744-p4.md)"
        ),
        "",
        "升级时优先采用上游实现。已吸收的增量移除，语义冲突先暂停，功能缺口用回归测试确认。",
        "每轮须在上游与候选各验证 #10412 的两个测试，确认测试实际执行。",
        "",
        "| 补丁 | 状态 | 决策 | 回归依据 |",
        "|---|---|---|---|",
    ]
    for p in data["patches"]:
        tests = ", ".join(
            "~" + t.split("#")[-1].split("/")[-1] + "~" for t in p["tests"]
        )
        lines.append(
            f"| {p['id']} | {p['status']} | {p['reason']} | {tests or '升级复评'} |"
        )
    lines.extend(["", "## 上游贡献跟踪", "", "贡献仅覆盖相关 ID 的部分行为。按[升级复评](docs/fork/README.md)逐项验证。", ""])
    for row in data["contributions"]:
        n, c, branch = row["issue"], row["comment"], row["branch"]
        link = f"https://github.com/yetone/magpie/issues/{n}" + (f"#issuecomment-{c}" if c else "")
        repo = "https://github.com/skygunner/magpie"
        commits = ", ".join(f"[{h[:9]}]({repo}/commit/{h})" for h in row["commits"])
        lines.append(f"- [#{n}]({link}) · {', '.join(row['ids'])} · [{branch}]({repo}/tree/{branch}) · {commits} · {row['verify']}")
    return "\n".join(lines).replace("~", chr(96)) + "\n"


def verify_record(prod):
    need(re.fullmatch(r"\d+\.\d+\.\d+-p\d+", prod["version"]), "bad version")
    need(
        re.fullmatch("[0-9a-f]{40}", prod["build"])
        and re.fullmatch("sha256:[0-9a-f]{64}", prod["image"]),
        "bad release identity",
    )
    git("merge-base", "--is-ancestor", prod["build"], "HEAD")
    ts = prod["sample_offsets"]
    need(
        prod["receipt"] == "ACCEPTED"
        and prod["https"] == 200
        and prod["restarts"] == 0
        and prod["oom"] is False
        and len(ts) == 11
        and ts[0] == 0
        and ts[-1] >= 600
        and all(abs(t - i * 60) <= 10 for i, t in enumerate(ts)),
        "bad observation",
    )


def validate(data, current, write, review):
    previous = json.loads(LOCK.read_text()) if LOCK.is_file() else {"patches": {}}
    old = previous["patches"]
    new = current["patches"]
    need(not (old.keys() - new.keys()), "keep retired IDs as absorbed or suspended")
    drift = {k for k, v in new.items() if old.get(k) != v}
    if previous.get("upstream") != data["commit"]:
        drift = set(new)
    missing = drift - set(review) if write else drift
    need(not missing, "review required: " + " ".join(sorted(missing)))
    need(set(review) <= new.keys(), "unknown patch id")
    prod = json.loads(RELEASE.read_text())
    verify_record(prod)
    outputs = {
        LOCK: json.dumps(current, indent=2, sort_keys=True) + "\n",
        DOC: render(data, prod),
    }
    for f, text in outputs.items():
        if write:
            f.write_text(text)
        else:
            need(
                f.is_file() and f.read_text() == text, "stale generated file " + str(f)
            )
    print(
        f"{len(new)} entries, {sum(p['status'] == 'active' for p in data['patches'])} active, "
        f"base {data['upstream']}, production {prod['version']}"
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=["check", "sync", "status"])
    parser.add_argument("--reviewed", nargs="+", default=[])
    a = parser.parse_args()
    need(not git("rev-parse", "--show-prefix"), "run at repository root")
    for row in git("status", "--porcelain", "--untracked-files=all").splitlines():
        if a.action == "sync" and row[3:] in {
            str(p) for p in (REG, RELEASE, DOC, LOCK)
        }:
            continue
        raise ValueError("commit source changes before checking: " + row)
    data = load()
    validate(data, fingerprints(data), a.action == "sync", a.reviewed)
    if a.action == "status":
        prod = json.loads(RELEASE.read_text())
        for ref in (
            "refs/heads/production/stable",
            "refs/tags/deployed/" + prod["version"],
        ):
            need(git("rev-parse", ref) == prod["build"], "drift " + ref)
        print("production references match")


if __name__ == "__main__":
    main()
