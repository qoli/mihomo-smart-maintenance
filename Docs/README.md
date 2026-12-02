# 文件狀態

| 文件 | 狀態 | 擁有範圍 |
|---|---|---|
| [MAINTENANCE.md](MAINTENANCE.md) | Active | 現有工具、上游 pin、Patch 生命週期與驗證責任 |
| [MIGRATION.md](MIGRATION.md) | Partial（來源已採用；產品仍有缺口） | 第四階段來源採用與歸因記錄；後續完整發布及 UDP 產品 PARTIAL 見 Patch 審查的最新證據 |
| [Distribution/README.md](../Distribution/README.md) | Active（流程；已完成 hosted 發布） | 手動 CI、原 Alpha 完整資產、GitHub Release／四架構 GHCR、來源與校驗、失敗恢復；發布結果與產品驗收分列 |
| [PATCH_REVIEW.md](PATCH_REVIEW.md) | Active（現行 14 份重新評分） | 各 Patch 的原始目的、上游差距、價值／留存／成本、退役條件；正式路由器 UDP/53 歸因、發布／產品證據、A17 反事實與歷史快照 |
| [PATCH_INTENTS.md](PATCH_INTENTS.md) | Active（意圖索引） | 14 份歷史與現行 14 份 Patch 的原始目的、行為與退出條件 |
| [PATCH_INTENT_SOURCES.md](PATCH_INTENT_SOURCES.md) | Active（來源登記；逐項限制） | 原始任務、使用者要求及後續修正、接受設計、rollout／提交證據與覆蓋缺口 |
| [PATCH_SPLIT_0007.md](PATCH_SPLIT_0007.md) | Active（拆分基準） | 七項責任拆分及當時相同來源 tree 證據；現行 0013 政策採用另由審查與 M02 決定記錄 |

程式、lock、series、manifest 與測試命令定義可執行現況。計畫不代表已實作或通過驗收。
新增或退役能力時同步更新 owning contract、Patch 登記與本表；不以文件修改解釋未查明的回歸。
