package main

import (
	"bufio"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed profiles.html
var panel []byte

type window struct {
	Used    *float64 `json:"usedPercent"`
	Minutes int      `json:"windowDurationMins"`
	Reset   int64    `json:"resetsAt"`
}
type bucket struct{ Primary, Secondary *window }
type profile struct {
	Previous, Warned [2]int64
	ID, Name, Email  string
	Five, Week       *window
	Checked          int64
	Stale            bool
	Renewed          int64
}
type change struct {
	At int64
	ID string
}
type profiles struct {
	Threshold int
	Russian   bool
	Items     []profile
	Active    string
	History   []change
	Available bool
}
type manager struct {
	sync.Mutex
	dir, root string
	stop      chan struct{}
	changed   chan struct{}
}

var validID = regexp.MustCompile("^[A-Za-z0-9_-]{20,64}$")

func (m *manager) home(k string) string {
	if k == "default" {
		return m.root
	}
	return filepath.Join(m.dir, "profiles", k)
}
func (m *manager) load() (profiles, error) {
	var s profiles
	b, e := os.ReadFile(filepath.Join(m.dir, "profiles.json"))
	if os.IsNotExist(e) {
		s.Items = []profile{{ID: "default", Name: "Codex", Stale: true}}
		s.Active = "default"
	} else if e != nil || json.Unmarshal(b, &s) != nil {
		return s, errors.New("cannot read profiles")
	}
	for _, p := range s.Items {
		if p.ID != "default" && !validID.MatchString(p.ID) {
			return s, errors.New("invalid profile")
		}
	}
	_, _, err := cli()
	s.Available = err == nil
	return s, nil
}
func (m *manager) save(s profiles) error {
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(m.dir, "state-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(s)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(m.dir, "profiles.json"))
}
func cli() (string, []string, error) {
	exe, e := exec.LookPath("codex")
	if runtime.GOOS == "windows" && e == nil && strings.HasSuffix(strings.ToLower(exe), ".cmd") {
		script := filepath.Join(filepath.Dir(exe), "node_modules", "@openai", "codex", "bin", "codex.js")
		if _, err := os.Stat(script); err != nil {
			return "", nil, err
		}
		node, err := exec.LookPath("node.exe")
		return node, []string{script}, err
	}
	return exe, nil, e
}
func command(ctx context.Context, home string, args ...string) (*exec.Cmd, error) {
	exe, prefix, e := cli()
	if e != nil {
		return nil, e
	}
	c := exec.CommandContext(ctx, exe, append(prefix, args...)...)
	profileEnv(c, home)
	return c, nil
}
func profileEnv(c *exec.Cmd, home string) {
	c.Dir, _ = os.UserHomeDir()
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		switch strings.ToUpper(key) {
		case "CODEX_HOME", "OPENAI_API_KEY", "CODEX_API_KEY", "CODEX_ACCESS_TOKEN":
			continue
		}
		c.Env = append(c.Env, v)
	}
	c.Env = append(c.Env, "CODEX_HOME="+home)
}
func launch(home string) error {
	c, e := command(context.Background(), home)
	if e != nil {
		return e
	}
	if runtime.GOOS == "windows" {
		return newConsole(c)
	} else {
		term, e := exec.LookPath("x-terminal-emulator")
		if e != nil {
			term, e = exec.LookPath("xterm")
			if e != nil {
				return e
			}
		}
		t := exec.Command(term, append([]string{"-e"}, c.Args...)...)
		t.Env = c.Env
		t.Dir = c.Dir
		c = t
	}
	if e = c.Start(); e != nil {
		return e
	}
	go c.Wait()
	return nil
}
func update(p *profile, limits bucket, now int64) {
	old := p.Five
	p.Five = nil
	p.Week = nil
	for _, w := range []*window{limits.Primary, limits.Secondary} {
		if w == nil || w.Used == nil || w.Reset <= 0 {
			continue
		}
		v := math.Max(0, math.Min(100, *w.Used))
		w.Used = &v
		if w.Minutes == 300 {
			p.Five = w
		} else if w.Minutes >= 8640 && w.Minutes <= 11520 {
			p.Week = w
		}
	}
	if p.Five != nil && old != nil && old.Reset <= now && p.Five.Reset > now {
		p.Renewed = p.Five.Reset
	}
	p.Checked = now
	p.Stale = p.Five == nil && p.Week == nil
}
func refresh(home string, p *profile) bool {
	p.Stale = true
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	c, err := command(ctx, home, "app-server")
	if err != nil {
		return false
	}
	hideConsole(c)
	in, err := c.StdinPipe()
	if err != nil {
		return false
	}
	out, err := c.StdoutPipe()
	if err != nil {
		return false
	}
	if c.Start() != nil {
		return false
	}
	defer func() { in.Close(); cancel(); c.Wait() }()
	send := json.NewEncoder(in)
	scan := bufio.NewScanner(out)
	scan.Buffer(make([]byte, 4096), 4<<20)
	request := func(n int, method string, params any, dst any) bool {
		if send.Encode(map[string]any{"method": method, "id": n, "params": params}) != nil {
			return false
		}
		for scan.Scan() {
			var msg struct {
				ID     *int
				Result json.RawMessage
			}
			if json.Unmarshal(scan.Bytes(), &msg) == nil && msg.ID != nil && *msg.ID == n {
				return len(msg.Result) > 0 && json.Unmarshal(msg.Result, dst) == nil
			}
		}
		return false
	}
	if !request(1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "codex_usage_lens", "version": lensVersion}}, new(any)) {
		return false
	}
	send.Encode(map[string]string{"method": "initialized"})
	var info struct{ Account *struct{ Email string } }
	if !request(2, "account/read", map[string]bool{"refreshToken": false}, &info) || info.Account == nil || info.Account.Email == "" {
		return false
	}
	if p.Email != info.Account.Email {
		p.Email = info.Account.Email
		p.Warned = [2]int64{}
		p.Previous = [2]int64{}
		p.Five = nil
		p.Week = nil
		p.Renewed = 0
	}
	var res struct {
		RateLimits          bucket
		RateLimitsByLimitId map[string]bucket
	}
	if request(3, "account/rateLimits/read", struct{}{}, &res) {
		b, ok := res.RateLimitsByLimitId["codex"]
		if !ok {
			b = res.RateLimits
		}
		update(p, b, time.Now().Unix())
	}
	return true
}
func (m *manager) dashboard(store string) result {
	s, err := m.load()
	r := scan(m.root, store)
	if err != nil {
		return r
	}
	for _, p := range s.Items {
		if p.ID == "default" {
			continue
		}
		sub := scan(m.home(p.ID), filepath.Join(m.dir, "profiles", p.ID, "lens-metadata"))
		key := id("profile/" + p.ID)
		r.Names[key] = p.Name
		offset := 0
		for _, e := range r.Events {
			offset = max(offset, e.File)
		}
		for _, e := range sub.Events {
			e.File += offset
			e.Owner = key
			r.Events = append(r.Events, e)
		}
		r.Skipped += sub.Skipped
	}
	return r
}
func (m *manager) handle(w http.ResponseWriter, q *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if q.Method != "POST" || q.Header.Get("Origin") != "http://"+q.Host || q.Header.Get("X-Lens") != "2" {
		http.Error(w, "Forbidden", 403)
		return
	}
	var input struct {
		Action, ID, Name string
		Threshold        int
		Russian          bool
	}
	if json.NewDecoder(io.LimitReader(q.Body, 2048)).Decode(&input) != nil {
		http.Error(w, "Invalid input", 400)
		return
	}
	if input.Action == "quit" && m.stop != nil {
		json.NewEncoder(w).Encode(struct{}{})
		select {
		case m.stop <- struct{}{}:
		default:
		}
		return
	}
	if input.Action != "list" {
		if !m.TryLock() {
			http.Error(w, "Busy", 409)
			return
		}
		defer m.Unlock()
	}
	s, err := m.load()
	if err != nil {
		http.Error(w, "Storage", 500)
		return
	}
	var target *profile
	for i := range s.Items {
		if s.Items[i].ID == input.ID {
			target = &s.Items[i]
		}
	}
	name := strings.TrimSpace(input.Name)
	switch input.Action {
	case "list":
		json.NewEncoder(w).Encode(s)
		return
	case "add":
		if len(name) == 0 || len(name) > 120 || len(s.Items) >= 32 {
			http.Error(w, "Name", 400)
			return
		}
		p := profile{ID: rand.Text(), Name: name, Stale: true}
		home := m.home(p.ID)
		if os.MkdirAll(home, 0700) != nil {
			http.Error(w, "Storage", 500)
			return
		}
		ctx, cancel := context.WithTimeout(q.Context(), 5*time.Minute)
		defer cancel()
		c, e := command(ctx, home, "login")
		if e != nil {
			http.Error(w, "CLI", 503)
			return
		}
		hideConsole(c)
		if c.Run() != nil {
			http.Error(w, "Login", 401)
			return
		}
		refresh(home, &p)
		s.Items = append(s.Items, p)
	case "refresh":
		for i := range s.Items {
			if q.Context().Err() != nil {
				return
			}
			refresh(m.home(s.Items[i].ID), &s.Items[i])
		}
	case "settings":
		switch input.Threshold {
		case 0, 5, 10, 20, 30:
		default:
			http.Error(w, "Threshold", 400)
			return
		}
		s.Threshold = input.Threshold
		s.Russian = input.Russian
	case "select", "launch", "desktop", "rename":
		if target == nil {
			http.Error(w, "Profile", 404)
			return
		}
		if input.Action == "rename" {
			if len(name) == 0 || len(name) > 120 {
				http.Error(w, "Name", 400)
				return
			}
			target.Name = name
		} else {
			if !refresh(m.home(target.ID), target) {
				http.Error(w, "Login", 401)
				return
			}
			if input.Action == "desktop" && desktop(m.home(target.ID)) != nil {
				http.Error(w, "Desktop", 503)
				return
			}
			if input.Action == "launch" && launch(m.home(target.ID)) != nil {
				http.Error(w, "Terminal", 502)
				return
			}
			if s.Active != target.ID {
				s.Active = target.ID
				s.History = append(s.History, change{time.Now().Unix(), s.Active})
			}
		}
	default:
		http.Error(w, "Unknown", 400)
		return
	}
	if m.persist(s) != nil {
		http.Error(w, "Storage", 500)
		return
	}
	select {
	case m.changed <- struct{}{}:
	default:
	}
	json.NewEncoder(w).Encode(s)
}
