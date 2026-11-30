"""Run the actual consumer at an exact commit; never edit the user's checkout."""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile


def run(argv, **kwargs):
    result = subprocess.run(argv, capture_output=True, **kwargs)
    if result.returncode:
        raise RuntimeError(f"{argv!r} failed ({result.returncode})\n"
                           + result.stdout.decode(errors="replace")
                           + result.stderr.decode(errors="replace"))
    return result.stdout


parser = argparse.ArgumentParser()
parser.add_argument("--commit", required=True)
parser.add_argument("--fixture", required=True, type=Path)
parser.add_argument("--output", required=True, type=Path)
args = parser.parse_args()
if not re.fullmatch(r"[0-9a-f]{40}", args.commit):
    parser.error("an exact localClash commit is required")
output = args.output.resolve()
output.mkdir(parents=True, exist_ok=False)
reference = os.environ.get("MIHOMO_LOCALCLASH_SOURCE", "https://github.com/qoli/localClash.git")
report = {"status": "running", "repository": "https://github.com/qoli/localClash.git",
          "object_source": reference, "commit": args.commit,
          "fixture_sha256": hashlib.sha256(args.fixture.read_bytes()).hexdigest(),
          "scope": "native producer JSON -> actual consumer; no router"}
try:
    cache = output / "objects.git"
    run(["git", "init", "--bare", str(cache)])
    git = ["git", "--git-dir", str(cache)]
    run(git + ["fetch", "--no-tags", "--depth=1", reference, args.commit + ":refs/maintenance/consumer"])
    actual = run(git + ["rev-parse", "refs/maintenance/consumer"]).decode().strip()
    if actual != args.commit:
        raise RuntimeError("consumer commit does not match the requested source")
    source = output / "source"
    source.mkdir()
    with tarfile.open(fileobj=io.BytesIO(run(git + ["archive", args.commit]))) as archive:
        archive.extractall(source, filter="data")
    overlay = Path(__file__).with_name("localclash_consumer_test.go")
    target = source / "cmd/localclash-pools/maintenance_smart_test.go"
    if target.exists():
        raise RuntimeError("consumer overlay collides with the referenced checkout")
    shutil.copyfile(overlay, target)
    report["source_tree"] = run(git + ["rev-parse", args.commit + "^{tree}"]).decode().strip()
    env = os.environ.copy()
    env["MIHOMO_SMART_CONSUMER_FIXTURE"] = str(args.fixture.resolve())
    env["CGO_ENABLED"] = "0"
    argv = ["go", "test", "-buildvcs=false", "./cmd/localclash-pools", "-run",
            "^TestMaintenanceSmartProducerConsumer$", "-count=1", "-v"]
    report["argv"] = argv
    report["go_version"] = run(["go", "version"]).decode().strip()
    result = subprocess.run(argv, cwd=source, env=env, capture_output=True)
    (output / "consumer.log").write_bytes(result.stdout + result.stderr)
    report.update(returncode=result.returncode,
                  overlay_sha256=hashlib.sha256(overlay.read_bytes()).hexdigest(),
                  status="passed" if result.returncode == 0 else "failed")
    if result.returncode:
        raise RuntimeError("localClash consumer failed; see consumer.log")
except Exception as error:
    report.update(status="failed", error=str(error))
    raise
finally:
    (output / "report.json").write_text(json.dumps(report, indent=2) + "\n")
print(json.dumps(report, indent=2))
