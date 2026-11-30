# Alpha 遷移候選

此目錄是分階段的候選維護副本，目前包含第一階段 DT-01／SC-07，
以及第二階段 SC-01／02／03 的基礎整合。SC-02／03 與冷卻、完整 timing 的交界
仍待第三階段接線；不能替換目前正式核心或解讀為整體上游同步完成。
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
三份新增 Patch 分別承擔選舉／快取／競速、連線清理及根路徑探測，退出條件由 registry 擁有。

- 成功 leader 才發佈 winner。背景排名只產生候選；follower 使用合格舊 winner 或等待，
  leader 錯誤、等待取消及已移出 provider 的 winner 都保留明確失敗。
- 一般 winner 沿用 TCP／UDP 共用及非 CDN ASN 別名；影片 winner 分協定。
  進行中選舉另外分 TCP／UDP 與 IPv4／IPv6／domain，mapped IPv4、Host 優先及 Pure 語意保留。
  不採用新版依 ASN／service claim 重映射 SmartTarget 的策略，避免順便改變規則 target 的協調範圍。
- winner 身分、選定時間及 ASN 閒置期限保留；晚到的舊請求不能續期／清掉新選舉。
  非同步品質與出口探測不再無條件清除共用 pin；新請求照資格篩選決定是否重選。
- 倍率回升與到期重選沿用既有候選上限、倍率層及先發窗口。較低層開始後，高倍率撥號仍可完成；
  TCP 共用外層期限。UDP 在既有請求預算內為後續候選保留時間，association 成功即完成選舉。
- 競速取消、請求期限、嘗試期限及真正傳輸失敗分開。只有傳輸失敗寫入撥號失敗統計。
  實際探測入口保留 StatusTest 的 host 根路徑、403／405 可達及 503 異常語意，
  不安裝 robots.txt／HTTP 回應內容所驅動的地區封鎖策略。
- 成功換出口及站點 key 變化不關閉串流。一般 TCP/443 的品質清理保留既有傳輸；
  明確手動封鎖及非一般 TLS 的處置入口保留，影片／UDP 專用冷卻仍待第三階段。

測試保留原選舉、地址家族、快取身分及競速斷言，適配新版 Store 與測試初始化。
新增真正 HTTP CONNECT／tracker／逐塊 echo 驗證 A 串流跨過 B 換線及倍率回升後仍完整，
另驗證品質／key 清理、冷選舉多個等待者、晚到 follower 與實際 probe 入口。
UDP 新 winner 保留 TCP 串流的案例以受控 association 驗證成功路徑，尚不代表外部 UDP 封包驗收。

未修改 production code 的同版上游在串流及 probe 對照失敗，原始結果保存於
root `.runtime/stage-2/upstream-control.json` 及其 log；沒有修改斷言接受新封鎖語意。
完整 suite、重播及後續待辦見 [遷移計畫](../../Docs/MIGRATION.md#第二階段結果)。
