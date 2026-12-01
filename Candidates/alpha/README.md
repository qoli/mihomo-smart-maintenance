# Alpha 遷移候選

此目錄是分階段的候選維護副本，已納入 DT-01 及 SC-01 至 SC-07 的本機來源契約，
包含第三階段的冷卻、timing 與 DoH 接線。分發、完整套件問題及產品驗收仍由第四階段處理；
目前是部分遷移候選，尚不能替換正式核心。
實際上游、候選範圍與 tree 由 [Upstream.lock.json](Upstream.lock.json) 擁有，
[series](Patches/Mihomo/series) 定義本候選的完整 Patch 集。

所有命令從維護專案 root 執行：

```sh
python3 Scripts/maintain.py --root Candidates/alpha verify
python3 Scripts/maintain.py --root Candidates/alpha fetch
python3 Scripts/maintain.py --root Candidates/alpha replay --output .runtime/alpha-001
python3 Scripts/maintain.py --root Candidates/alpha test --workspace .runtime/alpha-001 --suite focused
python3 Scripts/maintain.py --root Candidates/alpha test --workspace .runtime/alpha-001 --suite shared
python3 Scripts/maintain.py --root Candidates/alpha test --workspace .runtime/alpha-001 --suite race
python3 Scripts/maintain.py --root Candidates/alpha test --workspace .runtime/alpha-001 --suite shared-gvisor
python3 Scripts/maintain.py --root Candidates/alpha test --workspace .runtime/alpha-001 --suite consumer
python3 Scripts/maintain.py --root Candidates/alpha test --workspace .runtime/alpha-001 --suite full
```

`contract_scope` 會寫入 verify、重播及測試報告，包含納入、尚未遷移的契約及跨階段待接線項目。
included 表示本輪納入維護範圍；完成程度仍須看 `candidate_disposition`、pending integrations 與測試證據。
`distribution_reference: null` 明確表示此副本沒有分發政策，不繼承舊 workflow。
生成原始碼與證據放在 root `.runtime/`；此副本自己的物件快取放在被忽略的 `.runtime/`。

## 第一階段實作

- DT-01：在域名規則選路之後，對 TCP 撥號使用既有 `Metadata.Pure()`；不修改其語意。
  測試透過真實 loopback SOCKS handshake／echo 觀察 IPv4、IPv6 的實際目的地址。
  包含 DNSMapping、DNSHosts、缺少有效 IP、顯式域名與 Fake-IP，並檢查原規則 Host 保留。
- SC-07：啟動下載／驗證失敗後繼續原有 ticker 排程；保留錯誤，不增加重試時機或來源。
  以可控制 ticks 的 helper 測試短回應與無效模型。重試前核對舊檔案及實際模型預測仍為 1，
  有效更新後檔案及預測才改為 2。模型下載、驗證與 reload 仍使用上游實作。

測試由本候選的 `Tests/Contracts` 擁有，與候選 Patch 生命週期分離。
第一階段以原有兩份回歸為起點，增加上述案例；root 的歷史測試及 Patch 保持凍結。
後續階段在此候選演進 pin／Patch／scope／測試，不在歷史基準上堆疊。

原始失敗、修正後回歸及共享依賴結果保存於 root `.runtime/stage-1/`。
SC-07 的失敗對照只先抽出可注入 ticks 的測試入口，保留上游的 startup-error return；
它不是完全未修改的上游測試。DT-01 的失敗對照未修改 production code。
完整套件指目前 Go module 的 `go test ./...`；不包含獨立 `test/go.mod` 的 Docker 協定互通套件。

第一階段兩次重播、focused、shared、race 與 `with_gvisor` 的 shared 套件通過。
完整一般套件在 `listener/inbound` 失敗；原版整包對照也有相同類型及重疊項目，尚未全數歸因。
結果與未執行範圍見 root [遷移紀錄](../../Docs/MIGRATION.md#第一階段結果)，
原始證據由 `.runtime/stage-1/` 擁有；這些局部結果不代表可採用完整 Smart 候選。

## 第二階段基礎整合

以新版 Store、排名、metric wrapper 及 error callback 為基底，將選舉責任放在
`smart_choice.go`、`smart_selection.go`、`smart_dial.go`；沒有覆蓋整份舊 `smart.go`。
本階段起初以三份 Patch 承擔選舉／快取／競速、連線清理及根路徑探測；其後 0007 已按意圖
拆分，見下節。退出條件由 registry 擁有，當前完整集合以 series 為準。

- 成功 leader 才發佈 winner。背景排名只產生候選；follower 使用合格舊 winner 或等待，
  leader 錯誤、等待取消及已移出 provider 的 winner 都保留明確失敗。
- 一般 winner 現依 M02 沿用上游的 prefer-asn、服務規則／ASN／站點主 key 及 TCP／UDP scope，
  額外 ASN 別名與自有 CDN 表已退役；影片保留額外的 wildcard／協定隔離。
  進行中選舉另外分 TCP／UDP 與 IPv4／IPv6／domain，mapped IPv4、Host 優先及 Pure 語意保留。
  SmartTarget 重映射直接共用上游的規則規模、多網路與 service claim 判定。
- winner 身分、選定時間及閒置續期保留；晚到的舊請求不能續期／清掉新選舉。
  非同步品質與出口探測不再無條件清除 winner；新請求照資格篩選決定是否重選。
- 倍率回升與到期重選沿用既有候選上限、倍率層及先發窗口。較低層開始後，高倍率撥號仍可完成；
  TCP 共用外層期限。UDP 在既有請求預算內為後續候選保留時間，association 成功即完成選舉。
- 競速取消、請求期限、嘗試期限及真正傳輸失敗分開。只有傳輸失敗寫入撥號失敗統計。
  實際探測入口保留 StatusTest 的 host 根路徑、403／405 可達及 503 異常語意，
  不安裝 robots.txt／HTTP 回應內容所驅動的地區封鎖策略。
- 成功換出口及站點 key 變化不關閉串流。一般 TCP/443 的品質清理保留既有傳輸；
  明確手動封鎖及非一般 TLS 的處置入口保留；第三階段接回影片／UDP 專用冷卻。

測試保留原選舉、地址家族、快取身分及競速斷言，適配新版 Store 與測試初始化。
新增真正 HTTP CONNECT／tracker／逐塊 echo 驗證 A 串流跨過 B 換線及倍率回升後仍完整，
另驗證品質／key 清理、冷選舉多個等待者、晚到 follower 與實際 probe 入口。
UDP 新 winner 保留 TCP 串流的案例以受控 association 驗證成功路徑，尚不代表外部 UDP 封包驗收。

未修改 production code 的同版上游在串流及 probe 對照失敗，原始結果保存於
root `.runtime/stage-2/upstream-control.json` 及其 log；沒有修改斷言接受新封鎖語意。
完整 suite、重播及後續待辦見 [遷移計畫](../../Docs/MIGRATION.md#第二階段結果)。

## 0007 按意圖拆分

原來的大型 0007 已拆成成功選舉核心、舊 winner 範圍、原請求預算、倍率回升、UDP 能力、
進行中協定隔離、地址家族隔離七份。候選現有 14 份 Patch；檔名編號不代表套用順序。
原始任務、可替換實作與退出條件見 [意圖索引](../../Docs/PATCH_INTENTS.md)，
拆分依賴與證據見 [拆分紀錄](../../Docs/PATCH_SPLIT_0007.md)。

拆分當時只改變維護單位；該輪兩次重播的 production／完整測試 tree 與拆分前相同，
pin、lock、overlay 及原來 0008 至 0012 的 bytes 保留。七個意圖各有同名 suite，
可沿用上面的 `test --workspace ... --suite ...` 入口；suite 名稱由 registry／commands 擁有。

其後使用者依 [M02](../../Docs/PATCH_INTENT_SOURCES.md#m02) 同意一般 key／ASN 跟隨上游，
現已正式採用。0013 改為 49 行的影片範圍補丁，0015／0010 只重生上下文；20 份 overlay
包含新的政策／CONNECT／串流回歸，舊的一般共用與 ASN 別名契約已按決定替換。
比較、實作及驗證範圍見 [0013 審查](../../Docs/PATCH_REVIEW.md#a13-upstream-review)。
來源 tree 已隨這項政策變更更新；上游 pin 與 root 歷史基準保持不變。

## 第三階段整合

三份新增 Patch 分別擁有持續監測／冷卻、timing 與同筆 DoH 備援。
沿用上游的中途 error callbacks、first-write 的 CloseOnce、TCP 丟包增量視窗及 raw relay 排除，
沒有複製 `common/callback`／`common/net`；新增責任留在 Smart、DNS 與 tracker 的必要 hook。

- SC-04 沿用原採樣／門檻，以 tracker 差分辨識連續慢速影片及 UDP/443 零回包。
  一般低吞吐 TCP 保留、無回包 TCP 僅警告；影片只關閉確認的 tracker。
  UDP 否決按 node＋wildcard＋UDP 隔離，保留已交付通道、TCP winner／host-failure 及遲來回包。
  冷卻資格套用到全部候選分支、follower、撥號前後、winner 寫入／續期；交付前失效先完成 flight，
  再於原 context 重選，終止錯誤保留冷卻與取消／期限的原因。
- SC-05 在現有 hooks 補 trace／tracker 關聯及獨立的 proxy-connect、stream-ready、write-to-read。
  缺少 first-write 保持 `unobserved`，重複寫入不移動起點。測試涵蓋實際 callback log、
  真實 TCP 解包，以及原 first-read latency／中途錯誤觀測的共享回歸。
- SC-06 只在自動 Smart 或 selector 鏈上的 HTTPS TCP 查詢啟用一次備援，沿用原查詢後半預算。
  有效 DNS 回覆才可採用；client／選路仍相同才可提升新 client。舊 HTTP/2 的其他活動請求可繼續。
  保留上游 dial timeout；查詢取消只清理尚未被 GotConn 採用的握手，該關閉不計節點失敗或假成功。
  主／備援在啟動 goroutine 前各自複製訊息，避免逾時還原 DNS ID 與背景打包競爭。

DoH 契約使用 50 個實際 loopback HTTP 代理成員及 TLS DNS 端點，涵蓋冷／快取 TLS、
重用 HTTP/1.1／2、selector、原路較慢仍可成功、兩路靜默、固定成員、並行舊請求、
回覆前切換 selector／固定成員、CONNECT 靜默與主動取消。沒有以 HTTP/3 wire 測試或正式出口驗收替代。

`consumer` suite 從實際 Smart serializer 產生 JSON，交給固定版本 localClash 的
`smartVideoDegradations`，核對有效冷卻、上一輪後的新影片證據及 UDP 專屬否決的分離。
reference SHA 與命令只由 `Tests/commands.json` 定義。測試 fixture／runner 以
`kind: fixture` 注入 `testdata/` 並納入 manifest，不屬於 Mihomo production package。
預設取得固定 GitHub commit；明確離線匯入可使用：

```sh
MIHOMO_LOCALCLASH_SOURCE=/absolute/path/to/localClash \
  python3 Scripts/maintain.py --root Candidates/alpha test --workspace .runtime/alpha-001 --suite consumer
```

既有 localClash checkout 只提供 Git 物件，實際消費測試在新 archive 進行。
網路／匯入失敗會保留原因並終止；不變更來源或改用替代 fixture。
結果與原始失敗見 [第三階段結果](../../Docs/MIGRATION.md#第三階段結果)。
