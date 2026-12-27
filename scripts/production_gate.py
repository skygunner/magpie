#!/usr/bin/env python3
"""Verify docker1 receipts, collect independent evidence and promote local refs only."""

import argparse
import datetime as dt
import hashlib
import json
import os
import re
import subprocess
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
STABLE = "refs/heads/production/stable"
NIGHT = "refs/heads/integration/nightly"
LEDGER = Path("docs/fork/production.json")


def need(test, message):
    if not test:
        raise ValueError(message)


def run(*args, timeout=45):
    return subprocess.check_output(args, cwd=ROOT, text=True, timeout=timeout).strip()


def git(*args):
    return run("git", *args)


def remote(command):
    return run(
        "ssh", "-oBatchMode=yes", "-oConnectTimeout=6", "docker1", command, timeout=20
    )


def stamp(value):
    t = dt.datetime.fromisoformat(value)
    need(t.tzinfo, "timestamps require offsets")
    return t


def sha(data):
    return hashlib.sha256(data).hexdigest()


def identity(receipt, version):
    need(
        receipt["version"] == version
        and receipt["outcome"] == "ACCEPTED"
        and receipt["reason"] == "acceptance_only"
        and receipt["observation_seconds"] == 0,
        "immediate acceptance missing",
    )
    cid, image = receipt["new_id"], receipt["target_image_id"]
    need(
        re.fullmatch("[a-f0-9]{64}", cid)
        and re.fullmatch("sha256:[a-f0-9]{64}", image),
        "bad deployment identity",
    )
    return [cid, image, "running", "healthy", "0", "false"]


def verify(receipt, version, journal, samples, live):
    expected = identity(receipt, version)
    need(expected == live, "live identity or health changed")
    events = [json.loads(s) for s in journal.splitlines() if s.startswith('{"event":')]
    accepted = stamp(receipt["at"])
    commits = [
        e
        for e in events
        if e["event"] == "ACCEPTANCE_COMPLETE_COMMITTING_RESULT"
        and e.get("version") == version
        and e.get("container_id") == expected[0]
    ]
    need(
        len(commits) == 1
        and 0 <= (accepted - stamp(commits[0]["at"])).total_seconds() < 60,
        "missing matching acceptance event",
    )
    need(
        any(
            e["event"] == "REAL_INFERENCE"
            and e.get("phase") == "acceptance"
            and e.get("status") == 200
            and 0 <= (accepted - stamp(e["at"])).total_seconds() < 300
            for e in events
        ),
        "no successful real inference",
    )
    need(
        "Deactivated successfully." in journal or "Succeeded." in journal,
        "no successful exit",
    )
    lines = samples.splitlines()
    need(len(lines) == 11, "need eleven samples")
    times = []
    for i, line in enumerate(lines):
        t, *rest = line.split()
        need(rest == [str(i), "OK", "200", *expected], f"invalid sample {i}")
        times.append(stamp(t))
    need(times[0] >= accepted - dt.timedelta(seconds=1), "started before acceptance")
    offsets = [(t - times[0]).total_seconds() for t in times]
    need(
        all(abs(v - i * 60) <= 10 for i, v in enumerate(offsets))
        and offsets[-1] >= 600,
        "incomplete or irregular ten minute window",
    )
    return offsets


def probe():
    state = remote(
        'docker inspect magpie --format "{{.Id}} {{.Image}} {{.State.Status}} '
        '{{.State.Health.Status}} {{.RestartCount}} {{.State.OOMKilled}}"'
    ).split()
    status = run(
        "curl",
        "--noproxy",
        "*",
        "-sS",
        "--max-time",
        "7",
        "-o",
        "/dev/null",
        "-w",
        "%{http_code}",
        "https://docker1.home.arpa:3425/magpie-ca.crt",
    )
    need(status == "200", "HTTPS check failed")
    return state


def observe(file, expected):
    start = time.monotonic()
    with file.open("x") as out:
        for i in range(11):
            time.sleep(
                max(0, start + i * 60 + (2 if i == 10 else 0) - time.monotonic())
            )
            state = probe()
            need(expected == state, "changed container or health")
            now = dt.datetime.now(dt.UTC)
            print(now.isoformat(), i, "OK", 200, *state, file=out, flush=True)
            os.fsync(out.fileno())


def check_binding(version, commit, directory):
    unit = (directory / "remote").read_text().strip()
    need(
        re.fullmatch(r"/home/hermes/magpie[0-9]+-[A-Za-z0-9]+", unit),
        "invalid private directory",
    )
    unit_name = Path(unit).name + ".service"
    receipt = json.loads(
        remote(f"sudo -n cat /var/lib/magpie-deploy/{version}/result.json")
    )
    expected = identity(receipt, version)
    need((directory / "image").read_text().strip() == expected[1], "wrong target image")
    need(
        remote("docker exec magpie /magpie version") == "magpie " + version,
        "wrong live version",
    )
    need(
        remote("docker image inspect magpie:" + version + ' --format "{{.Id}}"')
        == expected[1],
        "image tag changed",
    )
    need(
        set(
            remote(
                f"systemctl show {unit_name} -p Result -p ExecMainStatus -p ActiveState"
            ).splitlines()
        )
        == {"ActiveState=inactive", "Result=success", "ExecMainStatus=0"},
        "transaction not finished",
    )
    journal = remote(f"sudo -n journalctl --no-pager -o cat -u {unit_name}")
    need(git("rev-parse", commit + "^{commit}") == commit, "expected full source hash")
    git("merge-base", "--is-ancestor", commit, NIGHT)
    git("merge-base", "--is-ancestor", commit, "refs/heads/candidate/" + version)
    archive = sha(
        subprocess.check_output(["git", "archive", "--format=tar.gz", commit], cwd=ROOT)
    )
    need(
        archive
        == remote(f"sha256sum {unit}/source.tar.gz").split()[0]
        == sha((directory / "source.tar.gz").read_bytes()),
        "source archive mismatch",
    )
    need(
        all(
            (directory / (name + ".exit")).read_text().strip() == "0"
            for name in ("build", "smoke")
        ),
        "build or preflight did not pass",
    )
    need(
        any(
            re.match(r"Successfully built " + expected[1][7:19], line)
            or expected[1] in line
            for line in remote(f"tail -15 {unit}/build.log").splitlines()
        ),
        "remote build result does not identify image",
    )
    return receipt, journal, expected, archive


def publish_local(build, version):
    tag = "refs/tags/deployed/" + version
    old = git("for-each-ref", "--format=%(objectname)", STABLE)
    tagged = git("for-each-ref", "--format=%(objectname)", tag)
    need(not tagged or tagged == build, "deployed tag already names another object")
    if old:
        git("merge-base", "--is-ancestor", old, build)
    if old == build and tagged == build:
        print("Already promoted")
        return
    need(
        "branch " + STABLE not in git("worktree", "list", "--porcelain"),
        "stable checked out",
    )
    lines = [
        "start",
        "verify " + NIGHT + " " + git("rev-parse", "HEAD"),
        "update " + STABLE + " " + build + " " + (old or "0" * 40),
        ("verify " if tagged else "create ") + tag + " " + build,
        "prepare",
        "commit",
    ]
    subprocess.run(
        ["git", "update-ref", "--stdin"],
        input="\n".join(lines) + "\n",
        cwd=ROOT,
        text=True,
        check=True,
    )


def main():
    os.umask(0o077)
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("action", choices=["observe", "verify", "record", "promote"])
    p.add_argument("version")
    p.add_argument("build")
    p.add_argument("private_dir", type=Path)
    a = p.parse_args()
    need(
        re.fullmatch(r"\d+\.\d+\.\d+-p\d+", a.version)
        and re.fullmatch("[a-f0-9]{40}", a.build),
        "invalid version or build",
    )
    need(git("symbolic-ref", "HEAD") == NIGHT, "run from integration/nightly")
    need(not git("status", "--porcelain"), "start from clean integration worktree")
    file = a.private_dir / "observation.log"
    receipt, journal, expected, archive = check_binding(
        a.version, a.build, a.private_dir
    )
    if a.action == "observe":
        observe(file, expected)
    offsets = verify(receipt, a.version, journal, file.read_text(), probe())
    summary = {
        "version": a.version,
        "build": a.build,
        "image": expected[1],
        "archive_sha256": archive,
        "receipt": "ACCEPTED",
        "accepted_at": receipt["at"],
        "https": 200,
        "restarts": 0,
        "oom": False,
        "observation_start": file.read_text().split()[0],
        "sample_offsets": offsets,
        "observation_sha256": sha(file.read_bytes()),
        "container_sha256": sha(expected[0].encode()),
    }
    print(json.dumps(summary))
    if a.action == "record":
        (ROOT / LEDGER).write_text(json.dumps(summary, indent=2) + "\n")
    if a.action == "promote":
        need(
            json.loads(git("show", "HEAD:" + str(LEDGER))) == summary,
            "commit verified record first",
        )
        subprocess.run(
            ["python3", "-B", "scripts/forkctl.py", "check"], cwd=ROOT, check=True
        )
        publish_local(a.build, a.version)


if __name__ == "__main__":
    main()
