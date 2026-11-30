# Mihomo Smart maintenance

面向 `vernesong/mihomo` 的 `Alpha`，以固定上游 SHA、可重播 Patch 與獨立契約測試
維護 Smart。root 保留既有 fork 的可重現基線；[Alpha 候選](Candidates/alpha/README.md)
分階段適配最新直接上游，尚未完成整體 Smart 契約及新版核心驗收。

需要 Python 3.10+、Git；Go 套件驗證與建置另需相容的 Go toolchain。

```sh
python3 Scripts/maintain.py verify
python3 Scripts/maintain.py fetch
python3 Scripts/maintain.py replay --output .runtime/baseline-001
python3 Scripts/maintain.py test --workspace .runtime/baseline-001 --suite focused
```

既有本機原始碼可明確作為離線物件輸入：

```sh
python3 Scripts/maintain.py fetch --source-repo ../mihomo-Alpha
```

候選比較、Patch 適配／退役、測試分層及採用流程見 [維護 SOP](Docs/MAINTENANCE.md)。
目前遷移範圍與缺口見 [遷移計畫](Docs/MIGRATION.md)，文件狀態見 [Docs](Docs/README.md)。
所有輸出目錄必須是新的；來源 checkout 不會被 reset／clean。

| 要查的事 | 唯一來源 |
|---|---|
| 上游 remote、分支、完整 pin 與重現 tree | [Upstream.lock.json](Upstream.lock.json) |
| Patch 實際順序 | [series](Patches/Mihomo/series) |
| Patch 與測試輸入的 bytes | [manifest.sha256](Patches/manifest.sha256) |
| Patch 責任、原始提交、退出條件 | [registry.json](Patches/registry.json) |
| 行為、共享依賴與已知限制 | [contracts.json](Contracts/contracts.json) |
| 回歸測試注入與命令 | [overlays.json](Tests/overlays.json)、[commands.json](Tests/commands.json) |

原始碼及複製的回歸測試依上游 [GPL-3.0](LICENSE) 維護；未包含訂閱、正式配置或 cache.db。
