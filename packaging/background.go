package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func powershell(script string) *exec.Cmd {
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", script)
	hideConsole(c)
	return c
}

// Only the local environment or platform installation determines the executable.
// The HTTP client never supplies paths or command lines.
func desktop(home string) error {
	exe := os.Getenv("LENS_CODEX_DESKTOP")
	if exe == "" {
		if runtime.GOOS == "windows" {
			out, e := powershell(`$p=Get-AppxPackage -Name OpenAI.Codex | Select-Object -First 1; if ($p) { [Console]::OutputEncoding=[Text.Encoding]::UTF8; Join-Path $p.InstallLocation 'app\Codex.exe' }`).Output()
			if e != nil {
				return e
			}
			exe = strings.TrimSpace(string(out))
		} else {
			var e error
			exe, e = exec.LookPath("codex-desktop")
			if e != nil {
				return e
			}
		}
	}
	if !filepath.IsAbs(exe) {
		return fmt.Errorf("desktop path missing")
	}
	c := exec.Command(exe)
	profileEnv(c, home)
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait()
	return nil
}

func notify(message string) error {
	if runtime.GOOS == "windows" {
		c := powershell(`$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
$n=New-Object System.Windows.Forms.NotifyIcon
try {
$n.Icon=[System.Drawing.SystemIcons]::Information
$n.Visible=$true
$n.ShowBalloonTip(7000,'Codex Usage Lens',$env:LENS_MESSAGE,[System.Windows.Forms.ToolTipIcon]::Info)
Start-Sleep -Seconds 8
} finally {$n.Dispose()}`)
		c.Env = append(os.Environ(), "LENS_MESSAGE="+message)
		return c.Run()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "notify-send", "--icon=codex-usage-lens", "--", "Codex Usage Lens", message).Run()
}

func alerts(s *profiles, now int64) []string {
	var out []string
	if s.Threshold == 0 {
		return nil
	}
	for i := range s.Items {
		p := &s.Items[i]
		if p.Stale || now-p.Checked > 360 {
			continue
		}
		for j, w := range []*window{p.Five, p.Week} {
			if w == nil || w.Used == nil || w.Reset <= now {
				continue
			}
			label := []string{"5h", "7d"}[j]
			if s.Russian {
				label = []string{"5 ч", "7 д"}[j]
			}
			left := 100 - *w.Used
			prefix := fmt.Sprintf("%s · %s", p.Name, label)
			if p.Previous[j] > 0 && p.Previous[j] <= now && w.Reset > p.Previous[j] {
				msg := "limit reset"
				if s.Russian {
					msg = "лимит обновлён"
				}
				out = append(out, prefix+" · "+msg)
			}
			p.Previous[j] = w.Reset
			if left <= float64(s.Threshold) && p.Warned[j] != w.Reset {
				msg := "remaining"
				if s.Russian {
					msg = "осталось"
				}
				out = append(out, fmt.Sprintf("%s · %s %.0f%% · ↻ %s", prefix, msg, left, time.Unix(w.Reset, 0).Format("15:04")))
				p.Warned[j] = w.Reset
			}
		}
	}
	return out
}
func (m *manager) persist(s profiles) error {
	messages := alerts(&s, time.Now().Unix())
	if err := m.save(s); err != nil {
		return err
	}
	if len(messages) > 0 {
		go notify(strings.Join(messages, "\n"))
	}
	return nil
}
func (m *manager) poll(force bool) profiles {
	if !m.TryLock() {
		return profiles{}
	}
	defer m.Unlock()
	s, err := m.load()
	if err != nil || !s.Available {
		return s
	}
	now := time.Now().Unix()
	changed := false
	for i := range s.Items {
		p := &s.Items[i]
		if force || now-p.Checked >= 290 || p.Five != nil && p.Five.Reset <= now && p.Checked < p.Five.Reset || p.Week != nil && p.Week.Reset <= now && p.Checked < p.Week.Reset {
			refresh(m.home(p.ID), p)
			changed = true
		}
	}
	if changed {
		m.persist(s)
	}
	return s
}
