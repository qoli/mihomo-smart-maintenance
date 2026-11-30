# 分發責任

`legacy-build.yml` 是從 lock 所列的舊 fork reference commit 原樣保存的政策輸入，
不是目前啟用的 workflow。它保留 CI-01 的來源供後續遷移，不應直接複製回 `.github/workflows`。

目前 `test --suite build` 只建置 host binary，內嵌上游 SHA 與 manifest hash，
並保存版本輸出及 executable SHA-256。它沒有完成跨平台包裝、UPX、rolling、Docker 或發布。

未來分發由此 root 擁有：pin + series + manifest + build plan + toolchain 決定來源。
版本與資產需能回查相同 source tree，不能只使用此 root 的 Git 短 SHA 冒充上游來源。
binary 必須附 GPL 對應原始碼及可重建輸入；公開發布與切換現有 localClash 來源另行執行。
