# Mihomo Smart maintenance

Read `Docs/MAINTENANCE.md` and the applicable contracts before changing pins,
patches, test overlays or distribution. `Upstream.lock.json` owns the exact
source pin; `Patches/Mihomo/series` owns patch order. Do not duplicate them in docs.

The root is the sole active source profile. Adopt a new upstream pin when strict
replay, affected patch contracts and essential builds support it. Classify
failures by demonstrated responsibility and differential regression, including
shared dependencies; a file outside a patch is not proof of independence.
Established upstream/environment/product-layer problems remain failed evidence
and are tracked separately from source adoption. Unknown causes require review.
Full distribution, product acceptance and publication are separate decisions;
source adoption never turns their pending or failed results into passes.

- The sole direct upstream is `https://github.com/vernesong/mihomo.git`, `Alpha`.
  MetaCubeX is transitive upstream. A remote called `upstream` is not provenance.
- Work in the current checkout. Do not create or switch branches or worktrees
  without explicit user authorization. No commit, push, release, installation or
  live-router change is implied by maintenance work.
- Use `Scripts/maintain.py` and new output directories. Source snapshots and the
  bare object cache are disposable artifacts; existing checkouts are read-only
  inputs. Never reset/clean an existing checkout or store patched commits there.
- A patch conflict is evidence. Keep its report and original error. Do not use
  three-way application, fuzzy matching, rejected hunks, ignored errors, skipped
  patches or a silent fallback to an old binary to declare an update successful.
- Existing behavior is authorized for maintenance. Routine compatibility edits
  that preserve its contract do not require repeated approval. If an upstream
  change requires changing or retiring user-visible behavior, present the actual
  alternatives and evidence; do not silently weaken the contract.
- Prefer shrinking or retiring patches when upstream is behaviorally equivalent.
  Contract tests live under `Tests/Contracts`, independently of patch lifetime.
  An upstream rewrite may require adapting test access, not dropping assertions.
- `Contracts/contracts.json` records behavior and known limits. Patch metadata
  records purpose, origin, watch paths and retirement conditions. Update affected
  ownership and maturity in the same change as implementation.
- New needs owned by localClash/LuCI, config generation, pool preparation or
  distribution belong there. Do not add them to the Smart source patch stack.
- Run `python3 -m unittest discover -s Tests -p 'test_*.py'`, `verify`, two fresh
  replays and affected Go suites. Record exact upstream SHA, manifest hash,
  source tree, toolchain, commands and original failures. Compilation, local
  regressions, full suites and router acceptance are distinct evidence.
- `.runtime/` contains generated snapshots, binaries, indexes, objects and logs.
  Never commit it or subscriptions, credentials, live config or cache.db.
- Reuse the shared Go build cache reported by `go env GOCACHE`. Check that
  its volume is mounted before running suites. Do not create per-run Go caches
  under `.runtime/` for routine builds. See the storage policy in
  `Docs/MAINTENANCE.md` for isolated experiments and SDK retention.
- Contract overlays contain Go tests and explicitly declared `kind: fixture`
  assets under `testdata/`. Fixtures may not replace production source. The
  consumer suite imports an exact localClash commit into a disposable snapshot;
  `MIHOMO_LOCALCLASH_SOURCE` is an explicit object source, never a failure fallback.
- Respect the GPL-3.0 license of upstream and copied source/tests. Preserve
  notices and provide corresponding source with future binary distribution.
