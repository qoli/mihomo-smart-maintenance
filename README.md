[LocalClash LuCI](https://github.com/qoli/localclash-luci) · [LocalClash](https://github.com/qoli/localClash)

LocalClash LuCI 是 LocalClash 的 OpenWrt 網頁管理介面，讓你在路由器後台設定與管理 Mihomo 代理服務。

# Mihomo Smart maintenance

面向 `vernesong/mihomo` 的 `Alpha`，以固定上游 SHA、可重播 Patch 與獨立契約測試
維護 Smart。root 是唯一活躍來源，已採用本輪核對的直接上游 HEAD 與適配後 Patch。
來源更新依 Patch 契約與差分回歸判定；已證明在 Patch 責任外的問題獨立追蹤。
[建置／封裝](Distribution/README.md)由本目錄擁有，完整矩陣與公開發布已通過手動 CI，
產品驗收仍有獨立待完成項目。

維護工具需要 Python 3.10+、Git；分發需要 Python 3.12+，並使用已鎖定的工具鏈。

GitHub CI 全部手動啟動。提交並推送後，可從 Actions 的 **Release pinned Smart** 執行完整
建置及 GitHub Release／四架構 GHCR 發布；參數、資產與失敗恢復見
[手動發布](Distribution/README.md#手動發布)。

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
| 新核心的 profile、平台及工具鏈 | [plan.json](Distribution/plan.json)、[tools.lock.json](Distribution/tools.lock.json) |

原始碼及複製的回歸測試依上游 [GPL-3.0](LICENSE) 維護；未包含訂閱、正式配置或 cache.db。
