#!/usr/bin/env python3
"""Build pinned Smart artifacts; never publish, install, or change an upstream pin."""

from __future__ import annotations

import argparse
from datetime import datetime, timezone
import gzip
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import platform
import re
import shutil
import stat
import subprocess
import sys
import tarfile
import urllib.request
import zipfile

import maintain as m


ROOT = Path(__file__).resolve().parents[1]
Error = m.MaintenanceError


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def host():
    arch = {"aarch64": "arm64", "x86_64": "amd64"}.get(platform.machine(), platform.machine())
    return f"{platform.system().lower()}-{arch}"


def policy():
    plan = m.read_json(ROOT / "Distribution/plan.json")
    tools = m.read_json(ROOT / "Distribution/tools.lock.json")
    if sha(ROOT / "Distribution/legacy-build.yml") != plan["legacy_policy_sha256"]:
        raise Error("historical distribution policy changed")
    ids = [row["id"] for row in plan["targets"]]
    if len(ids) != len(set(ids)):
        raise Error("duplicate distribution target")
    if plan["ca_policy"] != "pinned-mozilla-bundle" or sha(ROOT / plan["ca_bundle"]["path"]) != plan["ca_bundle"]["sha256"]:
        raise Error("CA build input does not match the distribution plan")
    return plan, tools


def recipe():
    names = ["Distribution/plan.json", "Distribution/tools.lock.json",
             "Distribution/legacy-build.yml", "Scripts/distribute.py", "Scripts/maintain.py",
             "Distribution/ca/cacert.pem", "Distribution/ca/source.json",
             "Distribution/container.lock.json", "Distribution/Dockerfile",
             "Scripts/containers.py", "Scripts/release.py",
             ".github/workflows/distribution.yml", ".github/workflows/verify.yml",
             ".github/workflows/upstream-check.yml"]
    files = {name: sha(ROOT / name) for name in names}
    return {"files": files, "sha256": hashlib.sha256(json.dumps(files, sort_keys=True).encode()).hexdigest()}


def selected_profile(plan, profile=None):
    path = (ROOT / (profile or plan["source_profile"])).resolve()
    if not path.is_relative_to(ROOT):
        raise Error("source profile must belong to this maintenance repository")
    m.verify(path)
    return path


def target_row(plan, target):
    if target == "host":
        target = "linux-amd64-compatible" if host() == "linux-amd64" else host()
    rows = [r for r in plan["targets"] if r["id"] == target]
    if len(rows) != 1:
        raise Error(f"unknown target {target}; use the matrix command")
    return rows[0]


def download(tool, cache):
    """Only archive bytes are cached. Every use verifies them and extracts afresh."""
    cache.mkdir(parents=True, exist_ok=True)
    archive = cache / tool["sha256"]
    if not archive.exists():
        # Preserve a partial download on failure. It is never a usable cache hit.
        partial = cache / (tool["sha256"] + ".partial-" + str(os.getpid()))
        with urllib.request.urlopen(tool["url"]) as response, partial.open("xb") as stream:
            shutil.copyfileobj(response, stream)
        if sha(partial) != tool["sha256"]:
            raise Error(f"tool archive checksum mismatch: {partial}")
        partial.rename(archive)
    if not archive.is_file() or sha(archive) != tool["sha256"]:
        raise Error(f"cached tool archive checksum mismatch: {archive}")
    return archive


def extract(archive, destination):
    destination.mkdir(parents=True)
    if zipfile.is_zipfile(archive):
        with zipfile.ZipFile(archive) as zf:
            for entry in zf.infolist():
                name = PurePosixPath(entry.filename)
                if name.is_absolute() or ".." in name.parts:
                    raise Error(f"unsafe archive path: {name}")
                path = destination / name
                if not path.resolve().is_relative_to(destination.resolve()):
                    raise Error(f"archive path escapes extraction: {name}")
                mode = entry.external_attr >> 16
                if entry.is_dir():
                    path.mkdir(parents=True, exist_ok=True)
                    continue
                path.parent.mkdir(parents=True, exist_ok=True)
                if stat.S_ISLNK(mode):
                    link = zf.read(entry).decode()
                    if not (path.parent / link).resolve().is_relative_to(destination.resolve()):
                        raise Error(f"unsafe archive symlink: {name}")
                    path.symlink_to(link)
                else:
                    with zf.open(entry) as src, path.open("xb") as dst:
                        shutil.copyfileobj(src, dst)
                    path.chmod(stat.S_IMODE(mode) or 0o644)
    else:
        with tarfile.open(archive) as tf:
            tf.extractall(destination, filter="data")


def tool_install(kind, key, output, cache, tools):
    try:
        tool = tools[kind][key]
    except KeyError as error:
        raise Error(f"no pinned {kind} tool for {key}") from error
    archive = download(tool, cache)
    directory = output / (kind + "-" + key)
    extract(archive, directory)
    executable = directory / tool["executable"]
    if not executable.is_file():
        raise Error(f"missing executable in tool archive: {executable}")
    info = tool | {"kind": kind, "key": key, "archive": str(archive),
                   "executable_path": str(executable), "executable_sha256": sha(executable)}
    m.write_json(directory / "tool.json", info)
    return executable, info


def workspace_input(profile, workspace):
    lock, _, _, _ = m.verify(profile)
    report = m.read_json(workspace / "report.json")
    manifest = sha(profile / "Patches/manifest.sha256")
    if report["status"] != "reproducible" or report["commit"] != lock["upstream"]["commit"]:
        raise Error("build requires a successful replay of the selected pin")
    if manifest != report["manifest_sha256"]:
        raise Error("source inputs changed after replay")
    rows = report["runs"]
    expected = lock["reproduction"]["expected_tree"]
    if len(rows) != 2 or any(r["status"] != "replayed" or r["tree"] != expected for r in rows):
        raise Error("build requires both fresh replays to match the locked tree")
    if rows[0]["production_tree"] != rows[1]["production_tree"]:
        raise Error("production trees disagree")
    for row in rows:
        env = os.environ | {"GIT_INDEX_FILE": str(workspace / row["directory"] / "index"),
                            "GIT_WORK_TREE": str(workspace / row["directory"] / "source")}
        m.git(profile, "diff-files", "--quiet", env=env)
        if m.git(profile, "write-tree", env=env) != expected:
            raise Error("replay index changed")
    epoch = int(m.git(profile, "show", "-s", "--format=%ct", report["commit"]))
    return {"upstream_commit": report["commit"], "upstream_tree": lock["upstream"]["tree"],
            "source_tree": expected, "production_tree": rows[0]["production_tree"],
            "manifest_sha256": manifest, "profile": str(profile.relative_to(ROOT)),
            "contract_scope": lock.get("scope"), "source_date_epoch": epoch}


def source_copy(profile, identity, output):
    # Build an archive of the verified tree, not untracked files beside a replay.
    archive = output / "tree.tar"
    with archive.open("wb") as stream, (output / "archive.log").open("wb") as errors:
        completed = subprocess.run(["git", "--git-dir", str(m.store_path(profile)), "archive", identity["source_tree"]],
                                   stdout=stream, stderr=errors)
    if completed.returncode:
        raise Error(f"source archive failed ({completed.returncode}); see {output / 'archive.log'}")
    source = output / "source"
    extract(archive, source)
    ca = policy()[0]["ca_bundle"]
    data = (ROOT / ca["path"]).read_bytes()
    (source / ca["destination"]).write_bytes(data)
    env = os.environ | {"GIT_INDEX_FILE": str(output / "build.index"), "GIT_WORK_TREE": str(source)}
    m.git(profile, "read-tree", identity["source_tree"], env=env)
    oid = m.git(profile, "hash-object", "-w", "--stdin", data=data)
    m.git(profile, "update-index", "--cacheinfo", f"100644,{oid},{ca['destination']}", env=env)
    m.git(profile, "update-index", "--refresh", env=env)
    m.git(profile, "diff-files", "--quiet", env=env)
    build_tree = m.git(profile, "write-tree", env=env)
    m.git(profile, "update-ref", "refs/maintenance/build-trees/" + build_tree, build_tree)
    return source, build_tree


def go_environment(go, row, epoch):
    env = os.environ.copy()
    # Ambient Go settings must not change the selected architecture or recipe.
    for key in ("GOOS", "GOARCH", "GOARM", "GOARM64", "GOAMD64", "GO386", "GOMIPS",
                "GOMIPS64", "GOPPC64", "GORISCV64", "GOEXPERIMENT", "GOFLAGS", "GOROOT", "CC", "CXX"):
        env.pop(key, None)
    # Resolve the cache location before disabling other per-user Go settings.
    env.update(GOWORK="off", GOTOOLCHAIN="local")
    if not env.get("GOCACHE"):
        env["GOCACHE"] = m.run([str(go), "env", "GOCACHE"], cwd=ROOT, env=env)
    env.update(GOENV="off", CGO_ENABLED="0",
               GOOS=row["goos"], GOARCH=row["goarch"], SOURCE_DATE_EPOCH=str(epoch),
               SKIP_CONCURRENT_TEST="0", SKIP_INTEROP_TEST="0")
    for key in ("go386", "goamd64", "goarm", "gomips"):
        if key in row:
            env[key.upper()] = row[key]
    return env


def invoke(argv, output, report, *, cwd, env, raw=False):
    log = output / f"command-{len(report['commands']) + 1}.log"
    item = {"argv": [str(a) for a in argv], "log": log.name, "started_at": m.now()}
    report["commands"].append(item)
    with log.open("wb") as stream:
        completed = subprocess.run(item["argv"], cwd=cwd, env=env,
                                   stdout=subprocess.PIPE if raw else stream,
                                   stderr=stream if raw else subprocess.STDOUT)
    item.update(returncode=completed.returncode, finished_at=m.now())
    if raw:
        item.update(stdout_sha256=hashlib.sha256(completed.stdout).hexdigest(), stdout_bytes=len(completed.stdout))
    if completed.returncode:
        if raw:
            failed = output / (log.stem + ".failed-stdout.bin")
            failed.write_bytes(completed.stdout)
            item["failed_stdout"] = failed.name
        raise Error(f"command failed ({completed.returncode}); see {log}")
    return completed.stdout if raw else log.read_text(errors="replace").strip()


def executable_runner(row):
    if row["goos"] == platform.system().lower() and row["goarch"] == host().split("-")[1]:
        return []
    if row["goos"] != "linux" or not host().startswith("linux-"):
        return None
    qemu = {"arm64": "qemu-aarch64", "amd64": "qemu-x86_64", "386": "qemu-i386"}.get(row["goarch"])
    if qemu and shutil.which(qemu):
        return [shutil.which(qemu)]
    return None


def execute_gate(binary, runner, version, output, report, source, env, phase):
    text = invoke(runner + [binary, "-v"], output, report, cwd=source, env=env)
    if version not in text or "with_gvisor" not in text:
        raise Error(f"executable identity/tag mismatch: {text}")
    config = output / "smart-config.yaml"
    if not config.exists():
        config.write_text("mode: rule\nlog-level: silent\nproxy-groups:\n"
                          "  - name: SmartBuildCheck\n    type: smart\n    proxies: [DIRECT]\n"
                          "    uselightgbm: false\nrules: ['MATCH,SmartBuildCheck']\n")
    invoke(runner + [binary, "-d", output / ("config-test-" + phase), "-f", config, "-t"],
           output, report, cwd=source, env=env)
    return text


def compressed_core(binary, row, version, epoch, output):
    stem = f"mihomo-{row['goos']}-{row['output']}"
    if row["goos"] == "windows":
        path = output / (stem + "-" + version + ".zip")
        zi = zipfile.ZipInfo(stem + ".exe", datetime.fromtimestamp(max(epoch, 315532800), timezone.utc).timetuple()[:6])
        zi.external_attr = 0o100755 << 16
        zi.compress_type = zipfile.ZIP_DEFLATED
        with zipfile.ZipFile(path, "x") as zf:
            zf.writestr(zi, binary.read_bytes())
        with zipfile.ZipFile(path) as zf:
            payload = zf.read(zi.filename)
    else:
        path = output / (stem + "-" + version + ".gz")
        with path.open("xb") as raw, gzip.GzipFile(fileobj=raw, mode="wb", filename="", mtime=epoch) as gz:
            with binary.open("rb") as stream:
                shutil.copyfileobj(stream, gz)
        with gzip.open(path) as gz:
            payload = gz.read()
    if hashlib.sha256(payload).hexdigest() != sha(binary):
        raise Error("packaged executable differs from the verified executable")
    return path


def native_packages(binary, source, row, version, package_version, epoch, output, report, env, tools, cache):
    formats = [(k, v) for k, v in policy()[0]["package_formats"].items() if row.get(k)]
    if not formats:
        return []
    nfpm, info = tool_install("nfpm", host(), output / "tools", cache, tools)
    report["tools"].append(info)
    content = [
        {"src": str(binary), "dst": "/usr/bin/mihomo", "file_info": {"mode": 0o755}},
        {"src": str(source / ".github/release/config.yaml"), "dst": "/etc/mihomo/config.yaml", "type": "config|noreplace"},
        {"src": str(source / ".github/release/mihomo.service"), "dst": "/usr/lib/systemd/system/mihomo.service"},
        {"src": str(source / ".github/release/mihomo@.service"), "dst": "/usr/lib/systemd/system/mihomo@.service"},
        {"src": str(source / "LICENSE"), "dst": "/usr/share/licenses/mihomo/LICENSE"},
    ]
    result = []
    for key, packager in formats:
        config = {"name": "mihomo", "arch": row["goarch"], "platform": "linux", "version": package_version,
                  "release": "1", "section": "net", "maintainer": "qoli <none@example.com>",
                  "description": "The universal proxy platform with Smart patches.",
                  "homepage": "https://github.com/qoli/mihomo-smart-maintenance", "license": "GPL-3.0-or-later",
                  "mtime": datetime.fromtimestamp(epoch, timezone.utc).isoformat(), "contents": content,
                  packager: {"arch": row[key]}}
        config_path = output / (packager + ".json")  # JSON is valid YAML.
        m.write_json(config_path, config)
        extension = "pkg.tar.zst" if key == "pacman" else packager
        path = output / f"mihomo-{row['goos']}-{row['output']}-{version}.{extension}"
        invoke([nfpm, "package", "--config", config_path, "--packager", packager, "--target", path],
               output, report, cwd=source, env=env)
        result.append(path)
    report["package_checks"] = inspect_packages(result, binary, source, output, report, env)
    return result


def inspect_packages(paths, binary, source, output, report, env):
    archive_tool = shutil.which("bsdtar")
    if archive_tool is None and host().startswith("darwin-"):
        archive_tool = "/usr/bin/tar"
    if archive_tool is None:
        raise Error("native package verification requires bsdtar (libarchive-tools)")
    expected = {"usr/bin/mihomo": binary, "etc/mihomo/config.yaml": source / ".github/release/config.yaml",
                "usr/lib/systemd/system/mihomo.service": source / ".github/release/mihomo.service",
                "usr/lib/systemd/system/mihomo@.service": source / ".github/release/mihomo@.service",
                "usr/share/licenses/mihomo/LICENSE": source / "LICENSE"}
    checks = []
    for path in paths:
        archive = path
        if path.suffix == ".deb":
            names = invoke([archive_tool, "-tf", path], output, report, cwd=source, env=env).splitlines()
            data = [n for n in names if n.startswith("data.tar.")]
            if len(data) != 1:
                raise Error("DEB package has no unique data archive")
            payload = invoke([archive_tool, "-xOf", path, data[0]], output, report, cwd=source, env=env, raw=True)
            inspection = output / "inspection"
            inspection.mkdir(exist_ok=True)
            archive = inspection / (path.name + ".data.tar")
            archive.write_bytes(payload)
        names = invoke([archive_tool, "-tf", archive], output, report, cwd=source, env=env).splitlines()
        normalized = {n.removeprefix("./").removeprefix("/"): n for n in names}
        found = {}
        for name, file in expected.items():
            if name not in normalized:
                raise Error(f"package is missing {name}: {path}")
            payload = invoke([archive_tool, "-xOf", archive, normalized[name]], output, report,
                             cwd=source, env=env, raw=True)
            value = hashlib.sha256(payload).hexdigest()
            if value != sha(file):
                raise Error(f"package payload differs for {name}: {path}")
            found[name] = value
        checks.append({"file": path.name, "payloads": found})
    return checks


def checksums(output, paths):
    path = output / "checksums.txt"
    path.write_text("".join(f"{sha(p)}  {p.name}\n" for p in sorted(paths)))
    return path


def finish_build_report(output, report):
    """Discard only the Go SDK extracted for this run, keeping tool.json and the archive."""
    for tool in report["tools"]:
        if tool["kind"] != "go":
            continue
        sdk = output / "tools" / ("go-" + tool["key"]) / "go"
        try:
            if sdk.resolve() != output.resolve() / sdk.relative_to(output):
                raise Error(f"unexpected SDK path: {sdk}")
            shutil.rmtree(sdk)
            report["go_sdk_removed"] = True
        except (OSError, Error) as error:
            # Cleanup must not replace a failed command's original diagnostic.
            report["go_sdk_removed"] = False
            report["go_sdk_cleanup_error"] = str(error)
            print(f"warning: could not remove temporary Go SDK: {error}", file=sys.stderr)
    report["finished_at"] = m.now()
    m.write_json(output / "report.json", report)


def build(workspace, target, output, cache, profile=None, package_version=None):
    plan, tools = policy()
    profile = selected_profile(plan, profile)
    workspace = workspace.resolve()
    identity = workspace_input(profile, workspace)
    row = target_row(plan, target)
    runner = executable_runner(row)
    if row.get("upx") and (not host().startswith("linux-") or runner is None):
        raise Error("UPX targets require a Linux runner able to execute this target before and after compression")
    if row.get("ndk") and host() != plan["android_ndk"]["host"]:
        raise Error("Android NDK targets require the pinned Linux amd64 host")
    if row.get("test") and host() != row["goos"] + "-" + row["goarch"]:
        raise Error("this legacy test target requires native full-suite execution on its Linux host")
    version = f"smart-u{identity['upstream_commit'][:12]}-p{identity['manifest_sha256'][:12]}"
    epoch = identity["source_date_epoch"]
    package_version = package_version or f"0.0.0-alpha.{epoch}.u{identity['upstream_commit'][:12]}.p{identity['manifest_sha256'][:12]}"
    if not re.fullmatch(r"\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?", package_version):
        raise Error("package version must be explicit semver, without a v prefix")
    output = m.new_output(output)
    report = {"schema_version": 1, "status": "building", "identity": identity, "recipe": recipe(), "target": row,
              "version": version, "package_version": package_version, "started_at": m.now(), "commands": [],
              "tools": [], "execution_gate": "not_run", "product_acceptance": "not_run", "assets": [],
              "host": platform.platform(), "python_version": sys.version}
    try:
        source, report["build_source_tree"] = source_copy(profile, identity, output)
        family = "loongarch-abi1" if row.get("abi") == "1" else row.get("goversion", plan["default_go_family"])
        go, info = tool_install("go", family + "-" + host(), output / "tools", cache, tools)
        report["tools"].append(info)
        env = go_environment(go, row, epoch)
        report["go_cache"] = env["GOCACHE"]
        env["CGO_ENABLED"] = plan["cgo_enabled"]
        env["PATH"] = str(go.parent) + os.pathsep + env.get("PATH", "")
        if row.get("ndk"):
            clang, ndk_info = tool_install("ndk", host(), output / "tools", cache, tools)
            report["tools"].append(ndk_info)
            env.update(CGO_ENABLED="1", CC=str(clang.parent / (row["ndk"] + "-clang")))
        report["build_env"] = {k: env[k] for k in ("GOOS", "GOARCH", "GOENV", "GOWORK", "GOTOOLCHAIN", "CGO_ENABLED",
                              "GO386", "GOAMD64", "GOARM", "GOMIPS", "CC", "SOURCE_DATE_EPOCH",
                              "SKIP_CONCURRENT_TEST", "SKIP_INTEROP_TEST") if k in env}
        report["go_version"] = invoke([go, "version"], output, report, cwd=source, env=env)
        if row.get("test"):
            failures = []
            for tags in ([], ["-tags", "with_gvisor"]):
                try:
                    invoke([go, "test", "-json", "-mod=readonly", "-buildvcs=false", *tags, "./...", "-count=1"],
                           output, report, cwd=source, env=env)
                except Error as error:
                    failures.append(str(error))
            if failures:
                raise Error("full build-gate suites failed: " + "; ".join(failures))
            report["test_gate"] = "full-native-and-with-gvisor-no-skip-flags"
        else:
            report["test_gate"] = "not-selected-by-legacy-matrix"
        if runner:
            report["execution_runner"] = {"argv": runner, "sha256": sha(Path(runner[0])),
                                          "version": invoke(runner + ["--version"], output, report, cwd=source, env=env)}
        binary = output / ("mihomo.exe" if row["goos"] == "windows" else "mihomo")
        stamp = datetime.fromtimestamp(epoch, timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
        flags = ("-extldflags --static " if env["CGO_ENABLED"] == "0" else "") + (
            f"-X github.com/metacubex/mihomo/constant.Version={version} "
            f"-X github.com/metacubex/mihomo/constant.BuildTime={stamp}")
        if plan["strip"]:
            flags += " -w -s"
        if plan["clear_build_id"]:
            flags += " -buildid="
        invoke([go, "build", "-mod=readonly", "-buildvcs=false", "-tags", ",".join(plan["build_tags"]),
                *(["-trimpath"] if plan["trimpath"] else []), "-ldflags", flags, "-o", binary, "."], output, report, cwd=source, env=env)
        report["go_build_info"] = invoke([go, "version", "-m", binary], output, report, cwd=source, env=env)
        if runner is not None:
            report["version_output"] = execute_gate(binary, runner, version, output, report, source, env, "before")
            report["execution_gate"] = "version-and-isolated-smart-config-test"
        if row.get("upx"):
            report["uncompressed_sha256"] = sha(binary)
            upx, upx_info = tool_install("upx", host(), output / "tools", cache, tools)
            report["tools"].append(upx_info)
            invoke([upx, *plan["upx"]["arguments"], binary], output, report, cwd=source, env=env)
            invoke([upx, "--no-env", "-t", binary], output, report, cwd=source, env=env)
            after = execute_gate(binary, runner, version, output, report, source, env, "after")
            if after != report["version_output"]:
                raise Error("UPX changed the reported core identity")
            report["execution_gate"] = "upx-test-and-before-after-version-and-smart-config-test"
        source_unchanged(profile, source, output, report["build_source_tree"])
        paths = [compressed_core(binary, row, version, epoch, output)]
        paths += native_packages(binary, source, row, version, package_version, epoch, output, report, env, tools, cache)
        report["binary"] = {"file": binary.name, "sha256": sha(binary), "bytes": binary.stat().st_size}
        report["assets"] = [{"file": p.name, "sha256": sha(p), "bytes": p.stat().st_size} for p in paths]
        checksums(output, paths)
        inputs_unchanged(profile, identity, report["recipe"])
        report["status"] = "packaged"
    except (Error, OSError, ValueError, tarfile.TarError, zipfile.BadZipFile, subprocess.CalledProcessError) as error:
        report.update(status="failed", error=str(error))
        raise
    finally:
        finish_build_report(output, report)
    return {"report": str(output / "report.json"), "status": report["status"], "version": version}


def tar_gz(path, entries, epoch):
    """Stable tar headers, paths, modes, ordering and gzip header."""
    with path.open("xb") as raw, gzip.GzipFile(fileobj=raw, mode="wb", filename="", mtime=epoch) as gz:
        with tarfile.open(fileobj=gz, mode="w|", format=tarfile.PAX_FORMAT) as tf:
            for name, file in sorted(entries, key=lambda item: item[0]):
                info = tf.gettarinfo(str(file), arcname=name)
                info.uid = info.gid = 0
                info.uname = info.gname = ""
                info.mtime = epoch
                info.pax_headers = {}
                info.mode = 0o755 if file.is_dir() or file.stat().st_mode & 0o111 else 0o644
                if info.isfile():
                    with file.open("rb") as stream:
                        tf.addfile(info, stream)
                else:
                    tf.addfile(info)


def source_unchanged(profile, source, output, tree):
    env = os.environ | {"GIT_INDEX_FILE": str(output / "build.index"), "GIT_WORK_TREE": str(source)}
    m.git(profile, "diff-files", "--quiet", env=env)
    if m.git(profile, "write-tree", env=env) != tree:
        raise Error("build source index changed")


def inputs_unchanged(profile, identity, fingerprint):
    m.verify(profile)
    if (sha(profile / "Patches/manifest.sha256") != identity["manifest_sha256"]
            or recipe() != fingerprint):
        raise Error("maintenance inputs changed during artifact creation; retain this run and use a fresh output")


def source_bundle(workspace, output, cache, profile=None):
    plan, tools = policy()
    profile = selected_profile(plan, profile)
    identity = workspace_input(profile, workspace.resolve())
    output = m.new_output(output)
    report = {"schema_version": 1, "status": "building", "identity": identity, "recipe": recipe(),
              "commands": [], "tools": [], "assets": [], "started_at": m.now()}
    try:
        source, report["build_source_tree"] = source_copy(profile, identity, output)
        go, info = tool_install("go", plan["default_go_family"] + "-" + host(), output / "tools", cache, tools)
        report["tools"].append(info)
        env = go_environment(go, {"goos": "linux", "goarch": "amd64"}, identity["source_date_epoch"])
        report["go_cache"] = env["GOCACHE"]
        invoke([go, "mod", "vendor"], output, report, cwd=source, env=env)
        source_unchanged(profile, source, output, report["build_source_tree"])
        inputs = set(recipe()["files"])
        _, series, _, overlays = m.verify(profile)
        inputs.update(str((profile / name).relative_to(ROOT)) for name in m.manifest_files(profile, series, overlays))
        inputs.add(str((profile / "Patches/manifest.sha256").relative_to(ROOT)))
        inputs.update(("LICENSE", "Distribution/README.md"))
        report["maintenance_inputs"] = {}
        maintenance = output / "maintenance"
        for name in sorted(inputs):
            dst = maintenance / name
            dst.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(ROOT / name, dst)
            report["maintenance_inputs"][name] = sha(dst)
        for name, value in report["recipe"]["files"].items():
            if report["maintenance_inputs"][name] != value:
                raise Error("recipe changed while preparing corresponding source")
        (maintenance / "REBUILD.txt").write_text(
            "Corresponding source is under source/. vendor.tar.gz contains its locked module dependencies.\n"
            "The maintenance/ directory contains exact pin, patches, overlays, tools and build recipes.\n"
            "Use Python 3.12+, Git and the checksum-pinned Go SDK. See Distribution/README.md in the repository.\n"
            "No release, installed-core or router acceptance is implied by these source archives.\n")
        # Include the real corresponding source and the exact maintenance inputs.
        epoch = identity["source_date_epoch"]
        entries = [("source/" + str(p.relative_to(source)), p) for p in source.rglob("*")
                   if p.relative_to(source).parts[0] != "vendor"]
        entries += [("maintenance/" + str(p.relative_to(maintenance)), p) for p in maintenance.rglob("*")]
        source_asset = output / "source.tar.gz"
        tar_gz(source_asset, entries, epoch)
        vendor_asset = output / "vendor.tar.gz"
        tar_gz(vendor_asset, [(str(p.relative_to(source)), p) for p in (source / "vendor").rglob("*")], epoch)
        # Preserve the legacy SDK asset, including the toolchain's source and notices.
        sdk_archive = download(tools["go"][plan["default_go_family"] + "-linux-amd64"], cache)
        toolchain_asset = output / "toolchain.tar.gz"
        shutil.copyfile(sdk_archive, toolchain_asset)
        paths = [source_asset, vendor_asset, toolchain_asset]
        report["assets"] = [{"file": p.name, "sha256": sha(p), "bytes": p.stat().st_size} for p in paths]
        checksums(output, paths)
        inputs_unchanged(profile, identity, report["recipe"])
        report["status"] = "bundled"
    except (Error, OSError, ValueError, tarfile.TarError, zipfile.BadZipFile, subprocess.CalledProcessError) as error:
        report.update(status="failed", error=str(error))
        raise
    finally:
        finish_build_report(output, report)
    return {"report": str(output / "report.json"), "status": report["status"]}


def assemble(reports, output, complete=False):
    plan, _ = policy()
    rows = [(p.resolve(), m.read_json(p)) for p in reports]
    if not rows:
        raise Error("no artifact reports supplied")
    identity = rows[0][1]["identity"]
    profile = selected_profile(plan)
    lock, _, _, _ = m.verify(profile)
    if (identity["profile"] != str(profile.relative_to(ROOT))
            or identity["manifest_sha256"] != sha(profile / "Patches/manifest.sha256")
            or identity["upstream_commit"] != lock["upstream"]["commit"]
            or identity["source_tree"] != lock["reproduction"]["expected_tree"]):
        raise Error("artifact source identity is not the currently selected distribution profile")
    fingerprint = rows[0][1]["recipe"]
    build_tree = rows[0][1]["build_source_tree"]
    targets = []
    package_versions = set()
    sources = []
    files = {}
    for path, row in rows:
        if (row["status"] not in ("packaged", "bundled") or row["identity"] != identity
                or row["recipe"] != fingerprint or row["build_source_tree"] != build_tree):
            raise Error("artifact reports have failed, stale or mixed source/recipe identities")
        if fingerprint != recipe():
            raise Error("distribution recipe changed after artifact creation")
        if row["status"] == "packaged":
            target = row["target"]["id"]
            if target in targets or row["target"] != target_row(plan, target):
                raise Error("duplicate or unrecognized target report")
            targets.append(target)
            package_versions.add(row["package_version"])
            spec = row["target"]
            version = f"smart-u{identity['upstream_commit'][:12]}-p{identity['manifest_sha256'][:12]}"
            if row["version"] != version:
                raise Error("artifact version does not identify its pinned inputs")
            stem = f"mihomo-{spec['goos']}-{spec['output']}-{version}"
            suffixes = ["zip" if spec["goos"] == "windows" else "gz"]
            suffixes += ["pkg.tar.zst" if key == "pacman" else fmt
                         for key, fmt in plan["package_formats"].items() if spec.get(key)]
            expected_assets = {stem + "." + suffix for suffix in suffixes}
            if {a["file"] for a in row["assets"]} != expected_assets:
                raise Error("target is missing one or more required archive/package formats")
            packages = expected_assets - {stem + "." + suffixes[0]}
            if {p["file"] for p in row.get("package_checks", [])} != packages:
                raise Error("native packages have no matching payload checks")
            if spec.get("upx") and row["execution_gate"] != "upx-test-and-before-after-version-and-smart-config-test":
                raise Error("UPX target has no before/after executable verification")
            if spec.get("test") and row.get("test_gate") != "full-native-and-with-gvisor-no-skip-flags":
                raise Error("legacy test target has no complete full-suite gate")
        else:
            sources.append(path)
            if {a["file"] for a in row["assets"]} != {"source.tar.gz", "vendor.tar.gz", "toolchain.tar.gz"}:
                raise Error("incomplete corresponding-source bundle")
        for item in row["assets"]:
            name = item["file"]
            if Path(name).name != name or name in files:
                raise Error(f"unsafe or duplicate artifact name: {name}")
            asset = path.parent / name
            if not asset.is_file() or sha(asset) != item["sha256"] or asset.stat().st_size != item["bytes"]:
                raise Error(f"artifact checksum/size mismatch: {asset}")
            if row["status"] == "packaged" and name == stem + "." + suffixes[0]:
                if suffixes[0] == "zip":
                    with zipfile.ZipFile(asset) as zf:
                        member = f"mihomo-{spec['goos']}-{spec['output']}.exe"
                        if zf.namelist() != [member]:
                            raise Error("Windows archive has unexpected members")
                        with zf.open(member) as stream:
                            payload_sha = hashlib.file_digest(stream, "sha256").hexdigest()
                else:
                    with gzip.open(asset) as stream:
                        payload_sha = hashlib.file_digest(stream, "sha256").hexdigest()
                if payload_sha != row["binary"]["sha256"]:
                    raise Error("archive does not contain its reported executable")
            files[name] = (asset, item)
    required = {r["id"] for r in plan["targets"]}
    if len(sources) != 1:
        raise Error("artifact assembly requires one corresponding-source bundle report")
    if len(package_versions) != 1:
        raise Error("artifact package versions disagree")
    if complete and set(targets) != required:
        raise Error("complete distribution is missing targets: " + ", ".join(sorted(required - set(targets))))
    output = m.new_output(output)
    for name, (asset, _) in files.items():
        shutil.copyfile(asset, output / name)
    evidence = output / "provenance"
    evidence.mkdir()
    for path, row in rows:
        name = row.get("target", {}).get("id", "source")
        shutil.copyfile(path, evidence / (name + ".json"))
    cores = {}
    for _, row in rows:
        if row["status"] == "packaged":
            spec = row["target"]
            name = f"mihomo-{spec['goos']}-{spec['output']}-{row['version']}." + ("zip" if spec["goos"] == "windows" else "gz")
            archive = next(a for a in row["assets"] if a["file"] == name)
            cores[spec["id"]] = {"archive": archive, "binary": row["binary"],
                                 "version": row["version"], "target": spec}
    catalog = {"schema_version": 1, "status": "complete-artifact-set" if complete else "selected-artifacts",
               "identity": identity, "recipe": fingerprint, "build_source_tree": build_tree, "targets": sorted(targets),
               "missing_targets": sorted(required - set(targets)), "product_acceptance": "separate-evidence-required",
               "assets": [files[name][1] for name in sorted(files)], "cores": cores}
    version_file = output / "version.txt"
    version_file.write_text(f"smart-u{identity['upstream_commit'][:12]}-p{identity['manifest_sha256'][:12]}\n")
    m.write_json(output / "catalog.json", catalog)
    checksum_paths = [output / name for name in files] + [output / "catalog.json", version_file] + list(evidence.iterdir())
    (output / "checksums.txt").write_text("".join(f"{sha(p)}  {p.relative_to(output)}\n" for p in sorted(checksum_paths)))
    return {"catalog": str(output / "catalog.json"), "status": catalog["status"], "targets": len(targets)}


def verify_catalog(directory, require_complete=True):
    """Verify a transported complete set against the current recipe, not a label."""
    directory = directory.resolve()
    catalog = m.read_json(directory / "catalog.json")
    plan, _ = policy()
    profile = selected_profile(plan)
    lock, _, _, _ = m.verify(profile)
    identity = catalog["identity"]
    supplied = set(catalog["targets"])
    required = {r["id"] for r in plan["targets"]}
    if (not supplied or not supplied.issubset(required)
            or set(catalog["missing_targets"]) != required - supplied
            or catalog["status"] != ("complete-artifact-set" if supplied == required else "selected-artifacts")
            or (require_complete and supplied != required)
            or catalog["recipe"] != recipe()
            or identity["profile"] != str(profile.relative_to(ROOT))
            or identity["upstream_commit"] != lock["upstream"]["commit"]
            or identity["manifest_sha256"] != sha(profile / "Patches/manifest.sha256")
            or identity["source_tree"] != lock["reproduction"]["expected_tree"]):
        raise Error("complete distribution has stale or incomplete source/recipe identity")
    listed = {}
    for line in (directory / "checksums.txt").read_text().splitlines():
        match = re.fullmatch(r"([0-9a-f]{64})  (.+)", line)
        if not match:
            raise Error("invalid distribution checksum line")
        digest, name = match.groups()
        if name in listed or name == "checksums.txt":
            raise Error("duplicate or self-referencing distribution checksum")
        path = m.relative_file(directory, name)
        if sha(path) != digest:
            raise Error(f"distribution checksum mismatch: {name}")
        listed[name] = digest
    actual = {str(p.relative_to(directory)) for p in directory.rglob("*") if p.is_file()}
    if set(listed) != actual - {"checksums.txt"}:
        raise Error("distribution contains unlisted or missing files")
    version = f"smart-u{identity['upstream_commit'][:12]}-p{identity['manifest_sha256'][:12]}"
    if (directory / "version.txt").read_text().strip() != version:
        raise Error("distribution version does not match its source")
    expected_assets = {"source.tar.gz", "vendor.tar.gz", "toolchain.tar.gz"}
    asset_index = {a["file"]: a for a in catalog["assets"]}
    if set(catalog["cores"]) != supplied:
        raise Error("catalog core index differs from its supplied targets")
    for spec in (r for r in plan["targets"] if r["id"] in supplied):
        stem = f"mihomo-{spec['goos']}-{spec['output']}-{version}"
        expected = {stem + (".zip" if spec["goos"] == "windows" else ".gz")}
        expected.update(stem + "." + ("pkg.tar.zst" if key == "pacman" else fmt)
                        for key, fmt in plan["package_formats"].items() if spec.get(key))
        expected_assets.update(expected)
        row = m.read_json(directory / "provenance" / (spec["id"] + ".json"))
        core = catalog["cores"][spec["id"]]
        archive_name = stem + (".zip" if spec["goos"] == "windows" else ".gz")
        if (row["status"] != "packaged" or row["identity"] != identity
                or row["recipe"] != catalog["recipe"] or row["target"] != spec
                or row["build_source_tree"] != catalog["build_source_tree"]
                or row["version"] != version or core["target"] != spec
                or core["version"] != version or core["binary"] != row["binary"]
                or not re.fullmatch(r"[0-9a-f]{64}", row["binary"]["sha256"])
                or {a["file"] for a in row["assets"]} != expected
                or core["archive"]["file"] != archive_name
                or core["archive"] != asset_index[archive_name]
                or any(a != asset_index[a["file"]] for a in row["assets"])):
            raise Error(f"target provenance mismatch: {spec['id']}")
        if spec.get("upx") and row["execution_gate"] != "upx-test-and-before-after-version-and-smart-config-test":
            raise Error("UPX target has no executable gate")
        if spec.get("test") and row["test_gate"] != "full-native-and-with-gvisor-no-skip-flags":
            raise Error("test target has no full-suite gate")
    source = m.read_json(directory / "provenance/source.json")
    if (source["status"] != "bundled" or source["identity"] != identity
            or source["recipe"] != catalog["recipe"]
            or source["build_source_tree"] != catalog["build_source_tree"]
            or {a["file"] for a in source["assets"]} != {"source.tar.gz", "vendor.tar.gz", "toolchain.tar.gz"}
            or any(a != asset_index[a["file"]] for a in source["assets"])):
        raise Error("corresponding source provenance mismatch")
    assets = catalog["assets"]
    if {a["file"] for a in assets} != expected_assets or len(assets) != len(expected_assets):
        raise Error("complete distribution is missing required payload formats")
    for asset in assets:
        path = m.relative_file(directory, asset["file"])
        if listed[asset["file"]] != asset["sha256"] or path.stat().st_size != asset["bytes"]:
            raise Error("catalog asset differs from verified distribution")
    return catalog


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("matrix")
    sub.add_parser("verify")
    tool = sub.add_parser("tool")
    tool.add_argument("--kind", choices=("go", "upx", "nfpm", "ndk"), default="go")
    tool.add_argument("--key", default="1.26-" + host())
    tool.add_argument("--output", type=Path, required=True)
    tool.add_argument("--cache", type=Path, default=ROOT / ".runtime/tool-archives")
    for name in ("build", "source"):
        p = sub.add_parser(name)
        p.add_argument("--workspace", type=Path, required=True)
        p.add_argument("--output", type=Path, required=True)
        p.add_argument("--profile")
        p.add_argument("--cache", type=Path, default=ROOT / ".runtime/tool-archives")
        if name == "build":
            p.add_argument("--target", default="host")
            p.add_argument("--package-version")
    p = sub.add_parser("assemble")
    p.add_argument("--report", action="append", type=Path, required=True)
    p.add_argument("--output", type=Path, required=True)
    p.add_argument("--complete", action="store_true")
    args = parser.parse_args()
    try:
        if args.command == "matrix":
            result = {"include": policy()[0]["targets"]}
        elif args.command == "verify":
            plan, _ = policy()
            profile = selected_profile(plan)
            result = {"status": "verified", "profile": str(profile.relative_to(ROOT)), "recipe": recipe(),
                      "targets": len(plan["targets"]), "manifest_sha256": sha(profile / "Patches/manifest.sha256")}
        elif args.command == "tool":
            output = m.new_output(args.output)
            executable, result = tool_install(args.kind, args.key, output, args.cache, policy()[1])
        elif args.command == "build":
            result = build(args.workspace, args.target, args.output, args.cache, args.profile, args.package_version)
        elif args.command == "source":
            result = source_bundle(args.workspace, args.output, args.cache, args.profile)
        else:
            result = assemble(args.report, args.output, args.complete)
        print(json.dumps(result, ensure_ascii=False, indent=2))
        return 0
    except (Error, KeyError, ValueError, OSError, tarfile.TarError, zipfile.BadZipFile, subprocess.CalledProcessError) as error:
        print(f"mihomo distribution error: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
