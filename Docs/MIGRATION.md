# 從歷史 fork 遷移至 Patch 維護

狀態：Partial。現有重現工具已建立；最新上游適配、完整分發與產品驗收仍待完成。

## 已建立的基線

實際 SHA 與方法參考由 `Upstream.lock.json` 擁有，不在本計畫重抄另一份版本表。
初始 pin 是舊 fork 與 vernesong 的共同祖先；這是重現起點，不是建議長期停留的版本。
從目前 fork 提取 14 份 production Go Patch，排除已撤銷的 UDP 選舉實驗。
10 份新增回歸檔案移至 root-owned test overlays；沒有重新實作或改變 Smart 行為。

舊 README、AGENTS、fork-intent 文件及 GitHub build workflow 不注入 upstream source。
完整排除清單在 lock；舊 workflow bytes 保存於 `Distribution/legacy-build.yml`。
因此 expected_tree 表示「舊 fork 的全部 Go source／tests，加上共同祖先的其他檔案」，
不是宣稱與舊 fork 的完整 repo 或公開 binary 相同。

初次重播的 index stat cache 問題保留於 `.runtime/bootstrap-v1/report.json`；工具修正後的
重現及驗證使用新 run。此工具開發失敗不記作上游或 Smart 產品失敗。
實際候選的 `.runtime/candidate-d7c67333-replay/report.json` 在第一份保留長連線 Patch
即出現原始 Git 衝突。這證明不能直接沿用歷史 patch stack，不代表該行為應該退役。

## 遷移順序

| 階段 | 工作 | 完成條件 |
|---|---|---|
| 0 | 保存現版、重現工具、獨立測試與候選失敗證據 | 已建立；精確命令與結果以 run evidence 為準 |
| 1 | 以最新 vernesong 為乾淨起點，先適配 DT-01、SC-07 | 兩項與共享依賴回歸通過，不提升整體 pin |
| 2 | 重建 SC-01／02／03 的整合點與選舉責任 | 長連線、倍率、協定／家族隔離、取消與期限保持契約 |
| 3 | 適配 SC-04／05／06；利用上游等價觀測，刪除重複實作 | UDP 冷卻、影片、DoH 靜默及 localClash 消費介面通過 |
| 4 | root-owned 分發、完整驗證及候選採用 | 來源可追溯、適用 suite 及產品選測有證據，才更新 pin |

此表是遷移計畫，不是已執行的上游變更。不要先將 130 個歷史差異機械重放，再用剩下的
測試修整。以最新直接上游為新乾淨基底，只重建仍必要的契約，每次縮小維護面。
初始工具只能在全部現行 Patch 成功時執行 suite；階段性改進應使用新的候選維護副本，
它的 pin、series、契約處置與 manifest 必須一起保存，不能暫時刪 Patch 冒充完整通過。

## 已知需要決策或適配的地方

- 上游 `adoptUnwrapWinner()` 仍會 `closeSameConnection(..., false)`；
  `recordSiteKey()` 亦有既有連線關閉路徑。SC-01 審查不能只刪成功路徑的一個呼叫。
- 新版 target、Store、cache 及 LightGBM 已重構。不要覆蓋整份 `smart.go`；把必要 hook
  縮到成功勝者發佈、候選資格、錯誤分類、觀測／關閉責任的位置。
- 上游協定 scoped winner 與本 fork 的進行中選舉隔離不等價。winner 快取是否擴大協定
  隔離要明確決定，不能順便改掉地址家族等待鍵、ASN 別名或續期身分。
- 上游 response probe 對 403、地區及出口狀態的決策，可能改變 SC-03。可以使用出口
  地區／ASN 作診斷，但是否自動封鎖須先核對具體語意，不直接跟隨新預設。
- 中途讀寫 error callback 與丟包增量視窗值得借用；保留取消／期限分類及 relay 快路徑。
- 最新直接上游已有 DoH 撥號 timeout 修正；本 fork 的 `dialHTTPS`／備援 client 會覆寫
  transport hook，需證明主／備援的 deadline 與取消仍一致。先補 SC-06 可重跑的契約測試。
- `videoDegradations` 已由 localClash 消費，`udpNoResponses` 是另一類證據，不得混成
  一般節點禁用池。測試應包含讀取狀態與自然下一筆流量的行為。
- 舊分發政策含獨立 rolling、checksums、完整 build gate、限定平台的 UPX。root build
  現在只有 host binary 與來源版本；不能稱為原 90 組分發已遷移。

## 建議保留的長期規則

定期觀測直接上游，每次只推進一個完整 SHA；偵測、候選適配、採用及發布分開。
對上游等價實作優先退役 Patch，測試仍留在 root。只有實際同一責任才建立外層 adapter，
不為了消除 diff 另建第二套 Smart 引擎或複製全部上游 API。
不新增任意 patch 數量／行數限制，也不把未知錯誤變成 fallback。

目前已初始化為本地 Git repo，初始分支為 main；尚未設定遠端、推送或部署。
後續由使用者決定公開 repository 名稱與遠端；舊 fork 及現有發布入口維持原狀。
