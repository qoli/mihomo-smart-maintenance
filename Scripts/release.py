#!/usr/bin/env python3
"""Plan, verify and publish one immutable Smart release from a manual CI run."""

from __future__ import annotations

import argparse
import hashlib
import http.client
import json
import mimetypes
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tarfile
import urllib.error
import urllib.parse
import urllib.request

import containers
import distribute as d

ROOT = d.ROOT
Error = d.Error


class GitHubError(Error):
    def __init__(self, status, payload):
        self.status = status
        super().__init__(f"GitHub returned HTTP {status}: {json.dumps(payload)}")


class GitHub:
    def __init__(self, repository):
        if not re.fullmatch(r"[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+", repository):
            raise Error("repository must be owner/name")
        self.repository = repository
        self.prefix = "/repos/" + repository
        token = os.environ.get("GH_TOKEN") or os.environ.get("GITHUB_TOKEN")
        self.headers = {"Accept": "application/vnd.github+json", "User-Agent": "mihomo-smart-maintenance",
                        "X-GitHub-Api-Version": "2022-11-28", "Content-Type": "application/json"}
        if token:
            self.headers["Authorization"] = "Bearer " + token

    def request(self, method, path, value=None):
        data = None if value is None else json.dumps(value).encode()
        req = urllib.request.Request("https://api.github.com" + self.prefix + path,
                                     data=data, headers=self.headers, method=method)
        try:
            with urllib.request.urlopen(req) as response:
                return json.load(response)
        except urllib.error.HTTPError as error:
            data = error.read().decode(errors="replace")
            try:
                payload = json.loads(data)
            except ValueError:
                payload = data
            raise GitHubError(error.code, payload) from error

    def optional(self, path):
        try:
            return self.request("GET", path)
        except GitHubError as error:
            if error.status == 404:
                return None
            raise

    def upload(self, release_id, path):
        headers = self.headers | {"Content-Type": mimetypes.guess_type(path.name)[0] or "application/octet-stream",
                                  "Content-Length": str(path.stat().st_size)}
        endpoint = self.prefix + f"/releases/{release_id}/assets?" + urllib.parse.urlencode({"name": path.name})
        connection = http.client.HTTPSConnection("uploads.github.com")
        try:
            with path.open("rb") as stream:
                connection.request("POST", endpoint, body=stream, headers=headers)
            response = connection.getresponse()
            payload = json.loads(response.read())
            if response.status != 201:
                raise GitHubError(response.status, payload)
            return payload
        finally:
            connection.close()


def tag_name(value):
    # This is the registry's tag grammar and length, also valid for Git tags.
    if not re.fullmatch(r"[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}", value) or value in {"alpha", "latest"}:
        raise Error("release tag must be a distinct Docker-compatible tag (not alpha/latest)")
    d.m.run(["git", "check-ref-format", "refs/tags/" + value], cwd=ROOT)
    return value


def checkout():
    commit = d.m.run(["git", "rev-parse", "HEAD"], cwd=ROOT)
    d.m.full_sha(commit)
    if d.m.run(["git", "status", "--porcelain"], cwd=ROOT):
        raise Error("release requires a clean, committed checkout")
    if os.environ.get("GITHUB_SHA", commit) != commit:
        raise Error("checkout does not match the dispatched workflow SHA")
    return commit


def plan(repository, tag, prerelease, output, api=None):
    commit = checkout()
    tag = tag_name(tag or "smart-" + commit[:12])
    api = api or GitHub(repository)
    encoded = urllib.parse.quote(tag, safe="")
    if api.optional("/releases/tags/" + encoded) is not None or api.optional("/git/ref/tags/" + encoded) is not None:
        raise Error("release/tag already exists; choose a new delivery tag or rerun only the failed publish job")
    profile = d.selected_profile(d.policy()[0])
    lock, _, _, _ = d.m.verify(profile)
    result = {"schema_version": 1, "repository": repository, "tag": tag, "prerelease": prerelease,
              "maintenance_commit": commit, "upstream_commit": lock["upstream"]["commit"],
              "manifest_sha256": d.sha(profile / "Patches/manifest.sha256"), "recipe": d.recipe(),
              "image": "ghcr.io/" + repository.lower(),
              "channel": "alpha" if prerelease else "latest",
              "product_acceptance": lock.get("adoption", {}).get("product_acceptance", "separate-evidence-required")}
    output.parent.mkdir(parents=True, exist_ok=True)
    with output.open("x") as stream:
        json.dump(result, stream, ensure_ascii=False, indent=2)
        stream.write("\n")
    return result


def verify_plan(value):
    if value["maintenance_commit"] != checkout() or value["recipe"] != d.recipe():
        raise Error("release plan does not match this committed checkout/recipe")
    tag_name(value["tag"])
    if value["image"] != "ghcr.io/" + value["repository"].lower():
        raise Error("release image repository differs from its GitHub repository")
    profile = d.selected_profile(d.policy()[0])
    lock, _, _, _ = d.m.verify(profile)
    if (value["upstream_commit"] != lock["upstream"]["commit"]
            or value["manifest_sha256"] != d.sha(profile / "Patches/manifest.sha256")
            or value["channel"] != ("alpha" if value["prerelease"] else "latest")):
        raise Error("release plan source/channel mismatch")


def bundle(distribution, container_directory, release_plan, output):
    value = d.m.read_json(release_plan)
    verify_plan(value)
    catalog = d.verify_catalog(distribution)
    image = d.m.read_json(container_directory / "report.json")
    archive = container_directory / "image.oci.tar"
    if (image["status"] != "oci-built" or image["identity"] != catalog["identity"]
            or image["recipe"] != catalog["recipe"] or image["build_source_tree"] != catalog["build_source_tree"]
            or image["maintenance_commit"] != value["maintenance_commit"]
            or image["execution_gate"] != "each-platform-core-sha-version-and-isolated-smart-config-test"
            or image["archive"]["sha256"] != d.sha(archive)
            or image["archive"]["bytes"] != archive.stat().st_size
            or image["platforms"] != containers.policy()["platforms"]):
        raise Error("container image is not the verified complete distribution")
    if containers.inspect_oci(archive, image["platforms"]) != image["image"]:
        raise Error("transported OCI image disagrees with its report")
    output = d.m.new_output(output)
    assets = output / "assets"
    assets.mkdir()
    for row in catalog["assets"]:
        shutil.copyfile(distribution / row["file"], assets / row["file"])
    for name in ("catalog.json", "version.txt"):
        shutil.copyfile(distribution / name, assets / name)
    provenance = assets / "provenance.tar.gz"
    d.tar_gz(provenance, [(str(p.relative_to(distribution)), p) for p in (distribution / "provenance").iterdir()],
             catalog["identity"]["source_date_epoch"])
    shutil.copyfile(container_directory / "report.json", assets / "container.json")
    inputs = container_directory / image["inputs"]["file"]
    if d.sha(inputs) != image["inputs"]["sha256"] or inputs.stat().st_size != image["inputs"]["bytes"]:
        raise Error("container rebuild inputs differ from their report")
    shutil.copyfile(inputs, assets / inputs.name)
    manifest = value | {"identity": catalog["identity"], "build_source_tree": catalog["build_source_tree"],
                        "core_version": (distribution / "version.txt").read_text().strip(),
                        "image_digest": image["image"]["digest"], "image_archive": image["archive"],
                        "container_platforms": image["image"]["platforms"],
                        "assets": [{"file": p.name, "sha256": d.sha(p), "bytes": p.stat().st_size}
                                   for p in sorted(assets.iterdir())]}
    d.m.write_json(assets / "release.json", manifest)
    d.checksums(assets, sorted(assets.iterdir()))
    notes = (f"Mihomo Smart `{manifest['core_version']}`\n\n"
             f"Maintenance: `{value['maintenance_commit']}`\n"
             f"Direct Alpha upstream: `{value['upstream_commit']}`\n"
             f"Patch manifest SHA-256: `{value['manifest_sha256']}`\n"
             f"Build recipe SHA-256: `{value['recipe']['sha256']}`\n\n"
             "Includes the original 90-target binary matrix, DEB/RPM/Pacman packages, "
             "toolchain.tar.gz, vendor.tar.gz, version.txt and checksums.txt. "
             "source.tar.gz contains the patched source and exact maintenance inputs.\n\n"
             f"Four-platform container: `{value['image']}@{image['image']['digest']}`\n\n"
             f"Product acceptance: **{value['product_acceptance']}**. "
             "CI/source/build success does not replace product acceptance; see Distribution/README.md.\n")
    (output / "notes.md").write_text(notes)
    return {"status": "release-prepared", "directory": str(output), "assets": len(list(assets.iterdir()))}


def verify_bundle(directory):
    assets = directory / "assets"
    value = d.m.read_json(assets / "release.json")
    verify_plan(value)
    paths = {p.name: p for p in assets.iterdir() if p.is_file() and not p.is_symlink()}
    checksums = {}
    for line in (assets / "checksums.txt").read_text().splitlines():
        match = re.fullmatch(r"([0-9a-f]{64})  ([^/\\]+)", line)
        if not match or match[2] in checksums or match[2] not in paths:
            raise Error("invalid release checksum entry")
        checksums[match[2]] = match[1]
    if set(checksums) != set(paths) - {"checksums.txt"}:
        raise Error("release checksum coverage is incomplete")
    for name, digest in checksums.items():
        if d.sha(paths[name]) != digest:
            raise Error("release checksum mismatch: " + name)
    expected = {r["file"] for r in value["assets"]} | {"release.json", "checksums.txt"}
    if set(paths) != expected:
        raise Error("release contains missing or unexpected assets")
    catalog = d.m.read_json(assets / "catalog.json")
    version = value["core_version"]
    required = {"source.tar.gz", "vendor.tar.gz", "toolchain.tar.gz"}
    policy = d.policy()[0]
    for spec in policy["targets"]:
        stem = f"mihomo-{spec['goos']}-{spec['output']}-{version}"
        required.add(stem + (".zip" if spec["goos"] == "windows" else ".gz"))
        required.update(stem + "." + ("pkg.tar.zst" if key == "pacman" else fmt)
                        for key, fmt in policy["package_formats"].items() if spec.get(key))
    if (catalog["status"] != "complete-artifact-set" or catalog["missing_targets"]
            or catalog["identity"] != value["identity"] or catalog["recipe"] != value["recipe"]
            or {a["file"] for a in catalog["assets"]} != required
            or set(paths) != required | {"catalog.json", "version.txt", "provenance.tar.gz", "container.json", "container-inputs.tar.gz", "release.json", "checksums.txt"}):
        raise Error("release is missing part of the complete original artifact matrix")
    for row in value["assets"]:
        if checksums[row["file"]] != row["sha256"] or paths[row["file"]].stat().st_size != row["bytes"]:
            raise Error("release manifest asset mismatch")
    return value, paths


def verify_remote_tag(api, value):
    ref = api.request("GET", "/git/ref/tags/" + urllib.parse.quote(value["tag"], safe=""))["object"]
    while ref["type"] == "tag":
        ref = api.request("GET", "/git/tags/" + ref["sha"])["object"]
    if ref["type"] != "commit" or ref["sha"] != value["maintenance_commit"]:
        raise Error("published Git tag does not identify the dispatched maintenance commit")


def registry_digest(image, authfile, output, report, optional=False):
    argv = ["skopeo", "inspect", "--raw", "--authfile", str(authfile), "docker://" + image]
    result = subprocess.run(argv, capture_output=True)
    if result.returncode:
        # Only an explicit unknown manifest means absence. Auth/network errors fail.
        error = result.stderr.decode(errors="replace")
        if optional and ("manifest unknown" in error.lower() or "name unknown" in error.lower()):
            return None
        raise Error("registry inspection failed: " + error)
    return "sha256:" + hashlib.sha256(result.stdout).hexdigest()


def publish(directory, container_directory, output, api=None):
    value, paths = verify_bundle(directory)
    archive = container_directory / value["image_archive"]["file"]
    if d.sha(archive) != value["image_archive"]["sha256"]:
        raise Error("publication OCI archive checksum mismatch")
    if containers.inspect_oci(archive, value["container_platforms"])["digest"] != value["image_digest"]:
        raise Error("publication OCI image digest mismatch")
    output = d.m.new_output(output)
    api = api or GitHub(value["repository"])
    report = {"status": "publishing", "plan": value, "commands": [], "started_at": d.m.now()}
    authfile = output / "registry-auth.json"
    try:
        release = api.optional("/releases/tags/" + urllib.parse.quote(value["tag"], safe=""))
        already_published = bool(release and not release["draft"])
        if release and release["target_commitish"] != value["maintenance_commit"]:
            raise Error("existing draft targets another maintenance commit")
        if not release:
            existing_tag = api.optional("/git/ref/tags/" + urllib.parse.quote(value["tag"], safe=""))
            if existing_tag is not None:
                raise Error("tag exists without this draft; refusing to rebind it")
            release = api.request("POST", "/releases", {"tag_name": value["tag"],
                      "target_commitish": value["maintenance_commit"], "name": "Mihomo Smart " + value["tag"],
                      "draft": True, "prerelease": value["prerelease"], "body": (directory / "notes.md").read_text()})
        report["release_id"] = release["id"]
        report["draft_url"] = release["html_url"]
        if api.optional("/git/ref/tags/" + urllib.parse.quote(value["tag"], safe="")) is not None:
            verify_remote_tag(api, value)
        remote = {a["name"]: a for a in release["assets"]}
        if set(remote) - set(paths):
            raise Error("existing draft contains unrecognized assets")
        if already_published and set(remote) != set(paths):
            raise Error("published release is immutable and has a different asset set")
        for name, path in sorted(paths.items()):
            asset = remote.get(name) or api.upload(release["id"], path)
            if (asset["state"] != "uploaded" or asset["size"] != path.stat().st_size
                    or asset.get("digest") != "sha256:" + d.sha(path)):
                raise Error("uploaded/draft asset disagrees with exact prepared bytes: " + name)
        # Resolve every uploaded asset again before making the draft public.
        release = api.request("GET", f"/releases/{release['id']}")
        if {a["name"] for a in release["assets"]} != set(paths):
            raise Error("remote release asset set is incomplete")
        for asset in release["assets"]:
            path = paths[asset["name"]]
            if asset.get("digest") != "sha256:" + d.sha(path) or asset["size"] != path.stat().st_size:
                raise Error("remote release asset verification failed")
        token = os.environ.get("GH_TOKEN") or os.environ.get("GITHUB_TOKEN")
        actor = os.environ.get("GITHUB_ACTOR")
        if not token or not actor:
            raise Error("registry publication requires the dispatched token and actor")
        authfile.touch(mode=0o600, exist_ok=False)
        authfile.write_text('{"auths": {}}\n')
        login = subprocess.run(["skopeo", "login", "--authfile", str(authfile), "--username", actor,
                                "--password-stdin", "ghcr.io"], input=token.encode(), capture_output=True)
        if login.returncode:
            raise Error("registry login failed: " + login.stderr.decode(errors="replace"))
        immutable = value["image"] + ":" + value["tag"]
        existing = registry_digest(immutable, authfile, output, report, optional=True)
        if existing not in (None, value["image_digest"]):
            raise Error("immutable container tag already refers to different bytes")
        if existing is None:
            d.invoke(["skopeo", "copy", "--all", "--preserve-digests", "--authfile", str(authfile),
                      "oci-archive:" + str(archive), "docker://" + immutable], output, report, cwd=ROOT, env=os.environ.copy())
        if registry_digest(immutable, authfile, output, report) != value["image_digest"]:
            raise Error("published container digest differs from the verified OCI image")
        if already_published:
            published = release
        else:
            published = api.request("PATCH", f"/releases/{release['id']}", {"draft": False,
                        "prerelease": value["prerelease"], "make_latest": "false" if value["prerelease"] else "true"})
        if published["draft"] or published["tag_name"] != value["tag"]:
            raise Error("GitHub did not publish the planned release")
        verify_remote_tag(api, value)
        report["release_url"] = published["html_url"]
        # Mutable image channels are updated only after the immutable release exists.
        channel = value["image"] + ":" + value["channel"]
        d.invoke(["skopeo", "copy", "--all", "--preserve-digests", "--authfile", str(authfile),
                  "docker://" + immutable, "docker://" + channel], output, report, cwd=ROOT, env=os.environ.copy())
        if registry_digest(channel, authfile, output, report) != value["image_digest"]:
            raise Error("published container channel digest differs")
        report.update(status="published", image=immutable, channel=channel, image_digest=value["image_digest"])
    except (Error, OSError, ValueError, KeyError, http.client.HTTPException) as error:
        report.update(status="failed", error=str(error))
        raise
    finally:
        authfile.unlink(missing_ok=True)
        report["finished_at"] = d.m.now()
        d.m.write_json(output / "report.json", report)
    return {k: report[k] for k in ("status", "release_url", "image", "image_digest")}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    p = sub.add_parser("plan")
    p.add_argument("--repository", required=True)
    p.add_argument("--tag", default="")
    p.add_argument("--prerelease", choices=("true", "false"), default="true")
    p.add_argument("--output", type=Path, required=True)
    p = sub.add_parser("bundle")
    p.add_argument("--distribution", type=Path, required=True)
    p.add_argument("--container", type=Path, required=True)
    p.add_argument("--plan", type=Path, required=True)
    p.add_argument("--output", type=Path, required=True)
    p = sub.add_parser("publish")
    p.add_argument("--bundle", type=Path, required=True)
    p.add_argument("--container", type=Path, required=True)
    p.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    try:
        if args.command == "plan":
            result = plan(args.repository, args.tag, args.prerelease == "true", args.output)
        elif args.command == "bundle":
            result = bundle(args.distribution, args.container, args.plan, args.output)
        else:
            result = publish(args.bundle, args.container, args.output)
        print(json.dumps(result, ensure_ascii=False, indent=2))
        return 0
    except (Error, OSError, ValueError, KeyError, tarfile.TarError, http.client.HTTPException) as error:
        print(f"release error: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
