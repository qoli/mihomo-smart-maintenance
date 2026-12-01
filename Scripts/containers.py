#!/usr/bin/env python3
"""Prepare and build the original four Alpha container platforms from verified cores."""

from __future__ import annotations

import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tarfile
import urllib.request

import distribute as d

ROOT = d.ROOT
Error = d.Error


def policy():
    value = d.m.read_json(ROOT / "Distribution/container.lock.json")
    if not re.fullmatch(r"alpine@sha256:[0-9a-f]{64}", value["base_image"]):
        raise Error("container base must be a checksum-pinned Alpine image index")
    targets = {r["id"] for r in d.policy()[0]["targets"]}
    if not set(value["platforms"].values()).issubset(targets):
        raise Error("container platform references an absent core target")
    return value


def resolve_geodata(config):
    source = config["geodata_source"]
    headers = {"Accept": "application/vnd.github+json", "User-Agent": "mihomo-smart-maintenance"}
    token = os.environ.get("GH_TOKEN") or os.environ.get("GITHUB_TOKEN")
    if token:
        headers["Authorization"] = "Bearer " + token
    with urllib.request.urlopen(urllib.request.Request(source["api"], headers=headers)) as response:
        release = json.load(response)
    assets = {a["name"]: a for a in release["assets"]}
    result = []
    for name in source["files"]:
        asset = assets[name]
        digest = asset.get("digest") or ""
        if not re.fullmatch(r"sha256:[0-9a-f]{64}", digest):
            raise Error("geodata release asset has no SHA-256 digest")
        result.append({"file": name, "url": asset["browser_download_url"], "sha256": digest[7:],
                       "bytes": asset["size"], "asset_id": asset["id"], "source": release["html_url"]})
    return result


def prepare(distribution, output, cache):
    catalog = d.verify_catalog(distribution, require_complete=False)
    config = policy()
    output = d.m.new_output(output)
    context = output / "context"
    context.mkdir()
    report = {"schema_version": 1, "status": "preparing", "identity": catalog["identity"],
              "recipe": catalog["recipe"], "build_source_tree": catalog["build_source_tree"],
              "platforms": config["platforms"], "base_image": config["base_image"],
              "geodata": [], "cores": {}, "commands": [], "started_at": d.m.now()}
    report["distribution_status"] = catalog["status"]
    try:
        for platform, target in config["platforms"].items():
            core = catalog["cores"][target]
            if core["target"]["goos"] != "linux":
                raise Error("container core is not Linux")
            directory = context / "cores" / platform.removeprefix("linux/").replace("/", "")
            directory.mkdir(parents=True)
            archive = d.m.relative_file(distribution, core["archive"]["file"])
            binary = directory / "mihomo"
            with gzip.open(archive) as src, binary.open("xb") as dst:
                shutil.copyfileobj(src, dst)
            if d.sha(binary) != core["binary"]["sha256"] or binary.stat().st_size != core["binary"]["bytes"]:
                raise Error(f"container executable differs from its target report: {target}")
            binary.chmod(0o755)
            (directory / "sha256.txt").write_text(f"{d.sha(binary)}  /mihomo\n")
            (directory / "asset-name.txt").write_text(archive.name + "\n")
            report["cores"][platform] = core
        data = context / "config"
        data.mkdir()
        report["geodata"] = resolve_geodata(config)
        for asset in report["geodata"]:
            if Path(asset["file"]).name != asset["file"]:
                raise Error("unsafe geodata filename")
            downloaded = d.download(asset, cache)
            if downloaded.stat().st_size != asset["bytes"]:
                raise Error("geodata size differs from its pinned input")
            shutil.copyfile(downloaded, data / asset["file"])
        (data / "geodata-provenance.json").write_text(json.dumps(report["geodata"], indent=2) + "\n")
        shutil.copyfile(ROOT / "Distribution/Dockerfile", context / "Dockerfile")
        d.m.write_json(context / "smoke.json", {"mode": "rule", "log-level": "silent",
                         "proxy-groups": [{"name": "ContainerSmoke", "type": "smart", "proxies": ["DIRECT"],
                                           "uselightgbm": False}], "rules": ["MATCH,ContainerSmoke"]})
        report["context_sha256"] = {str(p.relative_to(context)): d.sha(p) for p in sorted(context.rglob("*")) if p.is_file()}
        inputs = output / "container-inputs.tar.gz"
        entries = [(str(p.relative_to(context)), p) for p in data.iterdir()]
        entries += [("Dockerfile", context / "Dockerfile"), ("smoke.json", context / "smoke.json")]
        d.tar_gz(inputs, entries, catalog["identity"]["source_date_epoch"])
        report["inputs"] = {"file": inputs.name, "sha256": d.sha(inputs), "bytes": inputs.stat().st_size}
        report["status"] = "prepared"
    except (Error, OSError, ValueError) as error:
        report.update(status="failed", error=str(error))
        raise
    finally:
        d.m.write_json(output / "report.json", report)
    return report


def inspect_oci(path, expected_platforms):
    """Read the OCI index and verify its referenced bytes, including every layer."""
    with tarfile.open(path) as archive:
        members = {m.name.removeprefix("./"): m for m in archive.getmembers() if m.isfile()}

        def read(name):
            if name not in members:
                raise Error(f"missing OCI member: {name}")
            return archive.extractfile(members[name]).read()

        checked = set()

        def descriptor(row):
            digest = row["digest"]
            if not re.fullmatch(r"sha256:[0-9a-f]{64}", digest):
                raise Error("unsupported OCI descriptor digest")
            name = "blobs/sha256/" + digest.split(":", 1)[1]
            if name not in members or members[name].size != row["size"]:
                raise Error("OCI descriptor size mismatch")
            if digest not in checked:
                with archive.extractfile(members[name]) as stream:
                    if "sha256:" + hashlib.file_digest(stream, "sha256").hexdigest() != digest:
                        raise Error("OCI blob checksum mismatch")
                checked.add(digest)
            return name

        platforms = set()

        def walk(row):
            value = json.loads(read(descriptor(row)))
            if "manifests" in value:
                for child in value["manifests"]:
                    walk(child)
                return
            # BuildKit provenance is retained but is not an executable platform.
            platform = row.get("platform", {})
            if platform.get("os") == "linux":
                name = "linux/" + platform["architecture"]
                if platform["architecture"] == "arm":
                    name += "/" + platform.get("variant", "")
                platforms.add(name)
            descriptor(value["config"])
            for layer in value["layers"]:
                descriptor(layer)

        index = json.loads(read("index.json"))
        if len(index["manifests"]) != 1:
            raise Error("OCI archive must contain one multi-platform image reference")
        reference = index["manifests"][0]
        walk(reference)
        if platforms != set(expected_platforms):
            raise Error(f"OCI image platform set differs: {sorted(platforms)}")
        return {"digest": reference["digest"], "platforms": sorted(platforms), "verified_blobs": len(checked)}


def build(distribution, output, cache, maintenance_commit):
    d.m.full_sha(maintenance_commit)
    report = prepare(distribution, output, cache)
    output = output.resolve()
    archive = output / "image.oci.tar"
    identity = report["identity"]
    version = f"smart-u{identity['upstream_commit'][:12]}-p{identity['manifest_sha256'][:12]}"
    report.update(status="building", maintenance_commit=maintenance_commit, version=version)
    try:
        arguments = {"BASE_IMAGE": report["base_image"], "CORE_VERSION": version,
                     "MAINTENANCE_COMMIT": maintenance_commit, "UPSTREAM_COMMIT": identity["upstream_commit"],
                     "PATCH_MANIFEST": identity["manifest_sha256"]}
        argv = ["docker", "buildx", "build", "--platform", ",".join(report["platforms"]),
                "--progress", "plain", "--provenance=mode=max", "--metadata-file", str(output / "buildx.json"),
                "--output", "type=oci,dest=" + str(archive)]
        for key, value in arguments.items():
            argv += ["--build-arg", key + "=" + value]
        argv.append(str(output / "context"))
        d.invoke(argv, output, report, cwd=ROOT, env=os.environ.copy())
        report["image"] = inspect_oci(archive, report["platforms"])
        metadata = d.m.read_json(output / "buildx.json")
        if metadata["containerimage.digest"] != report["image"]["digest"]:
            raise Error("BuildKit digest differs from the verified OCI image")
        report["archive"] = {"file": archive.name, "sha256": d.sha(archive), "bytes": archive.stat().st_size}
        report["execution_gate"] = "each-platform-core-sha-version-and-isolated-smart-config-test"
        if d.recipe() != report["recipe"]:
            raise Error("container recipe changed during the image build")
        for name, digest in report["context_sha256"].items():
            if d.sha(output / "context" / name) != digest:
                raise Error("container build context changed during the image build")
        report["status"] = "oci-built" if report["distribution_status"] == "complete-artifact-set" else "diagnostic-oci-built"
    except (Error, OSError, ValueError, KeyError, tarfile.TarError) as error:
        report.update(status="failed", error=str(error))
        raise
    finally:
        report["finished_at"] = d.m.now()
        d.m.write_json(output / "report.json", report)
    return {"status": report["status"], "report": str(output / "report.json")}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--distribution", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--maintenance-commit", required=True)
    parser.add_argument("--cache", type=Path, default=ROOT / ".runtime/tool-archives")
    args = parser.parse_args()
    try:
        result = build(args.distribution, args.output, args.cache, args.maintenance_commit)
        print(json.dumps(result, indent=2))
        return 0
    except (Error, OSError, ValueError, KeyError, tarfile.TarError) as error:
        print(f"container distribution error: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
