"""Exercise the maintenance interface using branchless, offline Git fixtures."""

import importlib.util
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch


spec = importlib.util.spec_from_file_location("maintain", Path(__file__).parents[1] / "Scripts/maintain.py")
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)


class MaintenanceTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name) / "maintenance"
        self.root.mkdir()
        m.ensure_store(self.root)
        self.base = self.commit({"main.go": "package main\n// old\n"})
        self.middle = self.commit({"main.go": "package main\n// middle\n"}, self.base)
        self.final = self.commit({"main.go": "package main\n// final\n"}, self.middle)
        self.test_data = "package main\n// root owned contract\n"
        self.expected = self.commit({"main.go": "package main\n// final\n", "contract_test.go": self.test_data}, self.final)
        self.candidate = self.commit({"main.go": "package main\n// incompatible upstream\n"}, self.base)
        for directory in ("Patches/Mihomo", "Contracts", "Tests/Contracts", "Distribution"):
            (self.root / directory).mkdir(parents=True)
        self.names = ["0001-first.patch", "0002-dependent.patch"]
        for name, before, after in zip(self.names, (self.base, self.middle), (self.middle, self.final)):
            text = m.git(self.root, "diff", "--binary", "--full-index", before, after) + "\n"
            (self.root / "Patches/Mihomo" / name).write_text(text)
        (self.root / "Patches/Mihomo/series").write_text("\n".join(self.names) + "\n")
        self.save("Patches/registry.json", {name: {
            "origin_commit": self.final, "contracts": ["SC-01"],
            "retire_when": "equivalent behavior verified", "watch_paths": ["main.go"],
        } for name in self.names})
        self.save("Contracts/contracts.json", {"SC-01": {"watch_paths": ["relay.go"]}})
        (self.root / "Tests/Contracts/contract_test.go").write_text(self.test_data)
        self.save("Tests/overlays.json", [{"source": "Tests/Contracts/contract_test.go", "destination": "contract_test.go"}])
        self.save("Tests/commands.json", {})
        (self.root / "Distribution/legacy-build.yml").write_text("name: fixture\n")
        self.lock = {
            "schema_version": 1,
            "upstream": {"remote": m.REMOTE, "branch": m.BRANCH, "commit": self.base, "tree": self.tree(self.base)},
            "reproduction": {"reference_commit": self.expected, "expected_tree": self.tree(self.expected)},
            "migration_candidate": {"commit": self.candidate},
        }
        self.save("Upstream.lock.json", self.lock)
        self.rehash()

    def save(self, name, value):
        m.write_json(self.root / name, value)

    def rehash(self):
        _, series, _, overlays = m.inputs(self.root)
        (self.root / "Patches/manifest.sha256").write_text(m.manifest_text(self.root, series, overlays))

    def commit(self, files, parent=None):
        entries = []
        for name, data in files.items():
            mode = "100644"
            if isinstance(data, tuple):
                mode, data = data
            oid = m.git(self.root, "hash-object", "-w", "--stdin", data=data.encode())
            entries.append(f"{mode} blob {oid}\t{name}\n")
        tree = m.git(self.root, "mktree", data="".join(entries).encode())
        env = os.environ | {
            "GIT_AUTHOR_NAME": "Fixture", "GIT_AUTHOR_EMAIL": "fixture@example.test",
            "GIT_COMMITTER_NAME": "Fixture", "GIT_COMMITTER_EMAIL": "fixture@example.test",
        }
        args = ["commit-tree", tree]
        if parent:
            args += ["-p", parent]
        return m.git(self.root, *args, env=env, data=b"fixture\n")

    def tree(self, commit):
        return m.git(self.root, "rev-parse", commit + "^{tree}")

    def test_two_fresh_replays_match_reference_and_do_not_create_branches(self):
        output = self.root / ".runtime/replayed"
        result = m.replay(self.root, output)
        report = m.read_json(output / "report.json")
        self.assertEqual(result["tree"], self.tree(self.expected))
        self.assertEqual([r["status"] for r in report["runs"]], ["replayed", "replayed"])
        self.assertEqual((output / "run-1/source/main.go").read_text(), "package main\n// final\n")
        self.assertEqual(report["semantic_acceptance"], "not_run")
        self.assertEqual(m.git(self.root, "for-each-ref", "--format=%(refname)", "refs/heads"), "")

    def test_conflict_preserves_pin_and_original_failure(self):
        before = (self.root / "Upstream.lock.json").read_bytes()
        output = self.root / ".runtime/failed"
        with self.assertRaises(m.MaintenanceError):
            m.replay(self.root, output, self.candidate)
        report = m.read_json(output / "report.json")
        self.assertEqual(report["status"], "failed")
        self.assertEqual(report["runs"][0]["patches"][0]["status"], "failed")
        self.assertIn("patch does not apply", report["error"])
        self.assertEqual(before, (self.root / "Upstream.lock.json").read_bytes())
        self.assertFalse((output / "run-2").exists())

    def test_cache_gc_preserves_pins_and_replayed_tree_without_creating_branches(self):
        source = Path(self.temporary.name) / "source.git"
        m.run(["git", "init", "--bare", "--quiet", str(source)])
        m.run(["git", "--git-dir", str(source), "fetch", "--quiet", "--no-tags", "--no-write-fetch-head", str(m.store_path(self.root)), self.base, self.candidate])
        imported = m.fetch(self.root, source)
        self.assertEqual(imported["provenance"], "explicit-local-object-import")
        output = self.root / "gc-survivor"
        result = m.replay(self.root, output)
        m.git(self.root, "gc", "--prune=now")
        m.git(self.root, "cat-file", "-e", self.base)
        m.git(self.root, "cat-file", "-e", result["tree"])
        self.assertEqual(m.git(self.root, "for-each-ref", "--format=%(refname)", "refs/heads"), "")

    def test_patch_tampering_is_rejected_before_writing_output(self):
        path = self.root / "Patches/Mihomo" / self.names[0]
        path.write_text(path.read_text() + "tampered\n")
        output = self.root / "must-not-exist"
        with self.assertRaisesRegex(m.MaintenanceError, "manifest mismatch"):
            m.replay(self.root, output)
        self.assertFalse(output.exists())

    def test_reordered_dependent_patches_fail_even_with_updated_manifest(self):
        (self.root / "Patches/Mihomo/series").write_text("\n".join(reversed(self.names)) + "\n")
        self.rehash()
        with self.assertRaises(m.MaintenanceError):
            m.replay(self.root, self.root / "reordered")

    def test_test_overlay_survives_retirement_of_all_patches(self):
        for name in self.names:
            (self.root / "Patches/Mihomo" / name).unlink()
        (self.root / "Patches/Mihomo/series").write_text("")
        self.save("Patches/registry.json", {})
        reference = self.commit({"main.go": "package main\n// old\n", "contract_test.go": self.test_data})
        self.lock["reproduction"]["expected_tree"] = self.tree(reference)
        self.save("Upstream.lock.json", self.lock)
        self.rehash()
        output = self.root / "retired"
        m.replay(self.root, output)
        self.assertEqual((output / "run-1/source/contract_test.go").read_text(), self.test_data)

    def test_existing_output_is_not_overwritten(self):
        output = self.root / "existing"
        output.mkdir()
        (output / "my-work").write_text("keep")
        with self.assertRaisesRegex(m.MaintenanceError, "already exists"):
            m.replay(self.root, output)
        self.assertEqual((output / "my-work").read_text(), "keep")

    def test_overlay_cannot_replace_different_upstream_test(self):
        candidate = self.commit({"main.go": "package main\n// old\n", "contract_test.go": "package main\n// upstream test\n"}, self.base)
        output = self.root / "collision"
        with self.assertRaisesRegex(m.MaintenanceError, "collides with upstream"):
            m.replay(self.root, output, candidate)
        self.assertEqual(m.read_json(output / "report.json")["status"], "failed")

    def test_upstream_symlink_cannot_redirect_a_test_overlay_outside_snapshot(self):
        outside = self.root / "user-work"
        outside.write_text("keep")
        candidate = self.commit({"main.go": "package main\n// old\n", "contract_test.go": ("120000", str(outside))}, self.base)
        with self.assertRaisesRegex(m.MaintenanceError, "escapes the source snapshot"):
            m.replay(self.root, self.root / "symlink-collision", candidate)
        self.assertEqual(outside.read_text(), "keep")

    def test_unregistered_contract_test_is_not_silently_omitted(self):
        (self.root / "Tests/Contracts/forgotten_test.go").write_text("package main\n")
        with self.assertRaisesRegex(m.MaintenanceError, "every root-owned contract test"):
            m.inputs(self.root)

    def test_wrong_expected_tree_is_not_reported_as_reproducible(self):
        self.lock["reproduction"]["expected_tree"] = self.tree(self.base)
        self.save("Upstream.lock.json", self.lock)
        self.rehash()
        output = self.root / "wrong-tree"
        with self.assertRaisesRegex(m.MaintenanceError, "differs from the captured reference"):
            m.replay(self.root, output)
        self.assertEqual(m.read_json(output / "report.json")["status"], "failed")

    def test_wrong_direct_upstream_and_short_sha_are_rejected(self):
        self.lock["upstream"]["remote"] = "https://github.com/MetaCubeX/mihomo.git"
        self.save("Upstream.lock.json", self.lock)
        with self.assertRaisesRegex(m.MaintenanceError, "direct upstream"):
            m.inputs(self.root)
        self.lock["upstream"]["remote"] = m.REMOTE
        self.lock["upstream"]["commit"] = self.base[:8]
        self.save("Upstream.lock.json", self.lock)
        with self.assertRaisesRegex(m.MaintenanceError, "full lowercase"):
            m.inputs(self.root)

    def test_partial_candidate_scope_is_recorded_in_replay(self):
        contracts = m.read_json(self.root / "Contracts/contracts.json")
        contracts["SC-07"] = {"watch_paths": ["model.go"]}
        self.save("Contracts/contracts.json", contracts)
        self.lock["scope"] = {"stage": 1, "included_contracts": ["SC-01"], "pending_contracts": ["SC-07"]}
        self.save("Upstream.lock.json", self.lock)
        self.rehash()
        output = self.root / "partial"
        m.replay(self.root, output)
        self.assertEqual(m.read_json(output / "report.json")["contract_scope"], self.lock["scope"])

    def test_new_patch_can_record_user_task_without_fabricating_origin_commit(self):
        registry = m.read_json(self.root / "Patches/registry.json")
        info = registry[self.names[0]]
        del info["origin_commit"]
        info["origin_task"] = "01a23401-159c-7c50-a767-3975e2ec1815"
        info["source_tasks"] = ["Docs/PATCH_INTENT_SOURCES.md#t13"]
        self.save("Patches/registry.json", registry)
        self.rehash()
        m.verify(self.root)

    def test_new_patch_requires_traceable_task_provenance(self):
        registry = m.read_json(self.root / "Patches/registry.json")
        info = registry[self.names[0]]
        del info["origin_commit"]
        self.save("Patches/registry.json", registry)
        with self.assertRaisesRegex(m.MaintenanceError, "origin commit or task provenance"):
            m.inputs(self.root)
        info["origin_task"] = "01a23401-159c-7c50-a767-3975e2ec1815"
        self.save("Patches/registry.json", registry)
        with self.assertRaisesRegex(m.MaintenanceError, "task source references"):
            m.inputs(self.root)

    def test_partial_candidate_cannot_omit_or_overlap_contracts(self):
        for included, pending in (([], ["SC-01"]), (["SC-01"], ["SC-01"]), (["unknown"], []), (["SC-01", "SC-01"], [])):
            with self.subTest(included=included, pending=pending):
                self.lock["scope"] = {"included_contracts": included, "pending_contracts": pending}
                self.save("Upstream.lock.json", self.lock)
                with self.assertRaisesRegex(m.MaintenanceError, "classify every contract"):
                    m.inputs(self.root)

    def test_patch_outside_candidate_scope_is_rejected(self):
        contracts = m.read_json(self.root / "Contracts/contracts.json")
        contracts["SC-07"] = {"watch_paths": ["model.go"]}
        self.save("Contracts/contracts.json", contracts)
        self.lock["scope"] = {"included_contracts": ["SC-07"], "pending_contracts": ["SC-01"]}
        self.save("Upstream.lock.json", self.lock)
        with self.assertRaisesRegex(m.MaintenanceError, "outside the candidate scope"):
            m.inputs(self.root)

    def test_distribution_is_excluded_only_when_explicitly_declared(self):
        (self.root / "Distribution/legacy-build.yml").unlink()
        with self.assertRaisesRegex(m.MaintenanceError, "missing or unsafe"):
            self.rehash()
        self.lock["distribution_reference"] = None
        self.save("Upstream.lock.json", self.lock)
        self.rehash()
        m.verify(self.root)

    def test_unlisted_patch_and_registry_drift_are_rejected(self):
        extra = self.root / "Patches/Mihomo/extra.patch"
        extra.write_text("unknown")
        with self.assertRaisesRegex(m.MaintenanceError, "enumerate every patch"):
            m.inputs(self.root)
        extra.unlink()
        self.save("Patches/registry.json", {})
        with self.assertRaisesRegex(m.MaintenanceError, "registry and series disagree"):
            m.inputs(self.root)

    def test_declared_fixture_is_replayed_and_tampering_is_rejected(self):
        fixture = self.root / "Tests/Contracts/testdata/runner.py"
        fixture.parent.mkdir()
        fixture.write_text("print('consumer')\n")
        overlays = m.read_json(self.root / "Tests/overlays.json")
        overlays.append({"source": "Tests/Contracts/testdata/runner.py",
                         "destination": "testdata/runner.py", "kind": "fixture"})
        self.save("Tests/overlays.json", overlays)
        progress = {"patches": []}
        tree = m.apply_once(self.root, self.base, self.root / "fixture-tree",
                            self.names, overlays, progress)
        self.lock["reproduction"]["expected_tree"] = tree
        self.save("Upstream.lock.json", self.lock)
        self.rehash()
        result = m.replay(self.root, self.root / "fixture-replay")
        self.assertEqual(result["tree"], tree)
        self.assertEqual((self.root / "fixture-replay/run-1/source/testdata/runner.py").read_bytes(), fixture.read_bytes())
        fixture.write_text("changed consumer\n")
        with self.assertRaisesRegex(m.MaintenanceError, "manifest mismatch"):
            m.verify(self.root)

    def test_fixture_cannot_be_used_to_overlay_production_paths(self):
        fixture = self.root / "Tests/Contracts/testdata/runner.py"
        fixture.parent.mkdir()
        fixture.write_text("fixture\n")
        original = m.read_json(self.root / "Tests/overlays.json")
        for destination, kind in [("main.go", "fixture"), ("runner.py", "test"),
                                  ("../testdata/runner.py", "fixture"),
                                  ("testdata/runner.py", "unknown")]:
            with self.subTest(destination=destination, kind=kind):
                self.save("Tests/overlays.json", original + [{
                    "source": "Tests/Contracts/testdata/runner.py",
                    "destination": destination, "kind": kind}])
                with self.assertRaisesRegex(m.MaintenanceError, "unsafe test destination"):
                    m.inputs(self.root)

    def test_unlisted_fixture_is_rejected(self):
        fixture = self.root / "Tests/Contracts/testdata/runner.py"
        fixture.parent.mkdir()
        fixture.write_text("fixture\n")
        with self.assertRaisesRegex(m.MaintenanceError, "enumerate every root-owned"):
            m.inputs(self.root)

    def test_escaping_test_overlay_and_symlink_patch_are_rejected(self):
        self.save("Tests/overlays.json", [{"source": "Tests/Contracts/contract_test.go", "destination": "../outside_test.go"}])
        with self.assertRaisesRegex(m.MaintenanceError, "unsafe test destination"):
            m.inputs(self.root)
        self.save("Tests/overlays.json", [])
        path = self.root / "Patches/Mihomo" / self.names[0]
        path.unlink()
        outside = self.root / "outside.patch"
        outside.write_text("untrusted")
        path.symlink_to(outside)
        with self.assertRaisesRegex(m.MaintenanceError, "missing or unsafe"):
            m.inputs(self.root)

    def test_compare_includes_shared_dependencies_but_never_accepts_candidate(self):
        candidate = self.commit({"main.go": "package main\n// old\n", "relay.go": "package main\n"}, self.base)
        output = self.root / "review"
        before = (self.root / "Upstream.lock.json").read_bytes()
        m.compare(self.root, output, candidate)
        report = m.read_json(output / "report.json")
        self.assertEqual(report["disposition"], "not-accepted")
        self.assertEqual(report["patch_reviews"][0]["related_changes"], ["relay.go"])
        self.assertEqual(before, (self.root / "Upstream.lock.json").read_bytes())

    def test_failed_validation_command_retains_its_log_and_does_not_mark_router_passed(self):
        self.save("Tests/commands.json", {"failure": [{"argv": [sys.executable, "-c", "print('original failure'); raise SystemExit(7)"], "env": {}}]})
        self.rehash()
        output = self.root / "test-run"
        m.replay(self.root, output)
        original_run = m.run
        def with_fixture_toolchain(argv, **kwargs):
            return "fixture toolchain" if argv == ["go", "version"] else original_run(argv, **kwargs)
        with patch.object(m, "run", side_effect=with_fixture_toolchain):
            with self.assertRaises(m.MaintenanceError):
                m.test_workspace(self.root, output, "failure")
        report = m.read_json(output / "tests-failure/report.json")
        self.assertEqual(report["status"], "failed")
        self.assertEqual(report["commands"][0]["returncode"], 7)
        self.assertEqual(report["router_acceptance"], "not_run")
        self.assertIn("original failure", (output / "tests-failure/1.log").read_text())

    def test_tests_refuse_a_changed_source_snapshot(self):
        self.save("Tests/commands.json", {"focused": []})
        self.rehash()
        output = self.root / "edited-source"
        m.replay(self.root, output)
        (output / "run-1/source/main.go").write_text("unrecorded user edit\n")
        with self.assertRaises(m.MaintenanceError):
            m.test_workspace(self.root, output, "focused")
        self.assertFalse((output / "tests-focused").exists())

    def test_tests_refuse_inputs_changed_after_replay(self):
        output = self.root / "stale-inputs"
        m.replay(self.root, output)
        self.save("Tests/commands.json", {"focused": []})
        self.rehash()
        with self.assertRaisesRegex(m.MaintenanceError, "inputs changed after replay"):
            m.test_workspace(self.root, output, "focused")


if __name__ == "__main__":
    unittest.main()
