"""Read-only upstream intake triage. Never infer semantic equivalence."""
import json
import subprocess
import sys
import yaml


def run(*args):
    return subprocess.check_output(args, text=True, timeout=30).strip()


def main(ref):
    with open("patches.yaml") as f:
        data = yaml.safe_load(f)
    target = run("git", "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
    print("target", target)
    paths = {p["id"]: p["paths"] for p in data["patches"]}
    failed = False
    for item in data["contributions"]:
        n = item["issue"]
        print("#", n, item["ids"], item["verify"], flush=True)
        try:
            issue = json.loads(run("gh", "api", f"repos/yetone/magpie/issues/{n}"))
            print(issue["state"], issue["updated_at"], issue["html_url"])
            files = sorted({f for k in item["ids"] for f in paths[k]})
            print("changed paths", run("git", "diff", "--name-only", data["commit"], target, "--", *files).splitlines())
            for sha in item["commits"]:
                # A fresh checkout may lack the fork objects. Fetch fix refs first.
                found = run("git", "merge-base", sha, target) == sha
                print(sha[:9], "ancestor" if found else "check reimplementation")
            print("REVIEW required", item["branch"])
        except (subprocess.SubprocessError, OSError, KeyError, ValueError) as exc:
            print("UNKNOWN", exc)
            failed = True
    return int(failed)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
