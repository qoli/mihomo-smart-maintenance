# 從歷史 fork 遷移至 Patch 維護

狀態：Partial（來源已採用，完整分發已公開發布，產品驗收仍有待完成項目）。第一至第三階段的來源適配
涵蓋 DT-01 與 SC-01 至 SC-07，現已由獨立候選移至 root，成為唯一活躍來源。
冷卻、timing、同筆 DoH 備援及 localClash 消費介面已有本機契約。
原候選 0007 已按原始目的拆成七份，重組後的 production／測試 tree 不變，詳見
[拆分紀錄](PATCH_SPLIT_0007.md)；這不是第四階段採用或策略等價退役。
其後已依 [M02 決定](PATCH_INTENT_SOURCES.md#m02) 將一般 key／ASN 判定接回上游，
0013 僅保留影片薄整合，來源／測試 tree 隨這項明確政策變更更新。
第四階段已開始：根目錄建置／封裝、完整 Linux 套件與獨立 iStoreOS 驗收已有結果，
完整矩陣及發布已由獨立手動 CI 完成，產品 UDP 驗收缺口仍待處理；它不再被當作來源 pin 提升的前置依賴。
macOS 已在乾淨上游重現的入站併發失敗列為上游／環境基線，不單獨作為本輪 Patch 採用阻擋。
本輪一般 key／ASN 的驗證及完整入站套件對照，見 [0013 採用記錄](PATCH_REVIEW.md#a13-upstream-review)。

## 已建立的歷史基線

實際 SHA 與方法參考由 `Upstream.lock.json` 擁有，不在本計畫重抄另一份版本表。
初始 pin 是舊 fork 與 vernesong 的共同祖先；這是重現起點，不是建議長期停留的版本。
從目前 fork 提取 14 份 production Go Patch，排除已撤銷的 UDP 選舉實驗。
10 份新增回歸檔案移至 root-owned test overlays；沒有重新實作或改變 Smart 行為。

舊 README、AGENTS、fork-intent 文件及 GitHub build workflow 不注入 upstream source。
完整排除清單在 lock；舊 workflow bytes 保存於 `Distribution/legacy-build.yml`。
因此初始 expected_tree 表示「舊 fork 的全部 Go source／tests，加上共同祖先的其他檔案」，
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
| 2 | 重建 SC-01／02／03 的整合點與選舉責任 | 已建立；跨階段接線由階段 3 補齊 |
| 3 | 適配 SC-04／05／06；利用上游等價觀測，刪除重複實作 | 已加入 UDP／影片冷卻、DoH 靜默、timing 及實際 localClash 消費契約；驗證範圍與失敗另列 |
| 4 | root-owned 分發、完整驗證及來源採用 | Patch 責任／差分回歸、雙重播與基本建置支持來源採用；完整分發與產品驗收各自保留結果 |

階段 1 至 3 在獨立候選執行，階段 4 驗證後已將來源移至 root。以下階段結果記錄當時狀態，
其中「root 歷史基準未變」不代表現行來源仍停在該基準。不要先將歷史差異機械重放，再用剩下的
測試修整。以最新直接上游為新乾淨基底，只重建仍必要的契約，每次縮小維護面。
工具要求所選維護副本的全部 Patch 都成功，才可執行 suite。階段性副本的 pin、series、
契約處置、included／pending scope 及 manifest 一起保存，不能暫時刪 Patch 冒充完整通過。

## 第一階段結果

當時實作及重跑入口位於 [歷史 Candidates/alpha](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Candidates/alpha/README.md)。該副本鎖定本輪從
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

實作範圍及介面選擇見候選 [README](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Candidates/alpha/README.md#第二階段基礎整合)，
實際輸入由候選 lock／series／manifest 擁有。本階段沿用同一直接上游 pin，root 歷史基準未變。

選舉協調、不可變 winner 身分、倍率恢復、TCP 先發競速及 UDP 預算已重新接上新版入口；
沿用新版排名、Store 持久化與 metric/error wrappers，沒有覆蓋全部舊引擎。
第二階段當時保留一般 TCP／UDP winner 共享及規則 SmartTarget，未採用上游新 key 重映射；
進行中等待鍵另分協定與地址類型，ASN 別名不延長原選舉的選定時間或閒置期限。
後續 M02 已明確同意並完成一般 key／ASN 跟隨上游；此處原階段證據與當時輸入仍保留。

對同版未修改 production code 的上游，獨立回歸重現 TCP／UDP 換 winner、普通 TLS 品質清理
及 site-key 變化中斷既有 tracker，並確認實際 probe 使用 robots.txt、403 被記錄為封鎖。
候選改用成功 leader 發佈、統一的串流保留責任及根路徑 StatusTest。
回歸包含真正 HTTP CONNECT 的逐塊資料交換，以及高倍率恢復接新請求時原串流持續完整。

第二階段當時將 SC-02／03 標記 `base-adapted-pending-stage-3-integration`。影片／UDP 冷卻資格、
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

## 第三階段結果

新增責任與操作入口見候選 [README](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Candidates/alpha/README.md#第三階段整合)，
pin／series／契約狀態與來源 tree 由候選 metadata 擁有。本階段未改 root 歷史基準。

SC-04 保留原門檻與 node／wildcard／協定範圍，回接至新版 wrapper、Store 與選舉。
實際 loopback UDP 測試涵蓋否決後遲來回包、自然下一筆流量換出口、候選耗盡、手動成員、
TCP winner 保留及交付前否決／原 context 重選。影片 TCP／UDP 用 tracker 差分及推進採樣時鐘
驗證連續慢速確認、單一 tracker 的原子關閉原因與消費狀態；不是牆鐘長時間實播。

SC-05 沿用新版中途錯誤 observer、first-write CloseOnce 及 TCP loss windows，僅補 timing 關聯。
已有實際 first-write／first-read／close callback log、同一 trace／tracker ID、未觀測／重複 first-write
及原生 TCP relay 解包斷言；未宣稱窮盡所有協定快路徑。

SC-06 已將原 50 候選離線情境改為 checked-in loopback 契約，使用實際 Smart／selector、
HTTP CONNECT 代理及 HTTP/1.1／2 TLS DNS 端點。包含 client 續用、原路較慢仍勝出、
兩路靜默、固定／中途切換成員、舊並行請求存續、CONNECT 靜默與取消。
未改 production code 的同 pin 直接上游在冷 TLS 與重用 DoH 靜默情境皆耗盡查詢期限。

首次移植雖可拿到備援答案，原 TLS socket 仍超過查詢預算；保留該失敗後補上握手生命週期，
只在 GotConn 前由查詢擁有，取消時釋放且不寫入節點失敗／假成功。正式首輪 race 又抓到
逾時還原 DNS ID 與背景 Pack 的競爭；主／備援改為啟動前各自複製訊息。
這兩項是移植適配缺陷，不能寫成已證明的直接上游缺陷。

consumer suite 以真實 Smart JSON 驅動固定 localClash commit 的消費函式，核對有效冷卻、
上一輪後的影片證據與 UDP 專屬否決分離。Go 測試與明確 `kind: fixture` 的 runner 都納入
manifest／重播 tree；非 Go fixture 限制在 testdata，不能覆蓋 production source。
套件起初的 Go-only overlay 拒絕已保留，工具增補 fixture 宣告與 3 項回歸後才重新驗證。

- 嚴格雙重播得到同一 tree；focused、shared、race、`with_gvisor` shared 及 producer →
  實際 localClash consumer 全部通過。維護工具 25 項測試通過，root 歷史基準仍重現原 tree。
- 移除 UDP monitor hook 及移除 DoH 握手清理 hook 的獨立快照，分別以缺少否決、原 TLS
  socket 超過查詢預算失敗；未改 production code 的直接上游在相同冷 TLS／重用 DoH 案例
  以 query deadline 失敗。這些控制失敗與正式成功分開記錄，沒有覆寫初次 race 報告。
- 一般完整套件仍未通過，只有 `listener/inbound` 套件失敗，共 14 個頂層項目，包含
  connection reset、context deadline exceeded。原版整包對照先前也有重疊項目與相同類型，
  但失敗集合並不相同，其餘差異未逐項歸因。未設定 inbound concurrent／interop 的跳過旗標；
  第一個完整命令失敗，因此完整 `with_gvisor` 未執行。
- Router、真實出口／播放、巢狀 Docker 協定互通、hosted CI、正式打包／UPX／rolling
  都未由本輪局部結果補齊。第三階段結果是來源與本機契約適配，第四階段仍需驗收及採用決定。

原始證據位於 root `.runtime/stage-3/`：`candidate-002/report.json` 及 `tests-*/report.json`／log、
`candidate-002/tests-consumer/localclash/report.json`／`consumer.log`、`controls.json` 及各控制 log、
`candidate-001/tests-race/1.log`、`tool-fixture-rejection.txt`、`tool-tests.log`、
`legacy-compatibility/report.json` 與彙整 `summary.json`。
完整 SHA、manifest、tree、runner、toolchain、消費端來源及命令以這些報告與 metadata 為準。

## 第四階段結果與獨立驗收缺口

狀態：來源已採用；完整分發與產品驗收仍為 Partial。根目錄
[分發入口](../Distribution/README.md) 已建立，plan 現在選擇唯一的 root 來源。
既有公開分發入口沒有變更。下列資產與產品結果仍對應移轉前候選的 manifest／binary SHA。
候選的 production／含測試 source tree 與第三階段最後一次一般 key／ASN 決定後相同；
本階段只新增分發輸入、suite 接線及驗證狀態。內嵌 CA 屬於明列的 build input，另記 build tree。

- 已將原 90 組矩陣逐項保留到 plan，鎖定各工具 archive SHA；用維護工具測試核對矩陣沒有遺漏。
  gzip／Windows ZIP、DEB／RPM／Pacman、UPX、來源與 vendor／SDK bundle、checksums 及完整
  assemble gate 都有 root-owned 入口。host 與選定跨平台資產已實際建置，並非 90 組均已執行。
  相同 Linux compatible 目標的兩次新建置得到相同 binary 與 gzip bytes，並與 VM 實測 SHA 相同。
- MetaCubeX 固定 SDK 下的 focused、shared、race、producer → 真實 localClash consumer 及 host
  build 均通過。Linux arm64 容器的一般與 `with_gvisor` 主 module 完整套件通過，無 concurrent／
  interop 跳過旗標；Linux amd64 的正式 build gate 也執行兩種完整命令及 UPX 前後檢查。
  amd64 在此 Mac 的 Docker emulation 執行，不能寫成 hosted CI 或實體 amd64 驗收。
- macOS 的 `TestInboundVless_Encryption` 在相同 MetaCubeX Go 1.26.11 下，候選與零 Patch 的
  乾淨直接上游都出現 connection reset；兩者整個 `listener/inbound` 目錄的 tree 相同。
  這類已在上游重現的併發失敗歸類為上游／本機環境基線，不單獨作為 Patch 回歸或採用阻擋。
  實際失敗子案例的集合不同，尚未證明每一項都有同一根因；沒有宣稱所有歷史失敗均與 Patch
  無關，也不將 macOS 完整套件改記 PASS。原始輸出保留，未縮小併發、改 assertion 或跳過案例。
- 獨立 `test/go.mod` 的 Docker 協定模組在 `-mod=readonly` 編譯時即因依賴圖需要更新而失敗，
  尚未執行 Docker 互通。主 module 的 `./...` 成功不能補齊這個獨立 module。

產品選測依 localClash 的 iStoreOS Skill，在新建的 router／獨立 LAN client QEMU 中進行，
使用實際安裝器配對的 Core v0.133、LuCI v0.101 與真實訂閱；不是將目前來源 HEAD 當成已測版本。
先建立舊核心使用狀態，再保留 workspace 替換候選，核對 guest binary SHA、正式 render／隔離
config-test、服務停止／恢復、takeover／DNS lease 及 LAN oracle；人為隔離 LAN 的負向控制確實失敗。

最終候選的直接 TCP／UDP／DNS、實際 Smart TCP 與停止／恢復場景取得正向結果；Smart UDP DNS
在首次及恢復後均逾時。舊版與首候選的同一固定節點也有 UDP 逾時，但無法由此證明自動選舉
選的是相同節點，不能消除最終候選的驗收缺口。一般 key／ASN 多狀態、串流／倍率／預算等
產品層測試仍為 NOT_RUN；本機契約成功不覆寫這些狀態。產品整體結果為 PARTIAL。

### UDP 逾時歸因補充

後續已用同一直接上游 pin、MetaCubeX SDK、CA、目標及 build flags 建置零 Patch 對照；
僅版本字串標明診斷身分。兩個核心在同一 iStoreOS workspace 使用相同配置、真實訂閱及
節點定義，暫以 VM 系統 hosts 固定節點實際 IP，排除節點域名多 IP 的混淆；測後完整恢復。
固定 IP 是明列的診斷控制，沒有用來補寫升級或正式產品 PASS。

- 新的自動 Smart 流程已精確以來源 IP／port、目的 IP／port 關聯當次 controller connection。
  候選對 8.8.8.8:53 的逾時已識別到實際 SS leaf 及 WAN endpoint；同一輪首次 1.1.1.1 及
  正式 stop/start 後 1.1.1.1 均有回覆，不能寫成 Smart UDP 普遍不工作。
- 零 Patch 上游在同一 SS endpoint 也出現逾時，且繞過 Smart、直接選該節點仍會發生。
  同一 endpoint／目標在不同時間也有成功；另一個固定 endpoint 上，候選與上游的 Smart、
  直接成員及兩個 DNS 目標都能回覆。依序 A/B 的結果受時間／外部路徑狀態影響，不能把
  其中一次差異直接歸因核心。另有 VLESS 直選節點逾時在候選與零 Patch 上游均重現。
- 失敗 SS 案例的請求已捕獲於 guest WAN；以獨立的官方 go-shadowsocks2 實作驗證 AES-GCM，
  認證有效、內層 DNS 目的地址正確、內容 hash 與 LAN 請求一致；失敗時未捕獲對應 WAN 回包。
  成功對照的加密回包亦可獨立解開，內容與 LAN 回應一致。這排除這兩筆失敗的 SS 密文／DNS
  載荷錯誤假說，將下一個觀測邊界縮至 QEMU/slirp、host egress、WAN、節點及其回程。

結論是此類逾時不需要本地 Smart Patch 就能重現，尚無證據需要為此修改 Patch；也尚未證明
是上游程式缺陷。guest WAN 之後沒有 host／服務端捕獲，無法定位哪一跳丟失或未回覆。
最初兩筆產品失敗沒有保存當次 leaf／endpoint，現存 runtime log 與 collector 檔案亦無法還原；
不能把新對照的結果倒填為那兩筆的根因。原產品 FAIL／PARTIAL 保留，Patch stack 不變。

證據索引在 root `.runtime/stage-4/udp-attribution-001/summary.json`，包含零 Patch 建置、
共用傳輸 source object 比對、獨立 wire inspector 及原始輸出的 SHA；產品端詳細資料在
localClash `.runtime/istoreos-acceptance/20261201-smart-udp-attribution-001/report.md`。
原始 PCAP 及認證資料只留在測試 VM，host 只保存去識別摘要；候選核心、hosts、配置、訂閱、
rule mode、未固定 Smart 及正式 runtime／DNS 接管均已恢復。

原始與最後驗證保留於 root `.runtime/stage-4/run-001/`、`final-001/`、`final-002/`；
包括各 replay、工具／Go suite reports、build reports、完整命令 logs、來源 bundles 及 catalog。
首輪 Linux control 的空 CA 環境錯誤、跨 OS 共用 replay index 的失敗與後續新 replay 分開保留，
不當作 Smart production 缺陷。建置過程若維護輸入改變會失敗，不能讓新來源包搭配舊報告。
產品證據位於 localClash `.runtime/istoreos-acceptance/20261201-smart-maintenance-stage4/` 的
`report.md`／`report.json` 及逐場景 logs，測試 VM／workspace 保留供診斷。

CI-01 的首輪 [手動發布](https://github.com/qoli/mihomo-smart-maintenance/actions/runs/46694736566)
完成 gate／source 與 78 組建置，12 組 Go 1.20 目標皆在 Patch 0012 的
`context.AfterFunc` 呼叫編譯失敗，因此未 assemble 或發布。相容修正改用直接上游既有
`common/contextutils.AfterFunc`，保留新版標準函式及 Go 1.20 實作；新增握手取消、
GotConn 後串流及非阻塞釋放契約。嚴格雙重播、固定 Go 1.20 的 DoH 測試與 Linux／Windows
編譯、固定新版 SDK 的 focused／race 及基本建置均已通過，原始失敗與修正證據分別保留在
`.runtime/ci-release-001/`、`.runtime/ci-go120-fix-001/`。修正後的
[新 run](https://github.com/qoli/mihomo-smart-maintenance/actions/runs/46701689330)
以新來源身分重跑並通過全部 90 組建置、source、assemble、四架構容器與 publish，
[Release](https://github.com/qoli/mihomo-smart-maintenance/releases/tag/smart-0b8cbaa9f773)
公開 134 份資產；未混用首輪成功的 78 組產物。固定 GHCR tag 與 `alpha` 已核對匿名可讀、
四個平台及相同 digest。新 run 與公開資產證據保留在 `.runtime/ci-release-002/`。
產品 UDP 與其他產品缺口各自保留 pending／PARTIAL，
原 run 記錄當時狀態，不改寫歷史結果。
macOS 已對照的併發失敗按上游／環境基線追蹤；先前將其籠統混列為採用阻擋的摘要由此修正。
重新分類及原始對照的 hashes 見 `.runtime/stage-4/macos-baseline-review-001/report.json`；
舊 run 的失敗與摘要保持原樣，不覆寫成成功。

### 來源採用決定

依使用者確認，更新到直接上游 HEAD 的依賴判斷採用「Patch 責任與差分回歸」：
已在 Patch 責任外取得對照證據的問題，不單獨阻擋來源同步。責任包含共享依賴與交互行為，
不能只看被修改檔案，也不能把尚未歸因直接當成無關。適用規則見 [維護 SOP](MAINTENANCE.md#驗證與採用)。

本輪重新 fetch 直接上游，觀測 HEAD 與已驗證 pin 相同。將候選 lock／series／測試移至 root，
plan 的 source profile 改為 root，移除候選可執行輸入及重複 profile CI。歷史由 Git 與原 run 保留；
候選 `.runtime` 取證未刪除。移轉不修改 production Patch bytes 或測試斷言。
根目錄再次 verify、嚴格雙重播、契約／共享依賴／race／consumer 與基本建置的實際結果，
由 `.runtime/source-adoption-001/decision.json` 索引。相同 production／測試 tree 及固定 SDK
可沿用先前 Linux 完整 suite 的來源證據；新 manifest／recipe 的資產仍有自己的 SHA，
不冒稱已用舊 binary 的產品證據重新驗收。

這次採用提升來源 pin，不將 macOS 失敗、最初 UDP 失敗或產品 PARTIAL 改為 PASS，
也不代表完整 90 組 hosted 分發、rolling、安裝或公開發布完成。

## 已知需要決策或適配的地方

- 上游 `adoptUnwrapWinner()` 及 `recordSiteKey()` 的連線關閉已由候選處理；
  後續同步仍需檢查上游新增的清理路徑，普通 TLS 保留責任不能只存在成功路徑。
- 新版 target、Store、cache 及 LightGBM 已重構。不要覆蓋整份 `smart.go`；把必要 hook
  縮到成功勝者發佈、候選資格、錯誤分類、觀測／關閉責任的位置。
- 候選已依 M02 採用上游的一般 SmartTarget／ASN 與協定 scope，額外 ASN 別名已退役；
  等待鍵另隔離地址類型，影片範圍及站點換 key 的串流保護保留。上游自動地區封鎖仍未採用。
- 中途讀寫 error callback、first-write CloseOnce 與丟包增量視窗已沿用上游，相關部分沒有另存重複 Patch。
  後續仍需核對取消／期限分類及實際協定的 relay 快路徑。
- DoH hook 已保留上游 dial／TLS timeout，並將主／備援綁至原查詢期限；查詢取消的未採用握手
  由專屬旗標排除節點品質統計。正式出口及 HTTP/3 wire 仍待產品選測。
- `videoDegradations`／`udpNoResponses` 分離已經過實際 producer → localClash consumer 契約；
  影片實播與正式池重建仍不是本機 JSON／封包測試的覆蓋範圍。
- 根目錄的新分發入口已保留原矩陣與封裝政策，並補齊純手動的完整 Release／GHCR 流程。
  CI-01 的完整 hosted 執行及公開發布已由獨立新 run 驗證；產品驗收維持其實測範圍與 PARTIAL。

## 建議保留的長期規則

定期觀測直接上游，每次只推進一個完整 SHA；偵測、候選適配、採用及發布分開。
對上游等價實作優先退役 Patch，測試仍留在 root。只有實際同一責任才建立外層 adapter，
不為了消除 diff 另建第二套 Smart 引擎或複製全部上游 API。
不新增任意 patch 數量／行數限制，也不把未知錯誤變成 fallback。

目前在 main checkout 工作，origin 已設定；本輪沒有 commit、push、部署或變更公開分發入口。
