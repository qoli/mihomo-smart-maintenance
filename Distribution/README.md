# 分發責任

狀態：[完整手動 CI](https://github.com/qoli/mihomo-smart-maintenance/actions/runs/46701689330)
已通過並[公開發布](https://github.com/qoli/mihomo-smart-maintenance/releases/tag/smart-0b8cbaa9f773)：
90 組建置、134 份資產與四架構 GHCR；固定 image tag 與 `alpha` 已核對可匿名拉取且 digest 相同。
產品驗收維持 Partial，分發成功不提升其結果。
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

`build` 和 `source` 在成功或失敗結束時移除本次已安裝的 Go SDK，保留
`tool.json`、封存檔、命令日誌與產物。`report.json` 的 `go_cache` 記錄使用的快取，
`go_sdk_removed` 記錄清理結果。清理失敗會留下 `go_sdk_cleanup_error` 和警告。
`executable_path` 是執行時的路徑；需要持續使用 SDK 時請使用獨立的 `tool` 指令。

分發的 Go 快取優先使用啟動環境的 `GOCACHE`，也可用 `go env -w GOCACHE=絕對路徑`
設定本機預設路徑。Runner 會用鎖定的 SDK 查詢快取路徑，再以 `GOENV=off` 和所選
分發配方執行建置及來源封裝。快取放在外接卷時，執行前先確認卷已掛載。

`source` 產出對應的 patched source、維護輸入、vendor 依賴、Go SDK source／notices；
`source.tar.gz`、`vendor.tar.gz`、`toolchain.tar.gz` 必須與 binary 同時提供。
`assemble` 會重新驗證每份資產與核心 archive 的 payload、來源／recipe 一致性，以及必要格式。
局部輸出明記 `selected-artifacts`；只有提供全部 matrix reports 及一份對應 source report，
`--complete` 才會產出 `complete-artifact-set`。報告、catalog、version.txt 及資產均納入 checksums。
它們是來源及 bytes 證據，不是簽章或產品驗收 PASS。

## CI 與發布邊界

三份 workflow 都只接受 `workflow_dispatch`，push、PR 或排程不會啟動 CI。
根目錄 `verify.yml` 使用鎖定 SDK，驗證唯一 root 的 Patch 契約與基本建置，並獨立記錄完整 suite。
`distribution.yml`（Release pinned Smart）先過 full／gVisor／race／consumer gates，
再執行整個矩陣及 source bundle、完整 assemble、四架構 OCI image，最後發布 GitHub Release 與 GHCR。
所有 job checkout 同一個 dispatch SHA，官方 Actions 固定至已核對的 commit；發布 job 才有
`contents: write`／`packages: write`。每個目標使用新輸出，首失敗保留。
產物上傳只選 binary archives／packages、reports、文字 logs、校驗與來源資產；不打包 SDK 工作目錄、
replay index、物件快取或測試環境中的訂閱、配置及 cache.db。

hosted run 與公開 Release 是本次完整分發的證據；首次 Go 1.20 相容失敗及修正見
[遷移紀錄](../Docs/MIGRATION.md)。`Upstream.lock.json` 的 scope／adoption 保留來源採用時的決定，
分發結果由確切 run、Release 與 catalog 擁有。本流程發布固定 tag 的新版本；
來源、產品驗收及正式路由器安裝仍各自記錄，
`complete-artifact-set` 不會將產品 PARTIAL 改為 PASS。發布說明帶出 lock 記錄的產品驗收狀態。

localClash 的 Smart 下載介面使用本倉庫的公開 Release 清單（包含 Alpha），選定版本後
從同一份 `catalog.json` 取得平台 archive、核心版本及 SHA。預設 x86_64 使用 `amd64-v1`，
MIPS 使用 softfloat；驗證 catalog、archive 與解壓後核心後才取代 managed binary。
固定重現可使用 `core download --flavor smart --target router --version <release-tag>`。
localClash Core 發版與正式路由器部署由產品專案處理。

## 手動發布

將已驗證的變更提交並推送後，在新倉庫的 Actions 選擇 **Release pinned Smart → Run workflow**：

- `release_tag`：新版本 tag；空白使用 `smart-<維護 commit 前 12 碼>`。已使用的 tag 不重綁。
- `prerelease`：預設 true，發布 Alpha prerelease 與 GHCR `alpha`；false 發布正式 Release 與 `latest`。
- `package_version`：可選的 native package semver；空白依已固定的來源產生。

也可明確執行：

```sh
gh workflow run distribution.yml --repo qoli/mihomo-smart-maintenance -f prerelease=true
```

這個手動工作會實際發布；不另設 push/tag 自動觸發。首次 GHCR package 的可見性由 GitHub
套件設定管理，公開下載前需核對實際可見性。

原 `qoli/mihomo-Alpha` 發布的 128 個資產類型都有保留：90 組 gzip／ZIP、14 DEB、14 RPM、
6 Pacman，以及 toolchain、vendor、version、checksums。固定來源比較清單在
`Tests/Fixtures/alpha-release-assets.json`，格式與平台由程式驗證。
新版本另附 patched `source.tar.gz`、含 target→archive／binary SHA 的 `catalog.json`、
`provenance.tar.gz`、`release.json`、`container.json` 與 `container-inputs.tar.gz`。
checksums 覆蓋所有發行資產，GitHub 上傳完成後再逐一核對遠端 digest／大小。

容器保留原四個平台：`linux/386`、`linux/amd64`、`linux/arm64`、`linux/arm/v7`。
核心分別取已校驗的 386、amd64-v1、arm64、armv7 產物，每個平台都執行核心 SHA、版本與
隔離 Smart config-test；保留 `/mihomo` entrypoint、設定 volume、CA／tzdata／iptables。
Alpine base index 由 `container.lock.json` 固定；三份 GeoData 在每次建置開始解析公開 Release
digest 後校驗，實際 bytes 與來源快照保存於 `container-inputs.tar.gz`，供同一次發布重現。
OS 套件實際版本保存在 image 的 `image-packages.txt`；不宣稱不同日期的 apk 安裝結果逐 byte 相同。

發布先建立 draft，上傳並驗證全部資產，確認不可變 GHCR image digest 後公開 Release，
最後更新 `alpha`／`latest` image channel。失敗後保留原報告與 draft，使用 Actions 的
**Re-run failed jobs** 沿用同一組成功產物；同 bytes 的 draft 可補完缺少的上傳。
若 Release 已公開，只允許核對完全相同的資產後補完 image channel，不改公開資產。
不同來源／recipe／bytes 應使用新 tag。

本機 Linux 驗證可使用 `test.Dockerfile`；base image digest 已固定，OS 套件安裝結果及實際
image ID 留在本輪 evidence。此容器不是 hosted CI，也不取代 iStoreOS／實際產品驗收。
上述完整命令涵蓋主 Go module；`test/go.mod` 的獨立 Docker 協定模組需另外驗證。
本輪後者在唯讀依賴編譯即失敗，尚未到 Docker 執行階段。

來源移至 root 前的候選資產仍綁定當時 manifest／recipe。程式 tree 相同可支持有界的來源測試
沿用；不能改標舊 binary 的版本、校驗或產品結果，冒充新 root 資產已完成相同驗收。
