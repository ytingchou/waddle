# Waddle 🐧
A small role launcher for Pi and Herdr. Preview 0.1.0 · Windows/Linux x64.

## 快速開始
解壓縮後把 bin/linux 或 bin/windows 加到 PATH。Linux 若遺失執行權限，執行 chmod +x bin/linux/waddle。從原始碼建置需要 Go 1.22+，在專案根目錄執行 go test ./... 和 go build -o waddle .（Windows 用 waddle.exe）。

先確認 pi 已可獨立對話。Waddle 沿用 Pi 的模型和權限，不修改設定。請在信任的專案目錄執行。

    waddle doctor
    waddle list
    waddle show architect
    waddle chat assistant
    waddle run architect "規劃一個 FastAPI 工單系統"
    waddle team architect,python-engineer,code-reviewer "設計工單 API 並審查"
    waddle open frontend-engineer

open 需要執行中的 Herdr 與可從新 shell 找到的 waddle 和 pi。它在目前目錄開工作區並送出 chat 指令。若沒有啟動，可在該 pane 手動執行 waddle chat frontend-engineer。
team 按順序呼叫至多六次 Pi，每次收到原問題與上一位的前一萬字元。run 和 team 傳入 --no-tools，適合規劃。chat 和 open 使用完整 Pi 互動權限。角色提示不構成安全隔離。

## 建立和分享 Bot
    waddle create api-coach "使用繁體中文審查 FastAPI 規格，列出錯誤情境與測試案例"
    waddle show api-coach
    waddle chat api-coach

角色存於家目錄 .waddle/bots/api-coach.md，可用文字編輯器調整。ID 用小寫英文字母開頭，可包含數字和連字號，最多 48 字元。分享時只把審查過的 Markdown 放進團隊 Git repo，同事 clone 後複製到自己的 .waddle/bots 即可。避免放入憑證或對話紀錄。內建角色無法覆寫。

## Preview boundaries
Jira、週報和排程角色目前只處理你提供的內容。尚未串接 Jira、OpenCode、歷史紀錄、排程服務、跨機派工或持久任務。team 是固定順序交接，尚無自主群聊。Linux 已測 CLI，Pi 與 Herdr 使用替身測試。Windows 僅交叉編譯。

## Git 分發
main 提供原始碼。Actions → Waddle build → Run workflow 可從 main 手動輸入版本號（例如 0.1.0）。成功後可用下列指令取得含執行檔的版本，既有 tag 不會被覆寫。

    git clone --depth 1 --branch dist-v0.1.0 https://github.com/ytingchou/waddle.git
