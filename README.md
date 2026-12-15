<div align="center">

# 🐧 Waddle

**Many agents. One team.**

在終端機切換 Pi 角色、串接多輪審查，或把工作帶進 Herdr。

[![Build](https://github.com/ytingchou/waddle/actions/workflows/build.yml/badge.svg)](https://github.com/ytingchou/waddle/actions/workflows/build.yml)
![Preview](https://img.shields.io/badge/preview-0.1.0-orange)
![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8)
![Platforms](https://img.shields.io/badge/x64-Windows%20%7C%20Linux-475569)

[主要功能](#features) · [快速開始](#start) · [內建角色](#bots) · [自訂 Bot](#custom) · [開發計畫](#roadmap)

</div>

用一行指令，讓架構師提出設計、Python 工程師細化 API，最後由審查者找出風險。

```sh
waddle team architect,python-engineer,code-reviewer "設計 FastAPI 工單服務，避免重複送出造成重複建單"
```

<a id="features"></a>
## 主要功能

| 功能 | 指令 | 用途 |
| --- | --- | --- |
| 環境檢查 | `waddle doctor` | 列出 Pi、Herdr、Git、SSH 和 Waddle 在 PATH 中的位置 |
| 角色目錄 | `waddle list` | 一次查看 12 個內建角色和個人 Bot |
| 檢視角色 | `waddle show architect` | 執行前先閱讀角色指令 |
| 互動對話 | `waddle chat assistant` | 沿用既有 Pi 模型設定，開啟互動式對話 |
| 單次問答 | `waddle run architect "比較兩種快取策略"` | 取得一次回答後離開 |
| 多角色接力 | `waddle team architect,code-reviewer "審查設計"` | 依指定順序交接，最多六輪 |
| Herdr 工作區 | `waddle open frontend-engineer` | 以目前目錄建立工作區，在新 pane 啟動 Pi 對話 |
| 自訂角色 | `waddle create coach "協助我練習技術面試"` | 用一份 Markdown 定義 Bot，可透過 Git 分享 |

> **接力如何運作？** 每一輪 Pi 都會收到原問題，從第二輪開始另附上一位角色回答的前 10,000 個字元。若後續角色需要遵守同一組限制，請放進原問題。每輪都會呼叫模型，請留意用量。

<a id="start"></a>
## 快速開始

從原始碼建置需要 Git 和 **Go 1.22+**。對話需要已設定好模型的 **Pi Coding Agent**，請先確認能用 `pi` 對話。只有 `open` 需要正在執行的 **Herdr**。

### Linux · Bash

```bash
git clone https://github.com/ytingchou/waddle.git
cd waddle
go build -o waddle .
export PATH="$PWD:$PATH"
waddle list
```

### Windows · PowerShell

```powershell
git clone https://github.com/ytingchou/waddle.git
Set-Location waddle
go build -o waddle.exe .
$env:Path = "$PWD;$env:Path"
waddle list
```

上述 PATH 設定只在目前終端機有效。要跨終端機使用，請將執行檔移至已加入 PATH 的目錄。切換到信任的專案目錄後試試以下指令。

```sh
waddle doctor
waddle show architect
waddle run architect "列出導入背景任務佇列前要確認的三個問題"
waddle chat assistant
```

<details>
<summary>免編譯安裝與內網 Git 分發</summary>

可從 [Actions](https://github.com/ytingchou/waddle/actions/workflows/build.yml) 成功的建置下載 waddle-amd64。解壓後將 bin/linux 或 bin/windows 加入 PATH。Linux 如缺少執行權限，執行 `chmod +x bin/linux/waddle`。

維護者也可在 Waddle build → Run workflow 選 main 並輸入版本號。成功後會建立包含兩平台執行檔和 SHA256SUMS 的 dist-v 標籤。先查看[現有標籤](https://github.com/ytingchou/waddle/tags)，再將下方範例換成實際版本。公司內網可改用已同步標籤的鏡像網址。

```sh
git clone --depth 1 --branch dist-v0.1.0 https://github.com/ytingchou/waddle.git
```

</details>

<a id="bots"></a>
## 內建角色

| Bot | 適合交給它的工作 |
| --- | --- |
| [assistant](bots/assistant.md) | 一般問答、解釋與舉例 |
| [architect](bots/architect.md) | 比較架構取捨、撰寫決策紀錄 |
| [uiux-designer](bots/uiux-designer.md) | 設計使用流程、響應式版面和無障礙互動 |
| [frontend-engineer](bots/frontend-engineer.md) | 規劃 React、Next.js 元件與瀏覽器測試 |
| [python-engineer](bots/python-engineer.md) | 設計 FastAPI、Flask 端點與 pytest 案例 |
| [java-engineer](bots/java-engineer.md) | 檢查 Spring Boot 交易邊界與 JUnit 測試 |
| [airflow-engineer](bots/airflow-engineer.md) | 檢查 DAG 排程、重試、回補及冪等性 |
| [jira-pm](bots/jira-pm.md) | 根據提供的 Jira Data Center 工單整理待辦、JQL 與驗收條件 |
| [weekly-reporter](bots/weekly-reporter.md) | 根據提供的 Pi、OpenCode 紀錄整理週報，區分實作與驗證成果 |
| [code-reviewer](bots/code-reviewer.md) | 依嚴重性列出 diff 中的問題與修正建議 |
| [verification-engineer](bots/verification-engineer.md) | 把需求轉成可重現的測試，標記未驗證項目 |
| [automation](bots/automation.md) | 草擬 cron、時區、重試和漏跑策略 |

<a id="custom"></a>
## 建立自己的 Bot

```sh
waddle create api-coach "用繁體中文審查 FastAPI 規格。先列出可能的錯誤回應，再提供 pytest 案例。"
waddle show api-coach
waddle chat api-coach
```

直接編輯家目錄下的 `.waddle/bots/api-coach.md`，下次啟動就會讀取新內容。ID 限 1–48 個字元，以小寫英文字母開頭，其餘可用小寫英文字母、數字與連字號。建立時會拒絕重名。

**分享給同事**　將審查過的角色 Markdown 提交到團隊 Git repo。同事執行一次 `waddle list` 建立目錄，將檔案複製到自己的 `.waddle/bots/`，再用 `waddle show api-coach` 確認內容。請勿提交憑證或私人對話。

## 權限與疑難排解

- `run` 和 `team` 會傳入 `--no-tools`。請直接提供分析所需的內容，避免在命令列放入敏感資料。
- `chat` 和 `open` 沿用 Pi 的互動權限。角色指令不提供安全隔離，請先檢查外部取得的 Markdown。
- Herdr 已開啟但沒有對話時，在新 pane 執行 `waddle doctor` 確認 PATH，再執行 `waddle chat frontend-engineer`。

<a id="roadmap"></a>
## 開發計畫

目前的 Preview 支援固定順序接力。以下功能尚未提供。

- [ ] Bot Group 自主派工、並行執行與任務復原
- [ ] SSH 跨 Windows / Linux VM 調度
- [ ] Jira Data Center API 與 Pi / OpenCode 歷史紀錄讀取
- [ ] 定時執行任務與週報
- [ ] 從 Git 安裝及更新角色

## 參與開發

內建角色放在 [bots/](bots/)，編譯時會嵌入執行檔。修改後請重新建置，並在提交 Pull Request 前執行以下檢查。

```sh
go test ./...
go vet ./...
```

Linux CLI 已測試，Windows 已交叉編譯，Pi 和 Herdr 的串接目前以替身測試。歡迎透過 [Issues](https://github.com/ytingchou/waddle/issues) 回報實機結果，請附作業系統、工具版本、重現步驟及移除敏感資訊後的輸出。
