# 從歷史 fork 遷移至 Patch 維護

狀態：Partial。第一階段 DT-01／SC-07 已完成；第二階段 SC-01／02／03 的基礎整合
已納入獨立候選。與影片／UDP 冷卻及完整 timing 的交界、其他 Smart 契約、完整套件問題、
分發與產品驗收仍待完成。root 整體 pin 尚未提升。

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
| 1 | 以最新 vernesong 為乾淨起點，先適配 DT-01、SC-07 | 已完成兩項、共享依賴與 race 回歸；完整套件失敗另列，整體 pin 未提升 |
| 2 | 重建 SC-01／02／03 的整合點與選舉責任 | 基礎整合已建立；跨階段冷卻與完整 timing 接線仍由階段 3 完成 |
| 3 | 適配 SC-04／05／06；利用上游等價觀測，刪除重複實作 | UDP 冷卻、影片、DoH 靜默及 localClash 消費介面通過 |
| 4 | root-owned 分發、完整驗證及候選採用 | 來源可追溯、適用 suite 及產品選測有證據，才更新 pin |

階段 1、2 在獨立候選執行，階段 3、4 仍是後續計畫。不要先將歷史差異機械重放，再用剩下的
測試修整。以最新直接上游為新乾淨基底，只重建仍必要的契約，每次縮小維護面。
工具要求所選維護副本的全部 Patch 都成功，才可執行 suite。階段性副本的 pin、series、
契約處置、included／pending scope 及 manifest 一起保存，不能暫時刪 Patch 冒充完整通過。

## 第一階段結果

實作及重跑入口位於 [Candidates/alpha](../Candidates/alpha/README.md)。該副本鎖定本輪從
直接上游核對的 SHA，只納入 DT-01／SC-07。root 只更新候選狀態與副本位置，
其 upstream pin、expected_tree、14 份歷史 Patch 與 10 份測試未改。

- DT-01 仍需要保留。舊 Patch 雖可套用，已從候選重新產生只修改 TCP 撥號入口的最小差異，
  移除歷史檔尾格式變更。未修正版在 DNSMapping／DNSHosts 的 IPv4／IPv6 四例送出域名；
  修正後八個 SOCKS wire／echo 案例全數通過，無有效 IP、顯式域名與 Fake-IP 維持域名語意。
- SC-07 仍需要適配。舊 Patch 因上游格式清理失效；重新產生時只保留原已授權的排程行為。
  對照版在短回應及無效模型後退出，修正版均保留下一個 tick，舊檔案／載入模型持續有效，
  合法新模型才寫入並 reload。對照為上游加可注入 ticks 的測試入口，沒有先修復其 return。
- 兩次乾淨重播得到同一 tree；focused、共享依賴、race，以及 `with_gvisor` 的共享套件通過。
  維護工具 22 項測試通過，原歷史基準用新工具仍重現相同 tree。
- 一般 `go test ./...` 未通過：`listener/inbound` 的多項併發／互通案例出現 connection reset
  等錯誤。首輪失敗保留；單獨 VLESS 子案例對照通過，未改 production code 的同版上游
  整包亦失敗，有八個相同的頂層項目與相同的 connection reset 類型。兩次失敗清單不完全
  一致，其餘差異未逐項歸因；不將完整套件改記成功。一般套件先失敗，因此 suite 中第二個
  完整 `with_gvisor` 命令未執行。

原始證據位於 root `.runtime/stage-1/`：`before-tests.json`、`controls.json`、
`candidate-001/report.json`、`candidate-001/tests-*/report.json`、`shared-gvisor.json`、
`legacy-final/report.json`、`tool-tests.log` 及 `inbound-upstream-package.json`。
全套件通過、Docker 互通、正式 router、CI hosted run 與其他 pending 契約都不由本輪局部結果補齊。

## 第二階段結果

實作範圍及介面選擇見候選 [README](../Candidates/alpha/README.md#第二階段基礎整合)，
實際輸入由候選 lock／series／manifest 擁有。本階段沿用同一直接上游 pin，root 歷史基準未變。

選舉協調、不可變 winner 身分、倍率恢復、TCP 先發競速及 UDP 預算已重新接上新版入口；
沿用新版排名、Store 持久化與 metric/error wrappers，沒有覆蓋全部舊引擎。
一般 TCP／UDP 的 winner 共享及規則 SmartTarget 保留，不順帶採用上游新 key 重映射；
進行中等待鍵另分協定與地址類型，ASN 別名不延長原選舉的選定時間或閒置期限。

對同版未修改 production code 的上游，獨立回歸重現 TCP／UDP 換 winner、普通 TLS 品質清理
及 site-key 變化中斷既有 tracker，並確認實際 probe 使用 robots.txt、403 被記錄為封鎖。
候選改用成功 leader 發佈、統一的串流保留責任及根路徑 StatusTest。
回歸包含真正 HTTP CONNECT 的逐塊資料交換，以及高倍率恢復接新請求時原串流持續完整。

SC-02／03 目前標記 `base-adapted-pending-stage-3-integration`。影片／UDP 冷卻資格、
交付前否決／原 context 重選及其專屬錯誤分類，必須在階段 3 與 SC-04 一起接線；
完整 first-write／first-read／close 關聯由 SC-05 擁有。本階段沒有退役這些契約。

- 嚴格雙重播得到相同 tree，focused、共享套件、race 及 `with_gvisor` 共享套件全部通過。
  維護工具 22 項測試通過，root 歷史基準仍重現原 tree。
- 一般完整套件仍未通過，失敗套件為 `listener/inbound`，共 11 個頂層項目，包含
  connection reset、context deadline exceeded。與第一階段保存的同 pin、未改 production code
  上游整包對照有四個共同頂層項目，但失敗集合不同，不能把其餘差異一概歸為同一原因。
  原始失敗未覆寫；suite 在第一個命令停止，因此完整 `with_gvisor` 未執行。
- 本機逐塊 echo 證明受控串流跨過換線／倍率回升後仍可傳輸，不等於正式 router、真實服務
  或長時間播放驗收。Docker 互通、CI hosted run、分發與正式環境均未執行。

本輪原始證據位於 root `.runtime/stage-2/`：`upstream-control.json`／log、
`candidate-001/report.json`、`candidate-001/tests-*/report.json`／log、
`legacy-compatibility/report.json`、`tool-tests.log` 及彙整 `summary.json`。
所有 suite 報告包含 pin、manifest、tree、scope、toolchain 與原始命令；局部通過不提升 root pin。

## 已知需要決策或適配的地方

- 上游 `adoptUnwrapWinner()` 及 `recordSiteKey()` 的連線關閉已由候選處理；
  後續同步仍需檢查上游新增的清理路徑，普通 TLS 保留責任不能只存在成功路徑。
- 新版 target、Store、cache 及 LightGBM 已重構。不要覆蓋整份 `smart.go`；把必要 hook
  縮到成功勝者發佈、候選資格、錯誤分類、觀測／關閉責任的位置。
- 候選保留一般 winner 的原 TCP／UDP 共用範圍與 ASN 別名，等待鍵另外隔離協定／地址類型。
  上游新 SmartTarget 重映射與自動地區封鎖未採用；未來要改策略須提出行為差異及證據。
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
