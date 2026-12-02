#!/usr/bin/env python3
"""Reproduce a pinned Mihomo + patch series without changing a source checkout."""

from __future__ import annotations

import argparse
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import subprocess
import sys
import uuid


ROOT = Path(__file__).resolve().parents[1]
REMOTE = "https://github.com/vernesong/mihomo.git"
BRANCH = "Alpha"
SHA = re.compile(r"[0-9a-f]{40}\Z")


class MaintenanceError(Exception):
    pass


def now():
    return datetime.now(timezone.utc).isoformat()


def read_json(path):
    return json.loads(path.read_text())


def write_json(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(argv, *, cwd=None, env=None, data=None):
    result = subprocess.run(argv, cwd=cwd, env=env, input=data, capture_output=True)
    if result.returncode:
        raise MaintenanceError(
            f"command failed ({result.returncode}): {json.dumps(argv)}\n"
            + result.stdout.decode(errors="replace")
            + result.stderr.decode(errors="replace")
        )
    return result.stdout.decode().strip()


def full_sha(value):
    if not SHA.fullmatch(value):
        raise MaintenanceError(f"expected a full lowercase commit/tree SHA, got {value!r}")
    return value


def relative_file(root, name):
    path = PurePosixPath(name)
    if path.is_absolute() or ".." in path.parts or not path.parts:
        raise MaintenanceError(f"unsafe relative file: {name!r}")
    result = root / path
    if not result.is_file() or result.is_symlink() or not result.resolve().is_relative_to(root.resolve()):
        raise MaintenanceError(f"missing or unsafe file: {result}")
    return result


def inputs(root):
    lock = read_json(root / "Upstream.lock.json")
    if lock["schema_version"] != 1:
        raise MaintenanceError("unsupported lock schema")
    upstream = lock["upstream"]
    if upstream["remote"] != REMOTE or upstream["branch"] != BRANCH:
        raise MaintenanceError("the direct upstream must be vernesong/mihomo Alpha")
    full_sha(upstream["commit"])
    full_sha(upstream["tree"])
    full_sha(lock["reproduction"]["reference_commit"])
    full_sha(lock["reproduction"]["expected_tree"])
    full_sha(lock["migration_candidate"]["commit"])

    series_file = root / "Patches/Mihomo/series"
    series = [s.strip() for s in series_file.read_text().splitlines() if s.strip() and not s.lstrip().startswith("#")]
    if len(series) != len(set(series)):
        raise MaintenanceError("series contains duplicate patches")
    for name in series:
        if PurePosixPath(name).name != name or not name.endswith(".patch"):
            raise MaintenanceError(f"unsafe patch name: {name!r}")
        relative_file(root, "Patches/Mihomo/" + name)
    actual = {p.name for p in (root / "Patches/Mihomo").glob("*.patch")}
    if actual != set(series):
        raise MaintenanceError("series must enumerate every patch exactly once")

    registry = read_json(root / "Patches/registry.json")
    if set(registry) != set(series):
        raise MaintenanceError("patch registry and series disagree")
    contracts = read_json(root / "Contracts/contracts.json")
    scope = lock.get("scope")
    if scope is not None:
        included, pending = set(scope["included_contracts"]), set(scope["pending_contracts"])
        if (not included or included & pending or included | pending != set(contracts)
                or len(included) != len(scope["included_contracts"])
                or len(pending) != len(scope["pending_contracts"])):
            raise MaintenanceError("candidate scope must classify every contract exactly once")
        if any(not set(info["contracts"]).issubset(included) for info in registry.values()):
            raise MaintenanceError("a patch implements a contract outside the candidate scope")
    for name, info in registry.items():
        if "origin_commit" in info:
            full_sha(info["origin_commit"])
        else:
            try:
                uuid.UUID(info.get("origin_task", ""))
            except (ValueError, TypeError, AttributeError) as error:
                raise MaintenanceError(f"missing origin commit or task provenance for {name}") from error
            if not info.get("source_tasks"):
                raise MaintenanceError(f"missing task source references for {name}")
        if not info["contracts"] or not set(info["contracts"]).issubset(contracts):
            raise MaintenanceError(f"unknown or absent contracts for {name}")
        if not info["retire_when"]:
            raise MaintenanceError(f"missing retirement condition for {name}")

    overlays = read_json(root / "Tests/overlays.json")
    destinations = set()
    for item in overlays:
        relative_file(root, item["source"])
        dest = PurePosixPath(item["destination"])
        kind = item.get("kind", "test")
        if dest.is_absolute() or ".." in dest.parts or not dest.parts:
            raise MaintenanceError(f"unsafe test destination: {dest}")
        if (kind == "test" and not dest.name.endswith("_test.go")
                or kind == "fixture" and (dest.parts[0] != "testdata"
                    or not item["source"].startswith("Tests/Contracts/testdata/"))
                or kind not in {"test", "fixture"}):
            raise MaintenanceError(f"unsafe test destination: {dest}")
        if str(dest) in destinations:
            raise MaintenanceError(f"duplicate test destination: {dest}")
        destinations.add(str(dest))
    actual_tests = {str(p.relative_to(root)) for p in (root / "Tests/Contracts").rglob("*") if p.is_file()}
    if actual_tests != {item["source"] for item in overlays}:
        raise MaintenanceError("test overlays must enumerate every root-owned contract test")
    return lock, series, registry, overlays


def manifest_files(root, series, overlays):
    names = [
        "Upstream.lock.json", "Patches/Mihomo/series", "Patches/registry.json",
        "Contracts/contracts.json", "Tests/overlays.json", "Tests/commands.json",
    ]
    distribution = read_json(root / "Upstream.lock.json").get("distribution_reference", "Distribution/legacy-build.yml")
    if distribution is not None:
        names.append(distribution)
    names += ["Patches/Mihomo/" + p for p in series]
    names += [p["source"] for p in overlays]
    return sorted(names)


def manifest_text(root, series, overlays):
    return "".join(f"{digest(relative_file(root, name))}  {name}\n" for name in manifest_files(root, series, overlays))


def verify(root):
    result = inputs(root)
    if (root / "Patches/manifest.sha256").read_text() != manifest_text(root, result[1], result[3]):
        raise MaintenanceError("manifest mismatch; inspect the change before explicitly refreshing the manifest")
    return result


def store_path(root):
    return root / ".runtime/objects.git"


def ensure_store(root):
    store = store_path(root)
    if not store.exists():
        store.parent.mkdir(parents=True, exist_ok=True)
        run(["git", "init", "--bare", "--quiet", str(store)])
    if run(["git", "--git-dir", str(store), "rev-parse", "--is-bare-repository"]) != "true":
        raise MaintenanceError("the object cache must be a bare repository")
    return store


def git(root, *args, env=None, data=None):
    cwd = env.get("GIT_WORK_TREE") if env else None
    return run(["git", "-c", "core.autocrlf=false", "--git-dir", str(store_path(root)), *args], cwd=cwd, env=env, data=data)


def fetch(root, source_repo=None):
    lock, _, _, _ = verify(root)
    ensure_store(root)
    upstream = lock["upstream"]
    if source_repo:
        # Local import is an explicit offline input, never a substitute after a network error.
        source = str(source_repo.resolve())
        commits = [upstream["commit"], lock["migration_candidate"]["commit"]]
        git(root, "fetch", "--quiet", "--no-tags", "--no-write-fetch-head", source, *commits)
        git(root, "update-ref", "refs/maintenance/pinned", commits[0])
        git(root, "update-ref", "refs/maintenance/observed", commits[1])
        return {"source": source, "provenance": "explicit-local-object-import", "commits": commits}
    refs = run(["git", "ls-remote", "--heads", upstream["remote"], f"refs/heads/{upstream['branch']}"]).splitlines()
    if len(refs) != 1:
        raise MaintenanceError("the upstream branch did not resolve to one commit")
    head = full_sha(refs[0].split()[0])
    git(root, "fetch", "--quiet", "--no-tags", "--no-write-fetch-head", upstream["remote"], upstream["commit"], head)
    # These are cache roots, not branches. They allow incremental fetches and
    # keep Git's automatic GC from dropping the inputs of existing evidence.
    git(root, "update-ref", "refs/maintenance/pinned", upstream["commit"])
    git(root, "update-ref", "refs/maintenance/observed", head)
    return {"remote": upstream["remote"], "branch": upstream["branch"], "head": head, "checked_at": now()}


def new_output(output):
    # Outputs are never reused, reset or cleaned. Failure evidence remains in this directory.
    output = output.absolute()
    if output.exists() or output.is_symlink():
        raise MaintenanceError(f"output already exists; select a new directory: {output}")
    output.mkdir(parents=True)
    return output


def snapshot(root, commit, output):
    source = output / "source"
    source.mkdir(parents=True)
    env = os.environ.copy()
    env["GIT_INDEX_FILE"] = str(output / "index")
    env["GIT_WORK_TREE"] = str(source)
    git(root, "read-tree", commit, env=env)
    git(root, "checkout-index", "--all", "--prefix", str(source) + "/", env=env)
    # --prefix deliberately does not populate index stat data. Refresh the new
    # snapshot before --index application, which requires index/worktree agreement.
    git(root, "update-index", "--refresh", env=env)
    return source, env


def apply_once(root, commit, output, series, overlays, progress):
    source, env = snapshot(root, commit, output)
    for name in series:
        item = {"patch": name, "status": "checking"}
        progress["patches"].append(item)
        patch = str(root / "Patches/Mihomo" / name)
        try:
            git(root, "apply", "--index", "--check", "--whitespace=error-all", patch, env=env)
            git(root, "apply", "--index", "--whitespace=error-all", patch, env=env)
        except MaintenanceError as error:
            item.update(status="failed", error=str(error))
            raise
        item["status"] = "applied"
    progress["production_tree"] = git(root, "write-tree", env=env)
    for overlay in overlays:
        target = source / overlay["destination"]
        if target.is_symlink() or not target.resolve().is_relative_to(source.resolve()):
            raise MaintenanceError(f"test overlay escapes the source snapshot: {overlay['destination']}")
        data = (root / overlay["source"]).read_bytes()
        if target.exists() and target.read_bytes() != data:
            raise MaintenanceError(f"test overlay collides with upstream: {overlay['destination']}")
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data)
        oid = git(root, "hash-object", "-w", "--stdin", data=data)
        git(root, "update-index", "--add", "--cacheinfo", f"100644,{oid},{overlay['destination']}", env=env)
    git(root, "update-index", "--refresh", env=env)
    git(root, "diff-files", "--quiet", env=env)
    progress["tree"] = git(root, "write-tree", env=env)
    git(root, "update-ref", "refs/maintenance/trees/" + progress["tree"], progress["tree"])
    progress["status"] = "replayed"
    return progress["tree"]


def replay(root, output, commit=None):
    lock, series, _, overlays = verify(root)
    commit = full_sha(commit or lock["upstream"]["commit"])
    git(root, "cat-file", "-e", commit + "^{commit}")
    if commit == lock["upstream"]["commit"] and git(root, "rev-parse", commit + "^{tree}") != lock["upstream"]["tree"]:
        raise MaintenanceError("upstream tree does not match the lock")
    output = new_output(output)
    report = {
        "schema_version": 1, "started_at": now(), "commit": commit,
        "kind": "locked-baseline" if commit == lock["upstream"]["commit"] else "candidate",
        "baseline_status": lock["reproduction"].get("status", "unspecified"),
        "contract_scope": lock.get("scope"),
        "manifest_sha256": digest(root / "Patches/manifest.sha256"),
        "runner_sha256": digest(Path(__file__).resolve()),
        "status": "running", "runs": [], "semantic_acceptance": "not_run",
    }
    try:
        for index in (1, 2):
            progress = {"directory": f"run-{index}", "status": "running", "patches": []}
            report["runs"].append(progress)
            tree = apply_once(root, commit, output / f"run-{index}", series, overlays, progress)
            if report["kind"] == "locked-baseline" and tree != lock["reproduction"]["expected_tree"]:
                raise MaintenanceError("replayed tree differs from the captured reference")
        if report["runs"][0]["tree"] != report["runs"][1]["tree"]:
            raise MaintenanceError("two fresh replays produced different trees")
        report["status"] = "reproducible"
    except (MaintenanceError, OSError) as error:
        report.update(status="failed", error=str(error))
        raise MaintenanceError(str(error)) from error
    finally:
        report["finished_at"] = now()
        write_json(output / "report.json", report)
    return {"report": str(output / "report.json"), "status": report["status"], "tree": tree}


def compare(root, output, commit):
    lock, series, registry, _ = verify(root)
    commit = full_sha(commit)
    base = lock["upstream"]["commit"]
    git(root, "cat-file", "-e", commit + "^{commit}")
    output = new_output(output)
    changes = git(root, "diff", "--no-renames", "--name-only", base, commit).splitlines()
    log = git(root, "log", "--reverse", "--format=%H%x09%cs%x09%s", f"{base}..{commit}")
    (output / "commits.tsv").write_text(log + "\n")
    (output / "upstream.diff").write_text(git(root, "diff", "--no-ext-diff", "--binary", base, commit) + "\n")
    contracts = read_json(root / "Contracts/contracts.json")
    reviews = []
    for name in series:
        info = registry[name]
        watch = set(info["watch_paths"])
        for contract in info["contracts"]:
            watch.update(contracts[contract]["watch_paths"])
        relevant = [p for p in changes if any(p == w or p.startswith(w.rstrip("/") + "/") for w in watch)]
        reviews.append({"patch": name, "contracts": info["contracts"], "related_changes": relevant, "disposition": "needs-review"})
    counts = git(root, "rev-list", "--left-right", "--count", f"{base}...{commit}").split()
    report = {
        "schema_version": 1, "checked_at": now(), "remote": REMOTE, "branch": BRANCH,
        "base": base, "candidate": commit, "base_only_commits": int(counts[0]),
        "candidate_only_commits": int(counts[1]), "changed_files": changes,
        "manifest_sha256": digest(root / "Patches/manifest.sha256"),
        "patch_reviews": reviews, "disposition": "not-accepted",
        "note": "Path overlap selects review scope; no overlap does not establish semantic equivalence.",
    }
    write_json(output / "report.json", report)
    return {"report": str(output / "report.json"), "commits": int(counts[1]), "changed_files": len(changes)}


def test_workspace(root, workspace, suite):
    verify(root)
    workspace = workspace.resolve()
    report = read_json(workspace / "report.json")
    if report["status"] != "reproducible":
        raise MaintenanceError("tests require a successful replay")
    if report["manifest_sha256"] != digest(root / "Patches/manifest.sha256"):
        raise MaintenanceError("inputs changed after replay; generate a fresh workspace")
    plans = read_json(root / "Tests/commands.json")
    if suite not in plans:
        raise MaintenanceError(f"unknown test suite: {suite}")
    run_info = report["runs"][0]
    source = workspace / run_info["directory"] / "source"
    env = os.environ.copy()
    env["GIT_INDEX_FILE"] = str(workspace / run_info["directory"] / "index")
    env["GIT_WORK_TREE"] = str(source)
    git(root, "diff-files", "--quiet", env=env)
    if git(root, "write-tree", env=env) != run_info["tree"]:
        raise MaintenanceError("the replay index changed")
    output = new_output(workspace / ("tests-" + suite))
    result = {
        "suite": suite, "commit": report["commit"], "tree": run_info["tree"],
        "manifest_sha256": report["manifest_sha256"], "started_at": now(),
        "runner_sha256": digest(Path(__file__).resolve()),
        "contract_scope": report.get("contract_scope"),
        "status": "running", "commands": [], "router_acceptance": "not_run",
    }
    version = f"smart-u{report['commit'][:12]}-p{report['manifest_sha256'][:12]}"
    try:
        result["go_version"] = run(["go", "version"])
        for i, command in enumerate(plans[suite], 1):
            argv = [s.format(output=str(output), version=version, workspace=str(workspace),
                             maintenance_root=str(ROOT), profile=str(root)) for s in command["argv"]]
            # The isolated Git index is for source validation only. Do not leak
            # it to Go or to programs that may inspect their own VCS context.
            command_env = os.environ.copy() | command.get("env", {})
            log = output / f"{i}.log"
            info = {"argv": argv, "env": command.get("env", {}), "log": log.name, "started_at": now()}
            result["commands"].append(info)
            print(f"running {suite}: {json.dumps(argv)}", flush=True)
            with log.open("w") as stream:
                completed = subprocess.run(argv, cwd=source, env=command_env, stdout=stream, stderr=subprocess.STDOUT)
            info.update(returncode=completed.returncode, finished_at=now())
            if completed.returncode:
                raise MaintenanceError(f"{suite} failed; see {log}")
        git(root, "diff-files", "--quiet", env=env)
        result["artifacts"] = [
            {"file": p.name, "sha256": digest(p), "bytes": p.stat().st_size}
            for p in sorted(output.iterdir()) if p.is_file() and p.suffix != ".log"
        ]
        result["status"] = "passed"
    except (MaintenanceError, OSError) as error:
        result.update(status="failed", error=str(error))
        raise MaintenanceError(str(error)) from error
    finally:
        result["finished_at"] = now()
        write_json(output / "report.json", result)
    return {"report": str(output / "report.json"), "status": result["status"], "version": version}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=ROOT)
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("verify")
    sub.add_parser("refresh-manifest")
    fetch_parser = sub.add_parser("fetch")
    fetch_parser.add_argument("--source-repo", type=Path)
    for name in ("replay", "compare"):
        p = sub.add_parser(name)
        p.add_argument("--output", type=Path, required=True)
        p.add_argument("--commit", required=name == "compare")
    test_parser = sub.add_parser("test")
    test_parser.add_argument("--workspace", type=Path, required=True)
    test_parser.add_argument("--suite", required=True)
    args = parser.parse_args()
    root = args.root.resolve()
    try:
        if args.command == "verify":
            lock, series, _, overlays = verify(root)
            result = {"status": "verified", "commit": lock["upstream"]["commit"], "patches": len(series), "test_overlays": len(overlays), "contract_scope": lock.get("scope")}
        elif args.command == "refresh-manifest":
            _, series, _, overlays = inputs(root)
            (root / "Patches/manifest.sha256").write_text(manifest_text(root, series, overlays))
            result = {"status": "manifest-refreshed"}
        elif args.command == "fetch":
            result = fetch(root, args.source_repo)
        elif args.command == "replay":
            result = replay(root, args.output, args.commit)
        elif args.command == "compare":
            result = compare(root, args.output, args.commit)
        else:
            result = test_workspace(root, args.workspace, args.suite)
        print(json.dumps(result, ensure_ascii=False, indent=2))
        return 0
    except (MaintenanceError, KeyError, ValueError, OSError) as error:
        print(f"mihomo maintenance error: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
