# Waddle 0.4 · 從第一個 Bot 到人工驗收

## 五分鐘上手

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

控制台每兩秒更新。按 + 輸入 ask、group 或 code 任務，Enter 送出，Esc 放棄。方向鍵選取、Enter 切換詳情、i 切換 Needs You、r 更新、q 離開。詳情頁的 a 授權程式任務、n 拒絕、x 取消。若任務顯示不完整，請先用 waddle task ID 看完整內容再核准。離開 UI 不會停止服務。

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
