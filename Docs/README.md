# 文件狀態

| 文件 | 狀態 | 擁有範圍 |
|---|---|---|
| [MAINTENANCE.md](MAINTENANCE.md) | Active | 現有工具、上游 pin、Patch 生命週期與驗證責任 |
| [MIGRATION.md](MIGRATION.md) | Partial（來源已採用） | root 單一來源已提升；第四階段完整矩陣與產品驗收待完成；macOS 基線及 UDP 共通路徑歸因另列 |
| [Distribution/README.md](../Distribution/README.md) | Active（流程實作；hosted 驗證待執行） | 手動 CI、原 Alpha 完整資產、GitHub Release／四架構 GHCR、來源與校驗、失敗恢復 |
| [PATCH_REVIEW.md](PATCH_REVIEW.md) | Active（審查與採用記錄） | 拆分前評分快照、現行責任對照與 0013 上游一般政策的決定及驗證範圍 |
| [PATCH_INTENTS.md](PATCH_INTENTS.md) | Active（意圖索引） | 14 份歷史與現行 14 份 Patch 的原始目的、行為與退出條件 |
| [PATCH_INTENT_SOURCES.md](PATCH_INTENT_SOURCES.md) | Active（來源登記；逐項限制） | 原始任務、使用者要求及後續修正、接受設計、rollout／提交證據與覆蓋缺口 |
| [PATCH_SPLIT_0007.md](PATCH_SPLIT_0007.md) | Active（拆分基準） | 七項責任拆分及當時相同來源 tree 證據；現行 0013 政策採用另由審查與 M02 決定記錄 |

程式、lock、series、manifest 與測試命令定義可執行現況。計畫不代表已實作或通過驗收。
新增或退役能力時同步更新 owning contract、Patch 登記與本表；不以文件修改解釋未查明的回歸。
