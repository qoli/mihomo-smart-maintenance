# 分發責任

狀態：Partial。此根目錄已擁有建置／封裝入口；完整矩陣與產品採用仍分別需要證據。
`plan.json` 選擇 root 這個唯一活躍來源；來源 pin 已採用，不代表完整分發或產品驗收已通過。

## 輸入與產物

`plan.json` 擁有平台矩陣、Go family、build tags、UPX 適用平台與 CA 政策。
`tools.lock.json` 鎖定 MetaCubeX Go、LoongArch ABI1 Go、Android NDK、nFPM 及 UPX 的下載 bytes。
下載失敗或 SHA 不符即失敗；不使用系統 Go／UPX 代替。只快取已驗證的原始 archive，
每次重新解壓至新目錄，不信任上次解壓後可變的 SDK。工具更新要明確修改 lock 及重新驗證。

來源仍由所選 profile 的 pin、series、manifest 及兩次重播擁有；分發 recipe hash 另綁定根目錄
runner、plan、tool lock 與 CA。報告分別保存 production tree、含測試的 source tree，以及
注入已鎖定 CA 後的 build source tree。建置不把 replay 目錄中的額外檔案帶入核心。

`legacy-build.yml` 保存原政策 bytes，不是可執行 workflow。其 90 組目標與 DEB／RPM／Pacman、
ZIP／gzip、Go 1.20 至 1.26、LoongArch ABI1／ABI2、Android NDK 範圍已轉入 plan。
UPX 只用於原有兩項 Linux 目標，必須執行壓縮前後版本、隔離 Smart config-test、UPX `-t`，
並核對 gzip 中的實際核心。原本標記 test 的 Linux 目標現在執行一般與 `with_gvisor` 全套件，
不沿用舊 workflow 的 concurrent／interop 跳過旗標。上游因工具版本／平台自行 skip 的案例
仍要由原始 Go 輸出辨識；「完整命令成功」不表示所有平台的每個案例都執行過。

舊流程的即時 `apt` CA 複製不是可重現輸入；目前上游來源的 CA 檔為空，因此保留內嵌 CA 責任，
改為 [curl 轉換的 Mozilla CA](https://curl.se/docs/caextract.html) 固定公開快照。
日期、來源、SHA 與 MPL-2.0 notice 由 `ca/source.json` 擁有，完整 notice 保留於 PEM。
更新 CA 也是可審查的分發變更。

Go binary 使用固定 upstream commit time、trimpath、空 build ID；版本識別上游 SHA 與 source manifest。
native package 版本預設由同一來源時間及識別組成，可明確指定 semver；整套資產必須使用同一版本。
系統 Go 環境選項不能覆蓋目標／recipe。ZIP／gzip／source tar 的排序、mode、uid／gid 與時間固定。
nFPM 取代建置時未鎖版的 Ruby FPM，保留配置、systemd units 與 GPL license 的原安裝路徑，
不附自動啟動腳本。每個 native package 都用 libarchive 解包比對五項 payload，未執行套件安裝。

## 本機操作

分發需要 Python 3.12+、Git；native package 驗證另需 `bsdtar`（macOS 可用系統 tar，Linux 安裝
`libarchive-tools`）。Android 及選定 full-suite 目標須 Linux amd64；UPX 目標須 Linux 並能透過
native 或 QEMU 執行核心。缺少對應執行環境會明確失敗，不省略 gate。

```sh
python3 Scripts/distribute.py verify
python3 Scripts/distribute.py matrix
python3 Scripts/maintain.py fetch
python3 Scripts/maintain.py replay --output .runtime/source-001
python3 Scripts/distribute.py build --workspace .runtime/source-001 --target host --output .runtime/host-001
python3 Scripts/distribute.py build --workspace .runtime/source-001 --target linux-amd64-compatible --output .runtime/router-001
python3 Scripts/distribute.py source --workspace .runtime/source-001 --output .runtime/gpl-001
python3 Scripts/distribute.py assemble --report .runtime/host-001/report.json --report .runtime/router-001/report.json --report .runtime/gpl-001/report.json --output .runtime/selected-001
```

`build` 預設使用 plan 選定的 root 來源，`maintain.py test --suite build` 也接到此入口。
`host` 在 Linux amd64 選最低指令集的 compatible
目標；其他平台依 matrix 的對應名稱。`tool --output NEW_DIR` 可安裝鎖定 SDK，回傳其絕對路徑，
供 suite 將 SDK 的 `bin` 放在 PATH 首位。測試與 build 報告分別保存實際工具版本。

`source` 產出對應的 patched source、維護輸入、vendor 依賴、Go SDK source／notices；
`source.tar.gz`、`vendor.tar.gz`、`toolchain.tar.gz` 必須與 binary 同時提供。
`assemble` 會重新驗證每份資產與核心 archive 的 payload、來源／recipe 一致性，以及必要格式。
局部輸出明記 `selected-artifacts`；只有提供全部 matrix reports 及一份對應 source report，
`--complete` 才會產出 `complete-artifact-set`。報告、catalog、version.txt 及資產均納入 checksums。
它們是來源及 bytes 證據，不是簽章或產品驗收 PASS。

## CI 與發布邊界

根目錄 `verify.yml` 使用鎖定 SDK，驗證唯一 root 的 Patch 契約與基本建置，並獨立記錄完整 suite。
`distribution.yml` 為手動、唯讀權限的完整分發工作：先過 full／gVisor／race／consumer gates，
再執行整個矩陣及 source bundle，最後要求完整 assemble。每個目標使用新輸出，首失敗保留。
產物上傳只選 binary archives／packages、reports、文字 logs、校驗與來源資產；不打包 SDK 工作目錄、
replay index、物件快取或測試環境中的訂閱、配置及 cache.db。

目前只準備 GitHub Actions artifacts。未執行 hosted run、Docker image 發布、穩定版本或 rolling
release，也未改動 `Prerelease-Alpha` 標籤。將來發布應先驗證完整 catalog／checksums 與相同
binary 的產品證據，備妥 immutable release 及來源，再明確授權公開及更新 rolling 入口；
不能因 `complete-artifact-set` 就移動標籤或切換 localClash 的來源。舊公開分發入口仍由舊專案擁有。

本機 Linux 驗證可使用 `test.Dockerfile`；base image digest 已固定，OS 套件安裝結果及實際
image ID 留在本輪 evidence。此容器不是 hosted CI，也不取代 iStoreOS／實際產品驗收。
上述完整命令涵蓋主 Go module；`test/go.mod` 的獨立 Docker 協定模組需另外驗證。
本輪後者在唯讀依賴編譯即失敗，尚未到 Docker 執行階段。

來源移至 root 前的候選資產仍綁定當時 manifest／recipe。程式 tree 相同可支持有界的來源測試
沿用；不能改標舊 binary 的版本、校驗或產品結果，冒充新 root 資產已完成相同驗收。
