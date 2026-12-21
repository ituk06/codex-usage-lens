//go:build windows || linux

package main

import (
	_ "embed"
	"fmt"
	"fyne.io/systray"
	"github.com/gofrs/flock"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

//go:embed tray.png
var pngIcon []byte

//go:embed app.ico
var winIcon []byte

func tray(m *manager, open, quit func()) {
	os.MkdirAll(m.dir, 0700)
	lock := flock.New(filepath.Join(m.dir, "tray.lock"))
	signal := filepath.Join(m.dir, "open.request")
	ok, err := lock.TryLock()
	if err == nil && !ok {
		f, e := os.OpenFile(signal, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e == nil {
			f.Close()
		}
		return
	}
	if ok {
		defer lock.Unlock()
	}
	open()
	go m.monitorUpdates()
	systray.Run(func() {
		if runtime.GOOS == "windows" {
			systray.SetIcon(winIcon)
		} else {
			systray.SetIcon(pngIcon)
		}
		systray.SetTooltip("Codex Usage Lens")
		systray.SetOnTapped(open)
		show := systray.AddMenuItem("Codex Usage Lens", "")
		status := systray.AddMenuItem("…", "")
		status.Disable()
		systray.AddSeparator()
		refreshItem := systray.AddMenuItem("Refresh", "")
		test := systray.AddMenuItem("Test notification", "")
		exit := systray.AddMenuItem("Quit", "")
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		results := make(chan profiles, 1)
		busy := false
		check := func(force bool) {
			if !busy {
				busy = true
				go func() { results <- m.poll(force) }()
			}
		}
		check(false)
		count := 0
		for {
			select {
			case <-m.stop:
				systray.Quit()
				return
			case <-m.changed:
				if !busy {
					if s, err := m.load(); err == nil {
						busy = true
						results <- s
					}
				}
			case <-show.ClickedCh:
				open()
			case <-test.ClickedCh:
				go notify("Codex Usage Lens ✓")
			case <-refreshItem.ClickedCh:
				check(true)
			case <-exit.ClickedCh:
				systray.Quit()
				return
			case <-tick.C:
				if os.Remove(signal) == nil {
					open()
				}
				count++
				if count%30 == 0 {
					check(false)
				}
			case s := <-results:
				busy = false
				if len(s.Items) == 0 {
					continue
				}
				if s.Russian {
					refreshItem.SetTitle("Обновить")
					test.SetTitle("Проверить уведомления")
					exit.SetTitle("Выйти")
				} else {
					refreshItem.SetTitle("Refresh")
					test.SetTitle("Test notification")
					exit.SetTitle("Quit")
				}
				for _, p := range s.Items {
					if p.ID != s.Active {
						continue
					}
					title := p.Name
					w, label := p.Five, "5h"
					if w == nil {
						w, label = p.Week, "7d"
					}
					if !p.Stale && w != nil && w.Used != nil && w.Reset > time.Now().Unix() {
						title += fmt.Sprintf(" · %s %.0f%% · ↻ %s", label, 100-*w.Used, time.Unix(w.Reset, 0).Format("15:04"))
					} else {
						title += " · —"
					}
					status.SetTitle(title)
					systray.SetTooltip(title)
				}
			}
		}
	}, quit)
}
