# 文件狀態

| 文件 | 狀態 | 擁有範圍 |
|---|---|---|
| [MAINTENANCE.md](MAINTENANCE.md) | Active | 現有工具、上游 pin、Patch 生命週期與驗證責任 |
| [MIGRATION.md](MIGRATION.md) | Partial | 第一至第三階段來源契約已建立；完整套件問題、分發與產品驗收待第四階段 |
| [PATCH_REVIEW.md](PATCH_REVIEW.md) | Active（審查快照） | 拆分前 8 份候選／14 份歷史的評分與建議，附現行拆分對照 |
| [PATCH_INTENTS.md](PATCH_INTENTS.md) | Active（意圖索引） | 14 份歷史與現行 14 份候選的原始目的、行為與退出條件 |
| [PATCH_INTENT_SOURCES.md](PATCH_INTENT_SOURCES.md) | Active（來源登記；逐項限制） | 原始任務、使用者要求及後續修正、接受設計、rollout／提交證據與覆蓋缺口 |
| [PATCH_SPLIT_0007.md](PATCH_SPLIT_0007.md) | Active（候選已實作） | 七項責任拆分、依賴、測試入口與相同來源 tree 證據；後續上游縮減目標 |

程式、lock、series、manifest 與測試命令定義可執行現況。計畫不代表已實作或通過驗收。
新增或退役能力時同步更新 owning contract、Patch 登記與本表；不以文件修改解釋未查明的回歸。
