"""Distribution boundaries: immutable tools, complete inputs and real archive payloads."""

import hashlib
import io
import json
import os
from pathlib import Path
import re
import sys
import tarfile
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).parents[1] / "Scripts"))
import distribute as d


class DistributionTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.path = Path(self.temporary.name)

    def test_all_legacy_targets_and_special_policies_are_preserved(self):
        plan, tools = d.policy()
        text = (d.ROOT / "Distribution/legacy-build.yml").read_text()
        rows = []
        for body in re.findall(r"^\s*-\s*\{([^}]+)\}", text, re.M):
            row = {}
            for entry in body.split(","):
                key, value = entry.strip().split(":", 1)
                value = value.strip().strip("'\"")
                row[key] = True if value == "true" else value
            row["id"] = row["goos"] + "-" + row["output"]
            rows.append(row)
        self.assertEqual(rows, plan["targets"])
        self.assertEqual(len(rows), 90)  # Historical distribution contract, not a new limit.
        self.assertEqual({r["id"] for r in rows if r.get("upx")}, {"linux-amd64-v1", "linux-arm64"})
        for row in rows:
            family = "loongarch-abi1" if row.get("abi") == "1" else row.get("goversion", plan["default_go_family"])
            self.assertIn(family + "-linux-amd64", tools["go"])
        self.assertIn("linux-amd64", tools["ndk"])

    def test_build_cleanup_preserves_evidence_and_other_tools(self):
        for status in ("packaged", "bundled", "failed"):
            with self.subTest(status=status):
                output = self.path / status
                tool = output / "tools/go-test"
                (tool / "go/bin").mkdir(parents=True)
                (tool / "go/bin/go").write_bytes(b"sdk")
                (tool / "tool.json").write_text("{}")
                other = output / "tools/nfpm"
                other.write_bytes(b"other")
                report = {"status": status, "tools": [{"kind": "go", "key": "test"}, {"kind": "nfpm"}]}
                d.finish_build_report(output, report)
                saved = json.loads((output / "report.json").read_text())
                self.assertEqual(saved["status"], status)
                self.assertTrue(saved["go_sdk_removed"])
                self.assertFalse((tool / "go").exists())
                self.assertTrue((tool / "tool.json").exists())
                self.assertEqual(other.read_bytes(), b"other")

    def test_cleanup_refuses_redirected_sdk_and_preserves_build_failure(self):
        outside = self.path / "outside"
        (outside / "go").mkdir(parents=True)
        output = self.path / "run"
        (output / "tools").mkdir(parents=True)
        (output / "tools/go-test").symlink_to(outside, target_is_directory=True)
        report = {"status": "failed", "error": "compiler failed", "tools": [{"kind": "go", "key": "test"}]}
        with patch("sys.stderr", io.StringIO()):
            d.finish_build_report(output, report)
        saved = json.loads((output / "report.json").read_text())
        self.assertEqual(saved["error"], "compiler failed")
        self.assertFalse(saved["go_sdk_removed"])
        self.assertIn("unexpected SDK path", saved["go_sdk_cleanup_error"])
        self.assertTrue((outside / "go").is_dir())

    def test_corrupt_cached_tool_fails_without_network_or_fallback(self):
        expected = hashlib.sha256(b"expected archive").hexdigest()
        cache = self.path / "cache"
        cache.mkdir()
        (cache / expected).write_bytes(b"wrong archive")
        with patch.object(d.urllib.request, "urlopen") as request:
            with self.assertRaisesRegex(d.Error, "cached tool archive checksum mismatch"):
                d.download({"url": "https://invalid.example/tool", "sha256": expected}, cache)
            request.assert_not_called()
        self.assertEqual((cache / expected).read_bytes(), b"wrong archive")

    def test_bad_download_preserves_first_bytes_and_does_not_seed_cache(self):
        expected = hashlib.sha256(b"expected").hexdigest()
        with patch.object(d.urllib.request, "urlopen", return_value=io.BytesIO(b"bad response")):
            with self.assertRaisesRegex(d.Error, "tool archive checksum mismatch"):
                d.download({"url": "https://invalid.example/tool", "sha256": expected}, self.path)
        self.assertFalse((self.path / expected).exists())
        self.assertEqual([p.read_bytes() for p in self.path.iterdir()], [b"bad response"])

    def test_tool_archive_cannot_escape_output(self):
        archive = self.path / "unsafe.tar"
        with tarfile.open(archive, "w") as tf:
            info = tarfile.TarInfo("../escaped")
            info.size = 4
            tf.addfile(info, io.BytesIO(b"data"))
        with self.assertRaises(tarfile.FilterError):
            d.extract(archive, self.path / "unpacked")
        self.assertFalse((self.path / "escaped").exists())

    def test_core_archives_are_reproducible_and_contain_the_executable(self):
        binary = self.path / "mihomo"
        binary.write_bytes(b"example executable bytes")
        for goos in ("linux", "windows"):
            outputs = [self.path / (goos + str(i)) for i in (1, 2)]
            artifacts = []
            for output in outputs:
                output.mkdir()
                artifacts.append(d.compressed_core(binary, {"goos": goos, "output": "amd64"}, "version", 1700000000, output))
                os.utime(binary, (1900000000, 1900000000))
            self.assertEqual(artifacts[0].read_bytes(), artifacts[1].read_bytes())

    def test_corresponding_source_archive_ignores_filesystem_metadata(self):
        source = self.path / "source.go"
        source.write_bytes(b"package main\n")
        first, second = self.path / "first.gz", self.path / "second.gz"
        d.tar_gz(first, [("source/main.go", source)], 1700000000)
        os.utime(source, (1900000000, 1900000000))
        d.tar_gz(second, [("source/main.go", source)], 1700000000)
        self.assertEqual(first.read_bytes(), second.read_bytes())
        with tarfile.open(first) as tf:
            info = tf.getmember("source/main.go")
            self.assertEqual((info.uid, info.gid, info.mtime), (0, 0, 1700000000))

    def test_ambient_go_flags_do_not_override_selected_build(self):
        cache = str(self.path / "explicit-cache")
        ambient = {"GOCACHE": cache, "GOFLAGS": "-race", "GOARM": "5", "GOAMD64": "v4", "CC": "/wrong/clang"}
        with patch.dict(os.environ, ambient), patch.object(d.m, "run") as lookup:
            env = d.go_environment(self.path / "go", {"goos": "linux", "goarch": "amd64", "goamd64": "v1"}, 1700000000)
        lookup.assert_not_called()
        self.assertEqual(env["GOCACHE"], cache)
        self.assertEqual(env["GOAMD64"], "v1")
        self.assertEqual(env["GOTOOLCHAIN"], "local")
        self.assertNotIn("GOFLAGS", env)
        self.assertNotIn("GOARM", env)
        self.assertNotIn("CC", env)

    def test_go_cache_is_resolved_before_disabling_user_go_settings(self):
        go = self.path / "go"
        goenv = str(self.path / "user-go-env")
        cache = str(self.path / "user-cache")

        def lookup(argv, *, cwd, env):
            self.assertEqual(argv, [str(go), "env", "GOCACHE"])
            self.assertEqual(cwd, d.ROOT)
            self.assertEqual(env["GOENV"], goenv)
            self.assertEqual(env["GOTOOLCHAIN"], "local")
            return cache

        with patch.dict(os.environ, {"GOENV": goenv}, clear=True), patch.object(d.m, "run", side_effect=lookup):
            env = d.go_environment(go, {"goos": "linux", "goarch": "amd64"}, 1700000000)
        self.assertEqual(env["GOCACHE"], cache)
        self.assertEqual(env["GOENV"], "off")

    def test_input_change_during_build_cannot_be_reported_as_success(self):
        profile = self.path / "profile"
        (profile / "Patches").mkdir(parents=True)
        manifest = profile / "Patches/manifest.sha256"
        manifest.write_bytes(b"original manifest")
        identity = {"manifest_sha256": d.sha(manifest)}
        fingerprint = {"sha256": "original recipe"}
        with patch.object(d.m, "verify"), patch.object(d, "recipe", return_value=fingerprint):
            d.inputs_unchanged(profile, identity, fingerprint)
            manifest.write_bytes(b"new manifest")
            with self.assertRaisesRegex(d.Error, "inputs changed during artifact creation"):
                d.inputs_unchanged(profile, identity, fingerprint)

    def reports(self):
        # The fixture uses the real selected profile; only artifact bytes are synthetic.
        plan, _ = d.policy()
        profile = d.selected_profile(plan)
        lock, _, _, _ = d.m.verify(profile)
        identity = {"profile": str(profile.relative_to(d.ROOT)), "manifest_sha256": d.sha(profile / "Patches/manifest.sha256"),
                    "upstream_commit": lock["upstream"]["commit"], "source_tree": lock["reproduction"]["expected_tree"]}
        version = f"smart-u{identity['upstream_commit'][:12]}-p{identity['manifest_sha256'][:12]}"
        common = {"schema_version": 1, "identity": identity, "recipe": d.recipe(), "build_source_tree": "a" * 40}
        target = d.target_row(plan, "linux-amd64-compatible")
        core = self.path / "core"
        core.mkdir()
        binary = core / "mihomo"
        binary.write_bytes(b"synthetic executable")
        archive = d.compressed_core(binary, target, version, 1700000000, core)
        report = common | {"status": "packaged", "target": target, "version": version,
                           "package_version": "0.0.0-test", "binary": {"sha256": d.sha(binary)}, "assets": [self.asset(archive)]}
        path = core / "report.json"
        d.m.write_json(path, report)
        source = self.path / "source"
        source.mkdir()
        assets = []
        for name in ("source.tar.gz", "vendor.tar.gz", "toolchain.tar.gz"):
            p = source / name
            p.write_bytes(b"source fixture: " + name.encode())
            assets.append(self.asset(p))
        source_report = common | {"status": "bundled", "assets": assets}
        source_path = source / "report.json"
        d.m.write_json(source_path, source_report)
        return path, source_path

    @staticmethod
    def asset(path):
        return {"file": path.name, "sha256": d.sha(path), "bytes": path.stat().st_size}

    def test_partial_artifacts_cannot_claim_complete_distribution(self):
        reports = self.reports()
        output = self.path / "complete"
        with self.assertRaisesRegex(d.Error, "missing targets"):
            d.assemble(reports, output, complete=True)
        self.assertFalse(output.exists())
        result = d.assemble(reports, self.path / "selected")
        self.assertEqual(result["status"], "selected-artifacts")

    def test_tampered_asset_rejected_before_assembly(self):
        reports = self.reports()
        p = next(reports[0].parent.glob("*.gz"))
        p.write_bytes(p.read_bytes() + b"tampering")
        with self.assertRaisesRegex(d.Error, "checksum/size mismatch"):
            d.assemble(reports, self.path / "must-not-exist")
        self.assertFalse((self.path / "must-not-exist").exists())

    def test_mixed_recipe_and_source_reports_are_rejected(self):
        reports = self.reports()
        row = d.m.read_json(reports[1])
        row["identity"]["upstream_commit"] = "b" * 40
        d.m.write_json(reports[1], row)
        with self.assertRaisesRegex(d.Error, "mixed source/recipe identities"):
            d.assemble(reports, self.path / "mixed")

    def test_archive_payload_cannot_disagree_with_reported_core(self):
        reports = self.reports()
        row = d.m.read_json(reports[0])
        row["binary"]["sha256"] = "c" * 64
        d.m.write_json(reports[0], row)
        with self.assertRaisesRegex(d.Error, "reported executable"):
            d.assemble(reports, self.path / "wrong-core")

    def test_reused_output_is_never_overwritten(self):
        reports = self.reports()
        output = self.path / "existing"
        output.mkdir()
        (output / "failure.log").write_text("first failure")
        with self.assertRaisesRegex(d.Error, "output already exists"):
            d.assemble(reports, output)
        self.assertEqual((output / "failure.log").read_text(), "first failure")


if __name__ == "__main__":
    unittest.main()
