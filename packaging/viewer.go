// Standalone local dashboard. The build script copies the two web assets next to this file.
package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed dashboard.html
var page []byte

//go:embed languages.txt
var languages string

type event struct {
	Date      float64 `json:"date"`
	File      int     `json:"file"`
	Owner     string  `json:"owner"`
	Project   string  `json:"project"`
	Model     string  `json:"model"`
	Tokens    int64   `json:"tokens"`
	Input     int64   `json:"input"`
	Output    int64   `json:"output"`
	Cache     int64   `json:"cache"`
	Reasoning int64   `json:"reasoning"`
	Seconds   float64 `json:"seconds"`
	Turns     int     `json:"turns"`
}
type result struct {
	Events    []event           `json:"events"`
	Names     map[string]string `json:"names"`
	Languages [][]string        `json:"languages"`
	Skipped   int               `json:"skipped"`
}
type point struct {
	Start float64
	Key   string
}
type record struct {
	Timestamp time.Time
	Type      string
	Payload   struct {
		Type, Model, Cwd string
		Creator          string  `json:"creator_account_id"`
		Duration         float64 `json:"duration_ms"`
		Info             struct {
			Usage map[string]int64 `json:"total_token_usage"`
		}
	}
}

func id(s string) string {
	if s == "" {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))
}
func scan(home, store string) result {
	r := result{Events: []event{}, Names: map[string]string{}}
	for _, line := range strings.Split(strings.TrimSpace(languages), "\n") {
		r.Languages = append(r.Languages, strings.Split(strings.TrimSpace(line), "|"))
	}
	read := func(name string, v any) {
		b, err := os.ReadFile(filepath.Join(store, name))
		if os.IsNotExist(err) {
			return
		}
		if err != nil || json.Unmarshal(b, v) != nil {
			r.Skipped++
		}
	}
	var registry struct {
		Accounts []struct{ AccountID, Note, Email, DisplayName string }
	}
	var timeline struct{ Changes []point }
	read("accounts.json", &registry)
	read("statistics-timeline.json", &timeline)
	for _, a := range registry.Accounts {
		if a.AccountID != "" {
			for _, n := range []string{a.Note, a.Email, a.DisplayName, "—"} {
				if n != "" {
					r.Names[id(a.AccountID)] = n
					break
				}
			}
		}
	}
	count := 0
	for _, folder := range []string{"sessions", "archived_sessions"} {
		filepath.WalkDir(filepath.Join(home, folder), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if !os.IsNotExist(err) {
					r.Skipped++
				}
				return nil
			}
			if !d.Type().IsRegular() || filepath.Ext(path) != ".jsonl" {
				return nil
			}
			f, err := os.Open(path)
			if err != nil {
				r.Skipped++
				return nil
			}
			defer f.Close()
			count++
			prev := map[string]int64{}
			model, project, owner := "—", "—", ""
			scanner := bufio.NewScanner(f)
			scanner.Buffer(make([]byte, 65536), 128<<20)
			for scanner.Scan() {
				b := scanner.Bytes()
				h := b[:min(len(b), 200)]
				if !bytes.Contains(h, []byte("session_meta")) && !bytes.Contains(h, []byte("turn_context")) && !bytes.Contains(h, []byte("token_count")) && !bytes.Contains(h, []byte("task_started")) && !bytes.Contains(h, []byte("task_complete")) {
					continue
				}
				var row record
				if json.Unmarshal(b, &row) != nil || row.Timestamp.IsZero() {
					r.Skipped++
					continue
				}
				p := row.Payload
				if row.Type == "session_meta" || row.Type == "turn_context" {
					if row.Type == "session_meta" {
						owner = id(p.Creator)
					}
					if p.Model != "" {
						model = p.Model
					}
					if p.Cwd != "" {
						project = filepath.Base(strings.ReplaceAll(p.Cwd, "\\", "/"))
					}
					continue
				}
				if row.Type != "event_msg" {
					continue
				}
				e := event{File: count, Date: float64(row.Timestamp.UnixMilli()) / 1000, Owner: owner, Project: project, Model: model}
				i := sort.Search(len(timeline.Changes), func(i int) bool { return timeline.Changes[i].Start+978307200 > e.Date })
				if i > 0 {
					e.Owner = timeline.Changes[i-1].Key
				}
				switch p.Type {
				case "task_started":
					e.Turns = 1
				case "task_complete":
					if p.Duration <= 0 {
						continue
					}
					e.Seconds = p.Duration / 1000
				case "token_count":
					u := p.Info.Usage
					if u == nil {
						continue
					}
					if u["total_tokens"] < prev["total_tokens"] {
						prev = nil
					}
					delta := func(k string) int64 { return max(0, u[k]-prev[k]) }
					e.Tokens = delta("total_tokens")
					e.Input = delta("input_tokens")
					e.Output = delta("output_tokens")
					e.Cache = delta("cached_input_tokens")
					e.Reasoning = delta("reasoning_output_tokens")
					prev = u
					if e.Tokens == 0 {
						continue
					}
				default:
					continue
				}
				r.Events = append(r.Events, e)
			}
			if scanner.Err() != nil {
				r.Skipped++
			}
			return nil
		})
	}
	return r
}
func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	root := os.Getenv("CODEX_HOME")
	if root == "" {
		root = filepath.Join(home, ".codex")
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		base = filepath.Join(home, ".local", "share")
	}
	switch runtime.GOOS {
	case "windows":
		base = os.Getenv("LOCALAPPDATA")
	case "darwin":
		base = filepath.Join(home, "Library", "Application Support")
	}
	store := filepath.Join(base, "Codex Account Switcher")
	mgr := manager{root: root, dir: filepath.Join(base, "Codex Usage Lens")}
	page = bytes.Replace(page, []byte("</html>"), append(panel, []byte("</html>")...), 1)
	if len(os.Args) > 1 && os.Args[1] == "--check" {
		r := mgr.dashboard(store)
		var n int64
		for _, e := range r.Events {
			n += e.Tokens
		}
		fmt.Println(len(r.Names), n, r.Skipped)
		return
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	host := ln.Addr().String()
	path := "/" + rand.Text() + "/"
	url := "http://" + host + path
	var last atomic.Int64
	last.Store(time.Now().Unix())
	var lock sync.Mutex
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Host != host || (q.URL.Path != path+"updates" && q.URL.Path != path+"profiles" && (q.Method != "GET" || (q.URL.Path != path && q.URL.Path != path+"data"))) {
			http.NotFound(w, q)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		last.Store(time.Now().Unix())
		if q.URL.Path == path+"updates" {
			mgr.updates(w, q)
			return
		}
		if q.URL.Path == path+"profiles" {
			mgr.handle(w, q)
			return
		}
		if q.URL.Path == path {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		lock.Lock()
		defer lock.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mgr.dashboard(store))
	})
	go func() {
		for range time.Tick(time.Minute) {
			if len(os.Args) > 1 && os.Args[1] == "--no-browser" && time.Now().Unix()-last.Load() >= 1800 {
				server.Close()
				return
			}
		}
	}()
	fmt.Println(url)
	if len(os.Args) > 1 && os.Args[1] == "--no-browser" {
		server.Serve(ln)
		return
	}
	mgr.stop = make(chan struct{}, 1)
	mgr.changed = make(chan struct{}, 1)
	go server.Serve(ln)
	tray(&mgr, func() {
		var c *exec.Cmd
		switch runtime.GOOS {
		case "windows":
			c = exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", url)
		case "darwin":
			c = exec.Command("open", url)
		default:
			c = exec.Command("xdg-open", url)
		}
		go func() {
			if err := c.Run(); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}()
	}, func() { server.Close() })
}
