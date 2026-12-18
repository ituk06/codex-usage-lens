package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindows(t *testing.T) {
	v := 35.0
	p := profile{Five: &window{Minutes: 300, Reset: 100, Used: &v}}
	update(&p, bucket{Primary: &window{Minutes: 10080, Reset: 500000, Used: &v}, Secondary: &window{Minutes: 300, Reset: 200, Used: &v}}, 101)
	if p.Five.Reset != 200 || p.Week.Reset != 500000 || p.Renewed != 200 || p.Stale {
		t.Fatal(p)
	}
	update(&p, bucket{Primary: p.Week}, 120)
	if p.Five != nil || p.Week == nil || p.Stale {
		t.Fatal(p)
	}
}
func TestManager(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	stub := `#!/bin/sh
if [ "$1" = login ];then exit 0;fi
while read -r line;do
case "$line" in
 *initialize\"*) echo '{"id":1,"result":{}}';;
 *account/read*) echo '{"id":2,"result":{"account":{"email":"demo@example.test"}}}';;
 *rateLimits*) echo '{"id":3,"result":{"rateLimits":{"primary":{"usedPercent":45,"windowDurationMins":300,"resetsAt":2000000000}}}}';;
esac
done`
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(stub), 0700); err != nil {
		t.Fatal(err)
	}
	m := manager{dir: filepath.Join(dir, "state"), root: dir}
	call := func(action, key string, code int) profiles {
		q := httptest.NewRequest("POST", "http://localhost/profiles", strings.NewReader(`{"Action":"`+action+`","ID":"`+key+`","Name":"Demo"}`))
		q.Header.Set("X-Lens", "2")
		if action != "forbidden" {
			q.Header.Set("Origin", "http://localhost")
		}
		w := httptest.NewRecorder()
		m.handle(w, q)
		if w.Code != code {
			t.Fatalf("%s %d: %s", action, w.Code, w.Body.String())
		}
		var s profiles
		if code == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil {
				t.Fatal(err)
			}
		}
		return s
	}
	call("forbidden", "", 403)
	call("select", "missing", 404)
	s := call("add", "", 200)
	if len(s.Items) != 2 || s.Items[1].Five == nil || s.Items[1].Stale {
		t.Fatal(s)
	}
	key := s.Items[1].ID
	call("select", key, 200)
	s = call("list", "", 200)
	if s.Active != key || len(s.History) != 1 || time.Now().Unix()-s.History[0].At > 5 {
		t.Fatal(s)
	}
	sessions := filepath.Join(m.home(key), "sessions")
	os.MkdirAll(sessions, 0700)
	os.WriteFile(filepath.Join(sessions, "demo.jsonl"), []byte(`{"timestamp":"2026-01-01T01:00:00Z","type":"event_msg","payload":{"type":"task_started"}}`), 0600)
	r := m.dashboard(dir)
	if len(r.Events) != 1 || r.Names[r.Events[0].Owner] != "Demo" {
		t.Fatal("missing profile statistics")
	}
	os.WriteFile(filepath.Join(dir, "codex"), []byte("#!/bin/sh\nexit 1"), 0700)
	call("select", "default", 401)
	if call("list", "", 200).Active != key {
		t.Fatal("failed switch changed selection")
	}
}
