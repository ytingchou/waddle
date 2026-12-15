# Changelog

## 0.7.0

- Web 對話可預覽、移除及送出截圖與檔案，支援 Pi 和相容 OpenAI 的模型端點。
- 共用 MCP 工具目錄、逐次核准、手動執行、背景工作暫停與回傳，支援 Streamable HTTP 和本機 stdio。
- 從原始碼建置需要 Go 1.25+。

## 0.6.0

- Web 工作中心、多人派工、決策暫停、檢查點、排程與手動確認的成果學習。

## 0.5.0

- Web 首頁、瓦豆、收藏、偏好、已存對話、文字檔、兩人接力與待處理工作。
- LiteLLM 串流、Pi 逐段轉送與基本 Markdown 顯示。免安裝包附 CLI 與外部 Agent Skill。

## 0.4.9

- 團隊市集支援私有 Azure Repos 與 GitLab，沿用本機 Git 認證，斷線可在原頁預覽上次目錄。

## 0.4.8

- 新增團隊 Bot 市集、Git 原始檔來源、更新提示與歷史版本回復。

## 0.4.7

- 網頁新增 Bot 分享碼與檔案、敏感行遮罩、匯入預覽、建立副本與備份更新。

## 0.4.6

- 首次使用可直接沿用本機 Pi，從 LiteLLM 切回 Pi 也有專用入口。

## 0.4.5

- Windows 與 Linux 網頁版新增 LiteLLM 直連、模型清單、連線測試與中斷功能。保留 Pi 和離線示範。

## 0.4.4 Preview
- Windows ZIP and static Linux tar.gz built together with checksums, without a Git tag.
- Linux application menu installer and gio fallback.

## 0.4.3 Preview
- First-run guide with offline examples, editable starters and three reusable Bot templates.
- Standalone Windows chat build and one-page quick start.

## 0.4.2 Preview
- Private loopback chat, role search, one-sentence creation and separate per-role drafts.
- Chinese IME composition handling, multiline input, copy, stop and reset controls.
- Windows desktop shortcut and Linux application menu entry.

## 0.4.1 Preview
- Open a Pi conversation directly, or create and reuse a role from one sentence.
- Guided role picker, editable input, scrollable results and confirmation before approval.
- Source setup scripts, worker status, CLI queue hints and troubleshooting.

## 0.4.0 Preview
- Six preset groups, bounded @mentions, follow-up tasks and three parallel queue workers.
- Detached Git worktrees, suggested preview ports, separate review and verification prompts, manual test evidence and acceptance.

### Included 0.3 milestone
- Bubble Tea dashboard, Needs You inbox, SQLite task history and worker service.
- Embedded Pi lifecycle extension and Herdr workspace launch.

### Included 0.2 milestone
- Role wizard, per-role model and thinking, local Markdown memory and skills.
- Git import, portable export, environment hints and tracked manifest discovery.

## 0.1.0 Preview
- Twelve role prompts, interactive Pi, sequential team handoffs and Herdr launcher.
