# Alpha 遷移候選

此目錄是分階段的候選維護副本，目前只包含 DT-01 與 SC-07。
其他 Smart 契約及分發尚未遷移；不能替換目前正式核心或解讀為整體上游同步完成。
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
python3 Scripts/maintain.py --root Candidates/alpha test --workspace .runtime/alpha-001 --suite full
```

`contract_scope` 會寫入 verify、重播及測試報告，包含已納入與尚未遷移的契約。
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
它們以原有兩份回歸為起點，增加上述案例；root 的歷史 10 份測試及 14 份 Patch 保持凍結。
後續階段在此候選演進 pin／Patch／scope／測試，不在歷史基準上堆疊。

原始失敗、修正後回歸及共享依賴結果保存於 root `.runtime/stage-1/`。
SC-07 的失敗對照只先抽出可注入 ticks 的測試入口，保留上游的 startup-error return；
它不是完全未修改的上游測試。DT-01 的失敗對照未修改 production code。
完整套件指目前 Go module 的 `go test ./...`；不包含獨立 `test/go.mod` 的 Docker 協定互通套件。

本輪兩次重播、focused、shared、race 與 `with_gvisor` 的 shared 套件通過。
完整一般套件在 `listener/inbound` 失敗；原版整包對照也有相同類型及重疊項目，尚未全數歸因。
結果與未執行範圍見 root [遷移紀錄](../../Docs/MIGRATION.md#第一階段結果)，
原始證據由 `.runtime/stage-1/` 擁有；這些局部結果不代表可採用完整 Smart 候選。
