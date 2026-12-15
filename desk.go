package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"strings"
)

//go:embed skills/waddle/SKILL.md
var agentSkill string

//go:embed QUICKSTART.txt
var manual string

//go:embed GUIDE.md
var guideText string

type notebook struct {
	Star bool
	Note string
}
type snapshot struct {
	ID               int64
	Bot, Title, Time string
}
type deskState struct {
	Bots  map[string]notebook
	Saved []snapshot
	Jobs  []Job
}

func openDesk(c Catalog) (Board, error) {
	b, e := board(c)
	if e != nil {
		return b, e
	}
	_, e = b.Exec(`CREATE TABLE IF NOT EXISTS preferences(bot TEXT PRIMARY KEY,star INTEGER DEFAULT 0,note TEXT DEFAULT '');
 CREATE TABLE IF NOT EXISTS snapshots(id INTEGER PRIMARY KEY AUTOINCREMENT,bot TEXT,body TEXT,created TEXT DEFAULT CURRENT_TIMESTAMP);`)
	if e != nil {
		b.Close()
	}
	return b, e
}
func desk(c Catalog, q request) (any, error) {
	b, e := openDesk(c)
	if e != nil {
		return nil, e
	}
	defer b.Close()
	ok := valid.MatchString(q.ID) && c.roles[q.ID] != ""
	switch q.Action {
	case "star", "note":
		if !ok || len(q.Text) > 8192 {
			return nil, errors.New("invalid bot")
		}
		if q.Action == "star" {
			_, e = b.Exec("INSERT INTO preferences(bot,star) VALUES(?,1) ON CONFLICT(bot) DO UPDATE SET star=1-star", q.ID)
		} else {
			_, e = b.Exec("INSERT INTO preferences(bot,note) VALUES(?,?) ON CONFLICT(bot) DO UPDATE SET note=excluded.note", q.ID, strings.TrimSpace(q.Text))
		}
		return true, e
	case "save":
		if !ok || len(q.History) == 0 {
			return nil, errors.New("empty")
		}
		raw, _ := json.Marshal(q.History)
		_, e = b.Exec("INSERT INTO snapshots(bot,body) VALUES(?,?)", q.ID, string(raw))
		return true, e
	case "remove":
		_, e = b.Exec("DELETE FROM snapshots WHERE id=?", q.Number)
		return true, e
	case "read":
		var raw string
		var turns []chatTurn
		if !ok {
			return nil, errors.New("unknown")
		}
		if e = b.QueryRow("SELECT body FROM snapshots WHERE id=? AND bot=?", q.Number, q.ID).Scan(&raw); e != nil {
			return nil, e
		}
		e = json.Unmarshal([]byte(raw), &turns)
		return turns, e
	case "reject", "cancel", "accept":
		return true, b.change(int(q.Number), q.Action)
	case "", "find":
	default:
		return nil, errors.New("unknown action")
	}
	d := deskState{Bots: map[string]notebook{}, Saved: []snapshot{}, Jobs: []Job{}}
	rows, e := b.Query("SELECT bot,star,note FROM preferences")
	if e != nil {
		return nil, e
	}
	for rows.Next() {
		var id string
		var n notebook
		if e = rows.Scan(&id, &n.Star, &n.Note); e != nil {
			return nil, e
		}
		d.Bots[id] = n
	}
	rows.Close()
	rows, e = b.Query("SELECT id,bot,body,created FROM snapshots WHERE instr(lower(body),lower(?))>0 ORDER BY id DESC LIMIT 100", q.Text)
	if e != nil {
		return nil, e
	}
	for rows.Next() {
		var s snapshot
		var raw string
		var turns []chatTurn
		if e = rows.Scan(&s.ID, &s.Bot, &raw, &s.Time); e != nil {
			return nil, e
		}
		if json.Unmarshal([]byte(raw), &turns) == nil && len(turns) > 0 {
			s.Title = short(turns[0].Question, 70)
			d.Saved = append(d.Saved, s)
		}
	}
	rows.Close()
	rows, e = b.Query("SELECT id,bot,state,substr(goal,1,500),substr(output,1,4000) FROM jobs WHERE state IN ('approval','review','failed','interrupted','decision','queued','running') ORDER BY id DESC LIMIT 100")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var j Job
		if e = rows.Scan(&j.ID, &j.Bot, &j.State, &j.Goal, &j.Output); e != nil {
			return nil, e
		}
		d.Jobs = append(d.Jobs, j)
	}
	return d, rows.Err()
}
func webRole(c Catalog, q request) error {
	if q.HelpBot {
		c.roles[q.ID] = "你是瓦豆，Waddle 使用小幫手。用繁體中文依下方文件回答，先給最短操作路徑，說明限制。不可聲稱能看見使用者環境、操作電腦或索取憑證。文件未提及時說明不確定。\n" + manual + "\n" + guideText
		c.configs[q.ID] = Profile{}
		return nil
	}
	b, e := openDesk(c)
	if e != nil {
		return e
	}
	defer b.Close()
	if !q.NoMCP {
		qnote := b.mcpPrompt()
		if qnote != "" {
			c.roles[q.ID] += qnote
		}
	}
	var note string
	e = b.QueryRow("SELECT note FROM preferences WHERE bot=?", q.ID).Scan(&note)
	if e == sql.ErrNoRows {
		return nil
	}
	if e == nil && note != "" {
		c.roles[q.ID] += "\nPersonal Web preferences:\n" + note
	}
	return e
}
