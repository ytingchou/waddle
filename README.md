<div align="center">

# 🐧 Waddle

**Many agents. One team.**

用 Pi 組成開發團隊，在瀏覽器指派任務、查看進度，透過 Herdr 接手獨立工作區。

[![Build](https://github.com/ytingchou/waddle/actions/workflows/build.yml/badge.svg)](https://github.com/ytingchou/waddle/actions/workflows/build.yml)
![Preview](https://img.shields.io/badge/preview-0.7.0-orange)
![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8)
![Platforms](https://img.shields.io/badge/x64-Windows%20%7C%20Linux-475569)

[主要功能](#features) · [快速開始](#start) · [內建角色](#bots) · [自訂 Bot](#custom) · [開發計畫](#roadmap)

</div>

**v0.7.0 Preview** · [版本紀錄](CHANGELOG.md) · [任務與協作指南](GUIDE.md)

**本版新增** · [共用 MCP 工具](#mcp) · 截圖貼上 · 多檔拖放 · PDF 與 Office 文字擷取

## 第一次使用，從這裡開始

從成功的 [Actions 建置](https://github.com/ytingchou/waddle/actions/workflows/build.yml) 下載 **WaddleChat-Portable-x64**，解壓外層後將對應系統的壓縮檔分享給同事。個人設定不包含在壓縮檔中。

| 系統 | 檔案 | 解壓後開啟 |
| --- | --- | --- |
| Windows 10 / 11 x64 | WaddleChat-Windows-x64.zip | 雙擊 WaddleChat.exe |
| Linux 桌面 x64 | WaddleChat-Linux-x64.tar.gz | 雙擊 WaddleChat，選「執行」 |

兩版都不需要安裝 Go、Herdr 或背景 Worker。Linux 需有圖形桌面、預設瀏覽器與 xdg-open 或 gio。若檔案管理員不允許直接啟動，請在解壓目錄執行 `sh Install-Menu.sh`，再從應用程式選單開啟 Waddle Chat。免 sudo。純 SSH 主機請使用 CLI，網頁僅在本機開放。

1. **先看示範**　點右上角「快速上手」，選「整理會議」「寫週報」或「檢查程式」，不用 Pi 也可預覽預寫的回答。
2. **試問第一題**　點「帶入範例」，修改內容後按「送出」。可沿用 Pi，或先依下方說明直連公司模型。
3. **建立自己的 Bot**　點「建立我的 Bot」，選會議助理、英文潤稿或技術教練，再按「建立並開始聊天」。

已設定 Pi 的同事可直接點「沿用本機 Pi，開始聊天」。Waddle 在自己的工作目錄呼叫 PATH 中的 pi，由 Pi 決定 provider、登入與預設模型。指定模型的 Bot 仍沿用角色設定。切換回 Pi 時點「模型」→「切回本機 Pi」。

若想改用 LiteLLM，點「設定 LiteLLM 連線」或上方「模型」→「設定 LiteLLM 直連」，填入 IT 提供的 HTTPS API 根網址（如 https://ai.example.com/v1）與個人 API Key。點「取得模型清單」選擇模型，或手動輸入代號。按「測試並使用」會送出一次 Ping，可能計費。成功後即可聊天，不需 Pi。切換連線會清空對話，保留草稿。金鑰僅保留在本機服務記憶體，關閉分頁不等於登出。用完請點「模型」→「中斷直連」或「切回本機 Pi」。重啟需重填。

右上角「快速上手」隨時可重看。[一頁操作說明](QUICKSTART.txt)

### 從原始碼安裝

**Windows**　首次安裝請在下載或 clone 的專案資料夾雙擊 `Install-Waddle.cmd`。完成後雙擊桌面的 **Waddle**，即可在預設瀏覽器聊天。安裝時會顯示命令視窗，日常開啟免輸入指令。

**Linux 桌面**　完成下方 setup.sh 後，在應用程式選單點 Waddle。也可以執行 `waddle web`。網頁只接受本機連線，請在有圖形桌面的那台機器啟動。

首次安裝需要 Go 1.25+、可取得的 Go 模組及能正常對話的 Pi。若公司限制腳本執行，請由 IT 協助。

- 選擇「通用助理」即可直接提問，或點「建立我的 Bot」輸入一句中文職責。
- 中文選字時 Enter 不送出。桌機 Shift + Enter 換行，觸控裝置按「送出」。
- 可複製回答、停止生成、新開對話。切換角色會保留各自的對話和草稿，重新整理頁面就會清除。
- 網頁聊天不執行工具。背景問答可在網頁派工，程式修改授權仍由終端機控制台處理。[使用及隱私說明](GUIDE.md)

## 工作中心與背景派工

1. 首頁按「派工」，或在聊天輸入問題後按「背景派工」。選 1 至 6 位不同角色。只帶入草稿，不自動附加舊對話。工作需要已登入的本機 Pi，不能使用分頁裡的 LiteLLM 金鑰。
2. 選「立即執行」、指定一次、每天或每週。背景服務啟動會處理所有已排隊任務，包含先前核准的程式工作。關閉分頁不會停止服務。升級前請先停掉舊版服務，重新開機後從「工作中心」啟動服務。
3. 每位成員依序交接，最後一位彙整。每輪保留最多 12,000 字元，下一位能看到最近約 20,000 字元的討論。模型以 [ASK_USER] 開頭時，工作停在「等你回覆」，最多三次。這不是外部操作的授權機制。
4. 到「待處理」回覆、取消或從檢查點續跑。完成後在「全部工作」選「接續提問」、「指定成員追問」或「從成果學習」。模型產生的學習草稿需手動確認才會加入偏好。
5. 排程依執行主機的本地時間。停機錯過多次只補一次，前次仍排隊、執行或等回覆時不重複派工。暫停或刪除排程不取消已送出的工作。可在「工作中心」停止服務，執行中的工作會被中斷。

背景派工使用 Pi 文字模式，不直接查詢 Jira、讀取工作日誌或修改檔案。工作與討論會以明文留在本機資料庫；每個參與者都能讀到前面成員的結果。不要把私人資訊放入共享討論。每次續跑可能重新呼叫未完成的角色並消耗額度。

## Web 首頁與瓦豆

- 在首頁輸入 Waddle 問題，先比對本機常見問答。點「詢問模型」才會將問題、最近三次追問與隨附使用文件交給目前模型。瓦豆看不到電腦或實際錯誤，請移除金鑰與個資後再描述問題。
- 選擇角色，按「收藏」放到首頁。「教 Bot」會將你確認的偏好套用到該角色今後的 Web 問答和背景派工，清空再儲存即可移除。偏好不進入分享檔，切換模型後仍會套用。
- 在聊天框貼上截圖、拖放檔案或按「＋ 附件」。每次最多 6 件，單檔 10 MiB。圖片需視覺模型，轉換後合計最多 12 MiB。UTF-8 文字、PDF、DOCX、XLSX、PPTX 擷取文字共限 60,000 字元，不含 OCR。附件會傳給本輪模型，接力時也傳給下一位。背景派工不支援附件。
- 左側「MCP 工具」連線一次，內建、自訂及市集 Bot 共用。試著問「用 reports 查今天的銷售，按產品摘要」。檢查工具、目的地與參數，按「核准並執行一次」，檢查結果後帶入草稿送出。背景工作在工作中心等待核准。
- 「儲存」會將完整對話以未加密方式寫入本機 ~/.waddle/tasks.db。從「已存對話」搜尋、接續或刪除。每次儲存都是獨立副本，只列最新 100 筆符合資料。未儲存內容重新整理後消失。
- 「待處理」列出最近 100 筆待辦與進行中工作，可拒絕、取消排隊或接受已檢查的成果。畫面僅顯示摘要，完整檢查與程式修改授權請使用 CLI。

## 外部 Coding Agent

從左側「外部 Agent 技能」下載 SKILL.md，或使用隨附的 skills/waddle/SKILL.md。把解壓後的 bin 加到 PATH，將 waddle 技能資料夾放到外部 Agent 的技能目錄，再重新載入技能。先要求 Agent 執行 waddle version、waddle doctor、waddle list，確認可用後才委派。CLI 模型呼叫需要本機 Pi，無法沿用 Web 的暫時 LiteLLM 金鑰。

[外部 Agent 使用規範](skills/waddle/SKILL.md)

### 終端機版快捷鍵

| 在首頁按 | 你可以做什麼 |
| --- | --- |
| **c** | 直接和 Pi 問答，退出 Pi 後回到 Waddle |
| **b** | 寫一句「幫我把會議紀錄整理成決議、負責人和期限」，按 Enter，再按 c |
| **+** | 挑現成角色，按 c 聊天。需要背景工作時按 Enter，或用 Tab 切換團隊與程式任務 |

前兩種用法不需要管理 Worker 或啟動背景服務。直接聊天使用 Pi 的 `--no-tools` 模式，沿用模型設定。若要修改專案，請選擇「修改程式」並檢查授權範圍。

用一行指令，讓架構師提出設計、Python 工程師細化 API，最後由審查者找出風險。

```sh
waddle team architect,python-engineer,code-reviewer "設計 FastAPI 工單服務，避免重複送出造成重複建單"
```

<a id="features"></a>
## 主要功能

| 功能 | 指令 | 用途 |
| --- | --- | --- |
| 任務控制台 | `waddle` | 按 + 新增任務、i 查看待決事項、Enter 檢查詳情 |
| 建立 Bot | `waddle wizard` | 設定角色、模型、思考強度，支援私人記憶與 Markdown Skills |
| Git 分享 | `waddle install URL ID` | 從信任的 Git repo 安裝角色 |
| 背景服務 | `waddle start` | SQLite 持久佇列，最多三筆工作並行 |
| 群組交接 | `waddle group engineering "規劃搜尋 API"` | 依回答末行的 @ 提及動態交接 |
| 程式開發 | `waddle code python-engineer "增加邊界測試"` | 人工核准、獨立 Worktree、兩輪靜態審查 |
| 活動紀錄 | `waddle task 1` | 顯示 Pi 事件、測試紀錄和工作目錄 |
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

從原始碼建置需要 Git 和 **Go 1.25+**。終端機對話需要已設定好模型的 **Pi Coding Agent**，請先確認能用 `pi` 對話。只有 `open` 和 `workspace` 需要正在執行的 **Herdr**。首次建置需能取得 Go modules，內網可使用公司 Go proxy 或已備妥的快取。

### Linux · Bash

```bash
git clone https://github.com/ytingchou/waddle.git
cd waddle
sh setup.sh
export PATH="$HOME/.waddle/bin:$PATH"
waddle
```

### Windows · PowerShell

```powershell
git clone https://github.com/ytingchou/waddle.git
Set-Location waddle
.\setup.ps1
waddle
```

上述 PATH 設定只在目前終端機有效。要跨終端機使用，可將家目錄下的 .waddle/bin 加入個人 PATH。安裝腳本不會永久修改 PATH。切換到信任的專案目錄後試試以下指令。

```sh
waddle doctor
waddle show architect
waddle run architect "列出導入背景任務佇列前要確認的三個問題"
waddle chat assistant
```

<details>
<summary>免編譯安裝與內網 Git 分發</summary>

可從 [Actions](https://github.com/ytingchou/waddle/actions/workflows/build.yml) 成功的建置下載 waddle-amd64。解壓後將 bin/linux 或 bin/windows 加入 PATH。Linux 如缺少執行權限，執行 `chmod +x bin/linux/waddle`。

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

首頁按 **b** 只需寫職責。若要自行指定英文 ID、模型和思考強度，可以執行 `waddle wizard`。以下為手動指定 ID 的範例。

```sh
waddle create api-coach "用繁體中文審查 FastAPI 規格。先列出可能的錯誤回應，再提供 pytest 案例。"
waddle show api-coach
waddle chat api-coach
```

直接編輯家目錄下的 `.waddle/bots/api-coach/SOUL.md`，下次啟動就會讀取新內容。ID 限 1–48 個字元，以小寫英文字母開頭，其餘可用小寫英文字母、數字與連字號。建立時會拒絕重名。

## 團隊 Bot 市集

左側點「團隊 Bot 市集」，可搜尋作者、用途或名稱。展開「檢查指令與版本」，讀完指令再按「安裝 Bot」。安裝不會執行指令。啟動或重新整理時會檢查更新，選擇舊版本可回復。更新只替換指令，保留本機模型與私人筆記。

預設有三個離線範例。點「設定團隊來源」，貼上 Git 的 HTTPS 原始檔網址或本機 Git 副本中 team-bots.json 的完整路徑，按「讀取並記住」。本機檔案模式不會自動 pull。請固定來源路徑，更換來源會建立另一組角色。

私有 Azure Repos 與 GitLab（含自架站台）

1. 維護者將 team-bots.json 放在 Git 儲存庫根目錄。建議使用專用小型庫並提供唯讀權限。
2. 桌面需有 Git。先在同一使用者帳戶完成 HTTPS 憑證管理員登入，或確認 SSH 主機與金鑰可用。無需將 PAT、密碼或私鑰交給 Waddle。
3. 開啟「團隊 Bot 市集」→「設定團隊來源」→「私有 Azure Repos / GitLab」。貼上可信的 Clone 網址，選填分支，點「讀取並記住」。例如 https://dev.azure.com/org/project/_git/bots 或 git@gitlab.example.com:team/bots.git。不要在網址內加入憑證。
4. 啟動、開啟市集、重新整理及套用版本時，Git 會抓取指定分支最新一層快照，可能包含其他檔案。讀出目錄後清除暫存，不 checkout、不 push。若同步失敗，同一分頁可預覽上次目錄，不能安裝或更新。已安裝的角色可繼續使用。無法登入時可改用已同步的本機副本。

IT 可設定 WADDLE_MARKET 為 git+https://dev.azure.com/org/project/_git/bots#main 或 git+git@gitlab.example.com:team/bots.git#main，略去 #main 使用預設分支。

### 維護團隊目錄

複製 [team-bots.json](team-bots.json) 到團隊 Git Repo。將已審查的分享檔中 prompt 值放入 versions，補上用途、作者及範例，以 Pull Request 審查。每個 Bot 固定使用同一個英文小寫 id，版本號不可重複，最新版本置頂，保留舊版供回復。請勿提交私人資料、金鑰或工作紀錄。整份目錄上限 2 MiB、200 個角色，每版指令上限 64 KiB。可用 WADDLE_MARKET 指定初始來源，個人設定優先。HTTPS 原始檔模式不附帶登入資訊、不接受重新導向。市集只讀，不傳送對話或本機安裝清單。

## 分享與更新 Bot

1. 選好角色，按「分享目前 Bot」。逐行檢查指令，刪除或改寫遮罩及公司機密，勾選確認後複製分享碼或下載 waddle-bot.json。
2. 同事點「匯入 Bot」，貼上分享碼或選檔。先讀完指令，確認來源可信，再按「建立副本」。匯入不會執行指令。
3. 想沿用自己的 Bot，改選「更新」並比對新舊內容。確認後只替換 SOUL.md，保留模型及 MEMORY.md，舊版放在同一角色資料夾內的 .previous-*.bak。更新會清空本頁該角色的對話。內建、單檔及有獨立技能的角色只能另建副本。

分享碼是可讀的 JSON，僅含格式與角色指令。技能會合併成文字。私人筆記、聊天、帳戶設定和模型不會打包，收件人使用自己的模型。常見金鑰、網址、信箱等會遮罩，仍須自行檢查人名、帳密和商業機密。請勿分享整個角色資料夾。此過濾只適用網頁分享，CLI 匯出須另外人工審查。

**透過 Git 分享給同事**　先建立團隊 repo 的 bots 目錄，執行 `waddle export api-coach bots/api-coach`，審查後用 Git 提交。匯出會排除 MEMORY.md。舊版家目錄中的單檔角色仍可讀取。

## 權限與疑難排解

- `run` 和 `team` 會傳入 `--no-tools`。請直接提供分析所需的內容，避免在命令列放入敏感資料。
- `chat` 和 `open` 沿用 Pi 的互動權限。角色指令不提供安全隔離，請先檢查外部取得的 Markdown。
- Herdr 已開啟但沒有對話時，在新 pane 執行 `waddle doctor` 確認 PATH，再執行 `waddle chat frontend-engineer`。

<a id="roadmap"></a>
## 開發計畫

以下為尚未提供的延伸功能。

- [ ] 群組內動態平行分支、崩潰後自動接續
- [ ] SSH 跨 Windows / Linux VM 調度
- [ ] Jira Data Center API 與 Pi / OpenCode 歷史紀錄讀取
- [x] 單次、每日及每週背景文字派工
- [ ] Git 角色版本鎖定、更新與回滾

## 參與開發

內建角色放在 [bots/](bots/)，編譯時會嵌入執行檔。修改後請重新建置，並在提交 Pull Request 前執行以下檢查。

```sh
go test ./...
go vet ./...
```

Linux 測試涵蓋 SQLite 競態、工作區隔離、群組交接與角色匯出。Pi 1.10.0 已搭配本機模擬模型端點測試事件回傳。Windows 僅交叉編譯，Herdr 仍待實機驗證。歡迎透過 [Issues](https://github.com/ytingchou/waddle/issues) 提供去識別化的重現步驟。

<a id="mcp"></a>
## 讓所有 Web Bot 共用 MCP

1. 打開左側「MCP 工具」。新增 Streamable HTTP 服務，例如名稱填 `reports`，網址填公司提供的完整 HTTPS 端點。只有本機可用 HTTP。若需要 Bearer token，先在啟動 Waddle 的環境設定 `WADDLE_MCP_REPORTS`，重啟後在介面只填變數名稱。
2. 按「連線並啟用」，查看工具清單。若要用本機 stdio，先在使用者主目錄的 `.waddle/mcp.json` 建立以下設定，再從介面選取。請替換為可信任程式的絕對路徑，Windows 可用 `C:/Tools/reports.exe`。

```json
{"mcpServers":{"reports":{"command":"/opt/tools/reports","args":["--stdio"]}}}
```

3. 在任一 Bot 提問，例如「用 reports 查今天的銷售」。模型可用文字提出工具請求。若模型沒有提出請求，可直接從工具清單手動填入 JSON 參數。每次核准只執行一次。寫入操作若逾時請先查證結果，避免重複寫入。變更服務定義後請重新連線。
4. 工具描述及參數格式會傳給模型，目錄過長時只提示部分工具。結果只取文字或結構化資料，最多 10,000 字元。確認內容再交給模型或工作團隊。背景排程也需要人工核准。首頁瓦豆提供操作說明，純 CLI 不會自動使用 Web 的工具。此版未支援 OAuth 登入、舊版 SSE、Resources 或 Prompts。

設定由同一本機使用者共用，不隨 Bot 分享。只連接可信任的服務，stdio 在連線時即啟動並繼承本機權限與環境。請勿將密碼寫進網址、參數或共用設定。儲存對話會保留檔名與可能引用附件的回答，模型服務另有自己的紀錄政策。掃描文件可改貼截圖。
