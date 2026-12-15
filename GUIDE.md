# Waddle 0.7.0 · 從第一個 Bot 到人工驗收

## 第一次開啟

Windows 請解壓縮後雙擊 WaddleChat.exe。Linux x64 桌面請解開 tar.gz 後雙擊 WaddleChat，或執行 sh Install-Menu.sh 後從應用程式選單開啟。初次開啟會看到瓦豆，點右上角「快速上手」可查看範例。示範不送出資料，按「帶入範例」只會選好角色並填入問題。按「送出」才把問題交給目前模型。找到 Pi 只表示程式在 PATH 中，仍需有效模型及連線。若沒有 Pi，仍能建立角色、瀏覽預寫示範。點右上角「快速上手」可重看。

已設定 Pi 的同事可直接點「沿用本機 Pi，開始聊天」。Waddle 在自己的工作目錄呼叫 PATH 中的 pi，由 Pi 決定 provider、登入與預設模型。指定模型的 Bot 仍沿用角色設定。切換回 Pi 時點「模型」→「切回本機 Pi」。

若想改用 LiteLLM，點「設定 LiteLLM 連線」或上方「模型」→「設定 LiteLLM 直連」，填入 IT 提供的 HTTPS API 根網址（如 https://ai.example.com/v1）與個人 API Key。點「取得模型清單」選擇模型，或手動輸入代號。按「測試並使用」會送出一次 Ping，可能計費。成功後即可聊天，不需 Pi。切換連線會清空對話，保留草稿。金鑰僅保留在本機服務記憶體，關閉分頁不等於登出。用完請點「模型」→「中斷直連」或「切回本機 Pi」。重啟需重填。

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

## 瀏覽器聊天

1. Windows 點桌面的 Waddle，Linux 在應用程式選單選 Waddle。第一次安裝請參閱 [README](README.md)。
2. 在下方輸入問題，或先按建議句子再貼上文字。左側可以搜尋專長，小視窗按「角色」開啟選單。
3. 點「建立我的 Bot」，輸入「幫我把會議筆記整理成三項行動，列出誰負責與期限」，再按「建立並開始聊天」。之後直接在角色清單找到它。
4. 每個角色各有一段分頁內對話。按「新對話」只清除當前角色。重要回答請在關閉或重新整理前複製。

網頁只監聽 127.0.0.1。請勿分享啟動網址。服務閒置約 30 分鐘會結束，重新點捷徑即可重開。Windows 安裝腳本需要 PowerShell 腳本及桌面捷徑權限。Linux 圖形環境需要 xdg-open。若桌面環境找不到 Pi，請 IT 協助 確認桌面使用者的 PATH。

Waddle 網頁只在按「儲存」並確認後將對話寫入任務資料庫，使用 Pi 時會加上 --no-tools 和 --no-session，附上最近六輪限長對話。Bot 設定和私人筆記會保存在本機。模型供應商仍會收到訊息、角色提示與該角色的筆記，請遵循團隊資料政策。這個介面不會授權修改程式。

## 終端機直接開始聊天

安裝後輸入 `waddle`，在首頁按 **c**。使用 Pi 的 `/exit` 回到控制台。直接聊天以 `--no-tools` 啟動，不會自動執行排隊任務。原有的 `waddle chat ID` 仍沿用完整 Pi 工具權限。

**建立個人 Bot**：按 **b**，輸入「幫我用繁中整理每週進度與風險」，按 Enter 儲存。Waddle 會自動選中新角色，按 **c** 開始聊天。下次按 **+**，用職責描述找到它。相同的描述會重用角色。Bot 是本機設定，離開對話後沒有個別常駐程序。想自訂模型時才需要 wizard。

## 背景任務

先確認 Pi 可獨立對話，並把 waddle 和 pi 加到 PATH。在可信任的專案目錄執行以下指令。

```sh
waddle init
waddle wizard
waddle dna
waddle start
waddle ask assistant "請列出 code review 的重點"
waddle
```

init 列出操作提示和工具路徑。wizard 依序詢問 ID、角色指令、Pi 模型和 thinking，後兩者留空會沿用 Pi。dna 掃描 Git 追蹤的建置檔案與規範檔路徑，供選擇角色參考，不會上傳檔案。

控制台每兩秒更新。首頁按 **s** 可啟動服務並處理所有排隊任務。**+** 開啟角色選單，Tab 切換問答、團隊和程式修改，方向鍵選取，Enter 後輸入工作內容，再按 Enter 送出。Esc 返回，Ctrl+U 清空輸入。

按 **i** 查看待處理項目，Enter 進詳情，用方向鍵、Page Up / Down、Home / End 閱讀長回答。a 核准、n 拒絕、x 取消任務，均需再按 y 確認。按 ? 查快捷鍵，q 離開首頁。退出控制台不會停止背景服務。

| 遇到的狀況 | 處理方式 |
| --- | --- |
| 找不到 pi | 先在相同終端機執行 pi，確認可對話後再用 waddle doctor |
| 卡在 queued | 在首頁按 s。若仍未處理，檢查 waddle status 和 ~/.waddle/serve.log |
| 卡在 approval | 按 i、Enter 查看專案和要求，確認後按 a、y |
| 看不到 Herdr 新工作區 | 在 Herdr 的 shell 內確認 waddle、pi 和 herdr 都在 PATH |
| 想改用自己命名的角色 | 執行 waddle wizard，模型與思考強度可按 Enter 略過 |

## 設定與分享

自訂角色位於 ~/.waddle/bots/ID/。SOUL.md 定義角色，MEMORY.md 是手動維護的私人筆記。兩者均會傳給該角色使用的模型，show 也會顯示組合後的提示。請勿存放密碼。以下 bot.yaml 會額外載入同目錄下的 api-review.md，內容為文字指引。

```yaml
model: inherit
thinking: medium
skills: [api-review]
```

```sh
waddle export architect my-architect
waddle import my-architect architect-copy
waddle show architect-copy
```

export 的目的目錄必須尚未存在，上層目錄必須存在。可先匯出內建角色再調整並以新 ID 匯入。Git repo 使用 bots/ID/bot.yaml、SOUL.md 和相應的技能檔，也支援 bots/ID.md。只從你信任的來源執行 waddle install URL ID。它會複製預設分支最新版並印出 commit，不覆寫已有 Bot。請先審查模型選擇和內容，確認資料可傳給該模型。

## 群組交接與追問

```sh
waddle groups
waddle group architect,python-engineer,code-reviewer "先規劃 API，末行用 @python-engineer 交接細節，再請 code-reviewer 審查"
waddle tasks
waddle task 1
waddle reply 1 "@code-reviewer 再針對重試機制檢查一次"
```

數字請換成實際任務 ID。群組可用預設名稱或逗號分隔的角色。由第一位發言，末行格式為 `@角色 指派內容` 才會交接。每位最多一次，每筆最多六輪，循環或越界會報錯。reply 從原專案接續已回答的群組任務，建立新任務並帶入截短的歷史。需要固定順序時使用 team。不同任務可同時執行，單一群組內依序交接。

## 獨立工作區

```sh
waddle code python-engineer "替 normalize 加入邊界測試"
waddle inbox
waddle task 2
waddle approve 2
waddle task 2
```

核准代表允許 Pi 使用該帳號的工具權限。只在信任的專案核准。Worker 從領取工作當下的 HEAD 建立 detached Git Worktree，不含未提交變更。分配的 PORT 是啟動時可用的建議值，不會保留 socket 或啟動伺服器。Worktree 只能隔離工作檔案，無法限制系統存取。三位 Worker 共用本機使用者身分。

變更後啟動兩個獨立 Pi 回合，由 Reviewer 和 Verification Bot 靜態檢視最多 24,000 字元的 diff。沒有差異或執行出錯會列入失敗。review 表示等待人工驗收。請先閱讀變更，再執行信任的測試指令。

```sh
waddle workspace 2
waddle verify 2 python -m pytest
waddle task 2
waddle accept 2
```

workspace 在保留的工作區開啟新的 Herdr 互動對話。verify 在工作區執行你指定的程式，記錄結束結果。accept 是人工決定，即使未執行測試也能使用。拒絕可用 reject。兩者都保留工作區，請自行檢查、提交及整合，Waddle 不會自動合併或清除檔案。

## 服務與資料

- start 啟動本機背景程序，status 查看心跳，stop 會取消執行中的工作。亦可在 Herdr 專用 pane 執行 serve。修改 PATH 或 Pi 環境變數後需重啟服務。
- 單筆背景任務限 30 分鐘。cancel 嘗試停止 Pi，無法保證終止所有外部子程序。異常關機後請檢查原程序和工作區，確認已停止再用 interrupt ID 標記中斷。重新送出前確認副作用。過期心跳約 15 秒後可重新啟動。
- ~/.waddle/tasks.db 保存本機任務、回答及活動，serve.log 記錄服務輸出。資料未加密，避免提交到 Git。任務用 Pi print mode，明確載入內嵌的 bridge.ts，回報 agent 和 tool 的開始與結束。不要將事件紀錄視為執行成功的唯一證據。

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
