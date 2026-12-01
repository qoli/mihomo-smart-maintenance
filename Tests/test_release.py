"""Publication integrity and recovery; synthetic bytes never represent a core build."""

import copy
import hashlib
import io
import json
import os
from pathlib import Path
import subprocess
import sys
import tarfile
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).parents[1] / "Scripts"))
import containers as c
import distribute as d
import release as r


def oci_fixture(path, platforms):
    blobs = {}

    def blob(value, media, platform=None):
        data = json.dumps(value).encode()
        digest = hashlib.sha256(data).hexdigest()
        blobs["blobs/sha256/" + digest] = data
        row = {"mediaType": media, "size": len(data), "digest": "sha256:" + digest}
        if platform:
            row["platform"] = platform
        return row

    manifests = []
    for name in platforms:
        parts = name.split("/")
        platform = {"os": parts[0], "architecture": parts[1]}
        if len(parts) == 3:
            platform["variant"] = parts[2]
        config = blob(platform, "application/vnd.oci.image.config.v1+json")
        layer = blob({"test-only-layer": name}, "application/vnd.oci.image.layer.v1.tar")
        manifests.append(blob({"schemaVersion": 2, "config": config, "layers": [layer]},
                              "application/vnd.oci.image.manifest.v1+json", platform))
    reference = blob({"schemaVersion": 2, "manifests": manifests}, "application/vnd.oci.image.index.v1+json")
    blobs["index.json"] = json.dumps({"schemaVersion": 2, "manifests": [reference]}).encode()
    with tarfile.open(path, "w") as archive:
        for name, data in blobs.items():
            info = tarfile.TarInfo(name)
            info.size = len(data)
            archive.addfile(info, io.BytesIO(data))
    return c.inspect_oci(path, platforms)


class FakeGitHub:
    def __init__(self, commit):
        self.commit, self.release, self.calls = commit, None, []
        self.corrupt_upload = False

    def optional(self, path):
        if path.startswith("/releases/tags/"):
            return copy.deepcopy(self.release)
        if path.startswith("/git/ref/"):
            return {"object": {"type": "commit", "sha": self.commit}} if self.release and not self.release["draft"] else None
        raise AssertionError(path)

    def request(self, method, path, value=None):
        self.calls.append((method, path))
        if method == "POST":
            self.release = value | {"id": 1, "html_url": "https://example.test/release", "assets": []}
        elif method == "PATCH":
            self.release.update(value)
        elif path.startswith("/git/ref/"):
            return {"object": {"type": "commit", "sha": self.commit}}
        return copy.deepcopy(self.release)

    def upload(self, release_id, path):
        self.calls.append(("UPLOAD", path.name))
        asset = {"name": path.name, "size": path.stat().st_size, "state": "uploaded",
                 "digest": "sha256:" + ("0" * 64 if self.corrupt_upload else d.sha(path))}
        self.release["assets"].append(asset)
        return asset


class ReleaseTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.path = Path(tmp.name)
        self.commit = "1" * 40
        self.clean = patch.object(r, "checkout", return_value=self.commit)
        self.clean.start()
        self.addCleanup(self.clean.stop)

    def distribution(self, selected=None):
        policy, _ = d.policy()
        profile = d.selected_profile(policy)
        lock, _, _, _ = d.m.verify(profile)
        identity = {"profile": str(profile.relative_to(d.ROOT)), "upstream_commit": lock["upstream"]["commit"],
                    "manifest_sha256": d.sha(profile / "Patches/manifest.sha256"),
                    "source_tree": lock["reproduction"]["expected_tree"], "source_date_epoch": 1700000000}
        version = f"smart-u{identity['upstream_commit'][:12]}-p{identity['manifest_sha256'][:12]}"
        common = {"identity": identity, "recipe": d.recipe(), "build_source_tree": "a" * 40}
        reports = []
        for spec in policy["targets"]:
            if selected is not None and spec["id"] not in selected:
                continue
            directory = self.path / spec["id"]
            directory.mkdir()
            binary = directory / "mihomo"
            binary.write_bytes(("synthetic executable " + spec["id"]).encode())
            archive = d.compressed_core(binary, spec, version, 1700000000, directory)
            paths = [archive]
            for key, fmt in policy["package_formats"].items():
                if spec.get(key):
                    path = directory / (archive.name.rsplit(".", 1)[0] + "." + ("pkg.tar.zst" if key == "pacman" else fmt))
                    path.write_bytes(b"synthetic package")
                    paths.append(path)
            row = common | {"status": "packaged", "target": spec, "version": version, "package_version": "0.0.0-test",
                            "binary": {"file": "mihomo", "sha256": d.sha(binary), "bytes": binary.stat().st_size},
                            "assets": [self.asset(p) for p in paths],
                            "package_checks": [{"file": p.name} for p in paths[1:]],
                            "execution_gate": "upx-test-and-before-after-version-and-smart-config-test",
                            "test_gate": "full-native-and-with-gvisor-no-skip-flags"}
            report = directory / "report.json"
            d.m.write_json(report, row)
            reports.append(report)
        directory = self.path / "source"
        directory.mkdir()
        paths = []
        for name in ("source.tar.gz", "vendor.tar.gz", "toolchain.tar.gz"):
            p = directory / name
            p.write_bytes(b"synthetic source")
            paths.append(p)
        report = directory / "report.json"
        d.m.write_json(report, common | {"status": "bundled", "assets": [self.asset(p) for p in paths]})
        reports.append(report)
        output = self.path / "distribution"
        d.assemble(reports, output, complete=selected is None)
        return output

    @staticmethod
    def asset(path):
        return {"file": path.name, "sha256": d.sha(path), "bytes": path.stat().st_size}

    def prepared(self):
        distribution = self.distribution()
        catalog = d.verify_catalog(distribution)
        image = self.path / "container"
        image.mkdir()
        archive = image / "image.oci.tar"
        info = oci_fixture(archive, c.policy()["platforms"])
        inputs = image / "container-inputs.tar.gz"
        inputs.write_bytes(b"synthetic rebuild inputs")
        d.m.write_json(image / "report.json", {"status": "oci-built", "identity": catalog["identity"],
                     "recipe": catalog["recipe"], "build_source_tree": catalog["build_source_tree"],
                     "maintenance_commit": self.commit, "platforms": c.policy()["platforms"], "image": info,
                     "archive": self.asset(archive), "inputs": self.asset(inputs),
                     "execution_gate": "each-platform-core-sha-version-and-isolated-smart-config-test"})
        plan = self.path / "plan.json"
        self.api = FakeGitHub(self.commit)
        r.plan("qoli/mihomo-smart-maintenance", "test-delivery", True, plan, self.api)
        bundle = self.path / "release"
        r.bundle(distribution, image, plan, bundle)
        return bundle, image

    def test_complete_release_preserves_every_original_asset_shape(self):
        directory = self.distribution()
        catalog = d.verify_catalog(directory)
        fixture = json.loads((Path(__file__).parent / "Fixtures/alpha-release-assets.json").read_text())
        old = {name.replace(fixture["version"], "VERSION") for name in fixture["assets"]}
        version = (directory / "version.txt").read_text().strip()
        actual = {a["file"].replace(version, "VERSION") for a in catalog["assets"]} | {"version.txt", "checksums.txt"}
        self.assertEqual(old - actual, set())
        self.assertEqual(len(old), 128)
        self.assertEqual(len(catalog["cores"]), 90)

    def test_transport_tampering_is_rejected(self):
        directory = self.distribution()
        (directory / "version.txt").write_text("changed")
        with self.assertRaisesRegex(d.Error, "checksum mismatch"):
            d.verify_catalog(directory)

    def test_selected_set_cannot_enter_complete_publication(self):
        directory = self.distribution({"linux-amd64-compatible"})
        self.assertEqual(d.verify_catalog(directory, require_complete=False)["status"], "selected-artifacts")
        with self.assertRaisesRegex(d.Error, "incomplete"):
            d.verify_catalog(directory)

    def test_container_selects_verified_original_platform_cores(self):
        directory = self.distribution()
        geo = self.path / "geoip"
        geo.write_bytes(b"synthetic geodata")
        files = [{"file": name, "url": "https://example.test/" + name,
                  "sha256": d.sha(geo), "bytes": geo.stat().st_size} for name in c.policy()["geodata_source"]["files"]]
        with patch.object(c, "resolve_geodata", return_value=files), patch.object(d, "download", return_value=geo):
            report = c.prepare(directory, self.path / "image-context", self.path / "cache")
        self.assertEqual(set(report["cores"]), {"linux/386", "linux/amd64", "linux/arm64", "linux/arm/v7"})
        self.assertEqual(report["cores"]["linux/amd64"]["target"]["id"], "linux-amd64-v1")
        self.assertTrue((self.path / "image-context/container-inputs.tar.gz").is_file())

    def test_incomplete_oci_platforms_are_rejected(self):
        archive = self.path / "image.tar"
        oci_fixture(archive, ["linux/amd64"])
        with self.assertRaisesRegex(d.Error, "platform set differs"):
            c.inspect_oci(archive, c.policy()["platforms"])

    def test_oci_layer_corruption_is_rejected(self):
        archive = self.path / "image.tar"
        oci_fixture(archive, ["linux/amd64"])
        with tarfile.open(archive) as source:
            entries = [(m, source.extractfile(m).read()) for m in source.getmembers()]
        for index, (member, data) in enumerate(entries):
            if b"test-only-layer" in data:
                entries[index] = (member, data.replace(b"test-only-layer", b"BAD!-only-layer"))
        with tarfile.open(archive, "w") as target:
            for member, data in entries:
                target.addfile(member, io.BytesIO(data))
        with self.assertRaisesRegex(d.Error, "checksum mismatch"):
            c.inspect_oci(archive, ["linux/amd64"])

    def test_every_ci_entrypoint_is_manual(self):
        for workflow in (d.ROOT / ".github/workflows").glob("*.yml"):
            text = workflow.read_text()
            self.assertIn("\non:\n  workflow_dispatch:", text)
            self.assertNotRegex(text, r"\n  (push|pull_request|schedule|workflow_run|workflow_call):")

    def test_unverifiable_geodata_is_not_downloaded(self):
        source = {"geodata_source": {"api": "https://example.test/api", "files": ["geoip.dat"]}}
        response = io.BytesIO(json.dumps({"assets": [{"name": "geoip.dat"}]}).encode())
        with patch.object(c.urllib.request, "urlopen", return_value=response):
            with self.assertRaisesRegex(d.Error, "no SHA-256"):
                c.resolve_geodata(source)

    def test_invalid_tags_and_existing_delivery_are_rejected(self):
        for tag in ["latest", "alpha", "../bad", "$(touch x)", "tag with spaces", "bad..tag", "tag.", "tag.lock"]:
            with self.assertRaises(d.Error):
                r.tag_name(tag)
        api = FakeGitHub(self.commit)
        api.release = {"draft": False}
        with self.assertRaisesRegex(d.Error, "already exists"):
            r.plan("qoli/mihomo-smart-maintenance", "existing", True, self.path / "plan.json", api)

    def test_api_auth_or_network_failure_is_not_missing_release(self):
        api = r.GitHub("qoli/mihomo-smart-maintenance")
        for code in [401, 403, 429, 500]:
            with patch.object(api, "request", side_effect=r.GitHubError(code, {"message": "failure"})):
                with self.assertRaises(r.GitHubError):
                    api.optional("/releases/tags/test")

    def test_wrong_uploaded_digest_never_publishes_or_pushes(self):
        bundle, image = self.prepared()
        self.api.corrupt_upload = True
        with patch.object(d, "invoke") as invoke:
            with self.assertRaisesRegex(d.Error, "disagrees"):
                r.publish(bundle, image, self.path / "receipt", self.api)
            invoke.assert_not_called()
        self.assertFalse(any(method == "PATCH" for method, _ in self.api.calls))
        self.assertTrue(self.api.release["draft"])
        self.assertEqual(d.m.read_json(self.path / "receipt/report.json")["status"], "failed")

    def publish_context(self, bundle, image, *, existing=False):
        digest = d.m.read_json(bundle / "assets/release.json")["image_digest"]
        lookups = [digest if existing else None, digest, digest]
        environment = {"GH_TOKEN": "test-token-never-logged", "GITHUB_ACTOR": "test-actor"}
        original_run = subprocess.run

        def command(argv, **kwargs):
            if argv[:2] == ["skopeo", "login"]:
                self.assertEqual(json.loads(Path(argv[3]).read_text()), {"auths": {}})
                return subprocess.CompletedProcess(argv, 0, b"", b"")
            return original_run(argv, **kwargs)

        with patch.dict(os.environ, environment), patch.object(r.subprocess, "run", side_effect=command), \
                patch.object(r, "registry_digest", side_effect=lookups), patch.object(d, "invoke") as invoke:
            result = r.publish(bundle, image, self.path / "receipt", self.api)
        self.assertEqual(result["status"], "published")
        self.assertFalse((self.path / "receipt/registry-auth.json").exists())
        self.assertNotIn(environment["GH_TOKEN"], (self.path / "receipt/report.json").read_text())
        return invoke

    def test_complete_bytes_are_verified_before_publication(self):
        bundle, image = self.prepared()
        invoke = self.publish_context(bundle, image)
        self.assertFalse(self.api.release["draft"])
        self.assertEqual(invoke.call_count, 2)
        self.assertEqual(self.api.calls[-1], ("GET", "/git/ref/tags/test-delivery"))

    def test_exact_published_delivery_can_repair_channel_without_asset_writes(self):
        bundle, image = self.prepared()
        _, paths = r.verify_bundle(bundle)
        self.api.release = {"id": 1, "draft": False, "target_commitish": self.commit,
                            "tag_name": "test-delivery", "html_url": "https://example.test/release",
                            "assets": [{"name": p.name, "size": p.stat().st_size, "state": "uploaded",
                                        "digest": "sha256:" + d.sha(p)} for p in paths.values()]}
        invoke = self.publish_context(bundle, image, existing=True)
        self.assertEqual(invoke.call_count, 1)
        self.assertFalse(any(method in {"POST", "PATCH", "UPLOAD"} for method, _ in self.api.calls))


if __name__ == "__main__":
    unittest.main()
