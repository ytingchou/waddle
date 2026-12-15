package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"os/exec"
	"sort"
	"strings"
	"time"
)

type panel struct {
	b                                                  Board
	list                                               []Job
	index, width, height, choice, scroll, mode, cursor int
	inbox, online                                      bool
	page, msg, draft, target, action, last             string
	confirmID                                          int
}
type refresh time.Time

func tick() tea.Cmd           { return tea.Tick(2*time.Second, func(t time.Time) tea.Msg { return refresh(t) }) }
func (m panel) Init() tea.Cmd { return tick() }
func (m panel) selected() Job {
	if m.index >= 0 && m.index < len(m.list) {
		return m.list[m.index]
	}
	return Job{}
}
func (m *panel) reload() {
	id := m.selected().ID
	list, e := m.b.jobs(m.inbox)
	if e != nil {
		m.msg = e.Error()
		return
	}
	m.online = m.b.online()
	m.list = list
	m.index = 0
	for i, j := range list {
		if j.ID == id {
			m.index = i
		}
	}
	if m.selected().ID != id && m.page == "detail" {
		m.page = ""
		m.action = ""
		m.msg = "狀態已更新，請重新選擇任務"
	}
	m.last = ""
	if m.page == "detail" {
		m.b.QueryRow("SELECT body FROM events WHERE job=? ORDER BY id DESC LIMIT 1", id).Scan(&m.last)
	}
}

var modes = []string{"ask", "group", "code"}
var labels = []string{"問答", "團隊協作", "修改程式"}
var hints = map[string]string{"assistant": "一般問答、解釋與寫作", "architect": "架構設計與技術選型", "python-engineer": "FastAPI / Flask", "java-engineer": "Spring Boot", "frontend-engineer": "React / Next.js", "automation": "排程草案", "jira-pm": "工單整理", "weekly-reporter": "週報草稿", "airflow-engineer": "Airflow DAG", "code-reviewer": "程式審查", "verification-engineer": "驗證計畫", "uiux-designer": "介面與使用流程"}

func (m panel) choices() []string {
	ids := []string{}
	if m.mode == 1 {
		for k := range groups {
			ids = append(ids, k)
		}
	} else {
		for k := range m.b.roles {
			ids = append(ids, k)
		}
	}
	sort.Strings(ids)
	if m.mode == 0 {
		sort.SliceStable(ids, func(i, j int) bool { return hints[ids[i]] == "" && hints[ids[j]] != "" })
	}
	first := []string{"assistant", "engineering", "python-engineer"}[m.mode]
	for i, v := range ids {
		if v == first {
			copy(ids[1:i+1], ids[:i])
			ids[0] = first
			break
		}
	}
	return ids
}
func (m *panel) submit() {
	goal := strings.TrimSpace(m.draft)
	if goal == "" {
		m.msg = "請先輸入任務內容"
		return
	}
	bot := m.target
	if m.mode == 1 {
		bot = groups[bot]
	}
	id, e := m.b.add(bot, goal, modes[m.mode])
	if e != nil {
		m.msg = e.Error()
		return
	}
	m.inbox = false
	m.page = ""
	m.draft = ""
	m.msg = fmt.Sprintf("已建立 #%d", id)
	m.reload()
	for i, j := range m.list {
		if int64(j.ID) == id {
			m.index = i
		}
	}
}
func (m *panel) edit(k tea.KeyMsg) {
	r := []rune(m.draft)
	i := m.cursor
	switch k.Type {
	case tea.KeyLeft:
		m.cursor = max(0, i-1)
	case tea.KeyRight:
		m.cursor = min(len(r), i+1)
	case tea.KeyHome, tea.KeyCtrlA:
		m.cursor = 0
	case tea.KeyEnd, tea.KeyCtrlE:
		m.cursor = len(r)
	case tea.KeyCtrlU:
		m.draft = ""
		m.cursor = 0
	case tea.KeyDelete:
		if i < len(r) {
			m.draft = string(r[:i]) + string(r[i+1:])
		}
	case tea.KeyBackspace:
		if i > 0 {
			m.draft = string(r[:i-1]) + string(r[i:])
			m.cursor--
		}
	case tea.KeySpace, tea.KeyRunes:
		s := clean(string(k.Runes))
		if k.Type == tea.KeySpace {
			s = " "
		}
		m.draft = string(r[:i]) + s + string(r[i:])
		m.cursor += len([]rune(s))
	}
}
func (m panel) Update(event tea.Msg) (tea.Model, tea.Cmd) {
	switch k := event.(type) {
	case returned:
		m.msg = "已返回 Waddle · c 再次開始問答"
		if k.err != nil {
			m.msg = "Pi 結束：" + k.err.Error() + " · 請先確認 pi 能獨立啟動"
		}
		m.reload()
	case tea.WindowSizeMsg:
		m.width = k.Width
		m.height = k.Height
	case refresh:
		m.reload()
		return m, tick()
	case tea.KeyMsg:
		key := k.String()
		m.msg = ""
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.action != "" {
			if key == "y" && m.confirmID == m.selected().ID {
				if e := m.b.change(m.confirmID, m.action); e != nil {
					m.msg = e.Error()
				} else {
					m.msg = fmt.Sprintf("#%d · %s", m.confirmID, m.action)
					m.page = ""
				}
				m.reload()
			} else {
				m.msg = "已取消操作"
			}
			m.action = ""
			return m, nil
		}
		switch m.page {
		case "newbot":
			switch key {
			case "esc":
				m.page = ""
				m.draft = ""
				m.cursor = 0
			case "enter":
				id, e := m.b.quick(m.draft)
				if e != nil {
					m.msg = e.Error()
					break
				}
				c, e := catalog()
				if e != nil {
					m.msg = e.Error()
					break
				}
				m.b.Catalog = c
				m.cursor = 0
				m.draft = ""
				m.mode = 0
				m.page = "pick"
				m.msg = "已儲存 · 按 c 開始對話"
				for i, v := range m.choices() {
					if v == id {
						m.choice = i
					}
				}
			default:
				m.edit(k)
			}
		case "input":
			switch key {
			case "esc":
				m.page = "pick"
			case "enter":
				m.submit()
			default:
				m.edit(k)
			}
		case "pick":
			ids := m.choices()
			switch key {
			case "c":
				if m.mode == 0 && len(ids) > 0 {
					return m.talk(ids[m.choice])
				}
			case "esc":
				m.page = ""
			case "tab", "right":
				m.mode = (m.mode + 1) % 3
				m.choice = 0
			case "shift+tab", "left":
				m.mode = (m.mode + 2) % 3
				m.choice = 0
			case "up", "k":
				m.choice = max(0, m.choice-1)
			case "down", "j":
				m.choice = min(len(ids)-1, m.choice+1)
			case "enter":
				if len(ids) > 0 {
					m.target = ids[m.choice]
					m.page = "input"
				}
			}
		case "help":
			m.page = ""
		case "detail":
			j := m.selected()
			switch key {
			case "esc", "enter", "q":
				m.page = ""
			case "up", "k":
				m.scroll = max(0, m.scroll-1)
			case "down", "j":
				m.scroll++
			case "pgdown":
				m.scroll += max(1, m.height-8)
			case "pgup":
				m.scroll = max(0, m.scroll-m.height+8)
			case "home":
				m.scroll = 0
			case "end":
				m.scroll = 1 << 30
			case "a", "n", "x":
				action := map[string]string{"a": "approve", "n": "reject", "x": "cancel"}[key]
				if (key == "a" && j.State == "approval") || (key == "n" && (j.State == "approval" || j.State == "review")) || (key == "x" && (j.State == "running" || j.State == "queued" || j.State == "approval")) {
					m.action = action
					m.confirmID = j.ID
				} else {
					m.msg = "此狀態不支援該操作"
				}
			}
			m.scroll = min(m.scroll, max(0, len(m.lines())-m.rows()))
		default:
			switch key {
			case "q":
				return m, tea.Quit
			case "c":
				return m.talk("assistant")
			case "b":
				m.page = "newbot"
				m.draft = ""
				m.cursor = 0
			case "?":
				m.page = "help"
			case "+", "n":
				c, e := catalog()
				if e != nil {
					m.msg = e.Error()
					break
				}
				m.b.Catalog = c
				m.page = "pick"
				m.choice = 0
				m.mode = 0
				m.draft = ""
				m.cursor = 0
			case "up", "k":
				m.index = max(0, m.index-1)
			case "down", "j":
				m.index = max(0, min(len(m.list)-1, m.index+1))
			case "i":
				m.inbox = !m.inbox
				m.reload()
			case "r":
				m.reload()
			case "enter":
				if m.selected().ID != 0 {
					m.page = "detail"
					m.scroll = 0
					m.reload()
				}
			case "s":
				if !m.online {
					if e := m.b.daemon("start"); e != nil {
						m.msg = e.Error()
					}
					m.reload()
				}
			}
		}
	}
	return m, nil
}
func (m panel) rows() int { return max(1, m.height-7) }
func (m panel) lines() []string {
	j := m.selected()
	out := j.Output
	if out == "" {
		out = m.last
	}
	if j.State == "approval" {
		out = "授權後 Pi 可使用你帳號的工具權限。Worktree 不限制系統存取。"
	}
	s := fmt.Sprintf("專案  %s\n任務  %s\n", j.Dir, j.Goal)
	if j.Tree != "" {
		s += fmt.Sprintf("工作區  %s  PORT %d\n", j.Tree, j.Port)
	}
	s += "\n" + out
	lines := strings.Split(s, "\n")
	for i, v := range lines {
		lines[i] = clean(v)
	}
	return strings.Split(ansi.Hardwrap(strings.Join(lines, "\n"), max(1, m.width-4), true), "\n")
}

var accent = lipgloss.NewStyle().Foreground(lipgloss.Color("43")).Bold(true)

func (m panel) View() string {
	w := max(1, m.width-3)
	if m.width < 38 || m.height < 10 {
		return "Waddle · 請放大視窗至 38 × 10"
	}
	clip := func(s string) string { return ansi.Truncate(clean(s), w, "…") }
	status := "背景服務已停 · s 啟動 · 直接聊天可用"
	if m.online {
		status = "服務運作中"
	}
	title := "任務"
	if m.inbox {
		title = "待處理"
	}
	body := []string{}
	footer := "c 聊天  b 建 Bot  + 選角色  i 待辦  ? 說明  q 離開"
	tip := "按 + 選角色，無需輸入指令"
	rows := m.rows()
	line := func(label string, active bool) {
		if active {
			body = append(body, accent.Render(clip("› "+label)))
		} else {
			body = append(body, clip("  "+label))
		}
	}
	switch m.page {
	case "help":
		title = "使用說明"
		footer = "按任意鍵返回"
		body = []string{" c  直接問答，不需背景服務", " b  一句話建立 Bot", " +  新增任務，Tab 切換類型", " s  啟動服務，離開介面後仍會運作", " i  待核准、驗收與失敗的任務", " Enter  查看結果，方向鍵捲動", " waddle wizard  建立個人角色", " waddle doctor  檢查本機工具", " waddle stop  停止服務與執行中工作"}
		tip = "只在可信任的專案中核准修改"
	case "pick":
		title = "新增 / " + labels[m.mode]
		footer = "Tab 切換類型   ↑↓ 選取   Enter 繼續   Esc 返回"
		tip = []string{"c 直接聊天 · Enter 建立背景任務", "團隊 · 依 @ 提及交接", "修改程式 · 需另行核准"}[m.mode]
		ids := m.choices()
		start := max(0, m.choice-rows+1)
		for i := start; i < min(len(ids), start+rows); i++ {
			id := ids[i]
			desc := hints[id]
			if m.mode == 1 {
				desc = groups[id]
			}
			if m.mode != 1 && desc == "" {
				desc = strings.Split(m.b.roles[id], "\n")[0]
				if strings.HasPrefix(id, "my-") {
					id = "我的 Bot"
				}
			}
			line(id+"   "+desc, i == m.choice)
		}
	case "input", "newbot":
		title = labels[m.mode] + " / " + m.target
		footer = "Enter 送出   Esc 重選   Ctrl+U 清空"
		tip = "輸入任務內容。請勿貼上密碼或金鑰。"
		if m.page == "newbot" {
			title = "建立 Bot · 用一句話描述工作"
			footer = "Enter 儲存   Esc 取消   Ctrl+U 清空"
			tip = "例如：幫我用繁中整理每次會議的決議與待辦"
		}
		r := []rune(m.draft)
		pre := "› " + string(r[:m.cursor])
		pos := strings.Count(ansi.Hardwrap(pre+"▏", w, true), "\n")
		lines := strings.Split(ansi.Hardwrap(pre+"▏"+string(r[m.cursor:]), w, true), "\n")
		start := max(0, pos-rows+1)
		body = lines[start:min(len(lines), start+rows)]
	case "detail":
		j := m.selected()
		title = fmt.Sprintf("#%d  %s  %s", j.ID, j.State, j.Bot)
		lines := m.lines()
		start := min(m.scroll, max(0, len(lines)-rows))
		end := min(len(lines), start+rows)
		body = lines[start:end]
		footer = fmt.Sprintf("↑↓ %d/%d   PgUp/PgDn   Esc 返回", end, len(lines))
		tip = fmt.Sprintf("完整紀錄  waddle task %d", j.ID)
		switch j.State {
		case "approval":
			tip = "a 核准完整 Pi 權限   n 拒絕"
		case "running", "queued":
			tip = "x 取消任務"
		case "review":
			tip = fmt.Sprintf("waddle workspace %d 查看變更   n 拒絕", j.ID)
		case "failed":
			tip = "先用 waddle doctor 檢查 Pi 與 Git，再看任務紀錄"
		}
		if m.action != "" {
			footer = fmt.Sprintf("#%d %s · y 確認，其餘鍵取消", j.ID, m.action)
			if m.action == "approve" {
				tip = "警告：允許 Pi 使用完整工具權限"
			}
		}
	default:
		title += fmt.Sprintf("  %d", len(m.list))
		if len(m.list) == 0 {
			body = []string{" 歡迎使用 Waddle", " c   直接問問題，沿用 Pi 模型", " b   用一句話建立自己的 Bot", " +   找現有角色聊天或派工作業"}
			if m.inbox {
				body = []string{" 沒有待處理事項。按 i 查看所有任務。"}
			}
		}
		start := max(0, m.index-rows+1)
		for i := start; i < min(len(m.list), start+rows); i++ {
			j := m.list[i]
			line(fmt.Sprintf("#%-4d %-10s %s   %s", j.ID, j.State, ansi.Truncate(j.Bot, 20, "…"), j.Goal), i == m.index)
		}
		if !m.online {
			tip = "按 s 啟動服務，會處理所有已排隊任務"
		}
	}
	if m.msg != "" {
		tip = m.msg
	}
	s := accent.Render(clip("WADDLE   /   "+title)) + "\n" + clip(status) + "\n\n"
	for i := 0; i < rows; i++ {
		if i < len(body) {
			s += ansi.Truncate(body[i], w, "…")
		}
		s += "\n"
	}
	return s + "\n" + clip(tip) + "\n" + clip(footer)
}
func (b Board) online() bool {
	var pid int
	return b.QueryRow("SELECT pid FROM daemon WHERE id=1 AND stop=0 AND unixepoch()-beat<=15").Scan(&pid) == nil
}
func (b Board) hint(id int, mode string) {
	fmt.Printf("Task #%d · waddle task %d\n", id, id)
	if mode == "code" {
		fmt.Printf("請先檢查任務，確認後執行 waddle approve %d\n", id)
	}
	if !b.online() {
		fmt.Println("服務未啟動。執行 waddle start 即可處理所有已排隊任務。")
	}
}
func piCheck() error {
	if _, e := exec.LookPath("pi"); e != nil {
		return fmt.Errorf("找不到 pi。請確認 pi 在 PATH 內，開新終端機後執行 waddle doctor")
	}
	return nil
}
