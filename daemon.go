package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func (b Board) daemon(op string) error {
	switch op {
	case "stop":
		_, e := b.Exec("UPDATE daemon SET stop=1")
		return e
	case "status":
		var pid, stop, age int
		if e := b.QueryRow("SELECT pid,stop,unixepoch()-beat FROM daemon WHERE id=1").Scan(&pid, &stop, &age); e != nil {
			if errors.Is(e, sql.ErrNoRows) {
				fmt.Println("服務未啟動 · waddle start")
				return nil
			}
			return e
		}
		fmt.Printf("pid %d · heartbeat %ds ago · stop requested %d\n", pid, age, stop)
		return nil
	}
	if b.online() {
		return nil
	}
	if e := piCheck(); e != nil {
		return e
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	log, e := os.OpenFile(filepath.Join(b.root, "serve.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer log.Close()
	cmd := exec.Command(exe, "serve")
	hide(cmd)
	cmd.Stdout = log
	cmd.Stderr = log
	if e = cmd.Start(); e != nil {
		return e
	}
	defer cmd.Process.Release()
	for i := 0; i < 40; i++ {
		var pid int
		if b.QueryRow("SELECT pid FROM daemon WHERE id=1 AND stop=0 AND unixepoch()-beat<10").Scan(&pid) == nil && pid == cmd.Process.Pid {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("worker did not register; check waddle status and %s", log.Name())
}
func (b Board) own(ctx context.Context) error {
	pid := os.Getpid()
	r, e := b.Exec("INSERT INTO daemon VALUES(1,?,unixepoch(),0) ON CONFLICT(id) DO UPDATE SET pid=excluded.pid,beat=unixepoch(),stop=0 WHERE unixepoch()-beat>15", pid)
	if e != nil {
		return e
	}
	if n, _ := r.RowsAffected(); n != 1 {
		return fmt.Errorf("worker service already running")
	}
	defer b.Exec("DELETE FROM daemon WHERE pid=?", pid)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if _, e = b.Exec("UPDATE jobs SET state='interrupted' WHERE mode='round' AND state='running'"); e != nil {
		return e
	}
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				r, e := b.Exec("UPDATE daemon SET beat=unixepoch() WHERE pid=? AND stop=0", pid)
				if e != nil {
					cancel()
					return
				}
				if n, _ := r.RowsAffected(); n == 0 {
					cancel()
					return
				}
				if err := b.tick(time.Now()); err != nil {
					fmt.Fprintln(os.Stderr, "schedule", err)
				}
			}
		}
	}()
	return b.serve(ctx)
}
