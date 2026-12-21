package main

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const lensVersion = "2.2.0"
const stableURL = "https://ituk06.github.io/codex-usage-lens/updates/desktop/stable.json"

//go:embed desktop.pub
var publicKey string
var installerLock sync.Mutex

type release struct {
	Version string
	Hashes  map[string]string
}

func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	if len(x) != 3 || len(y) != 3 {
		return false
	}
	cmp := 0
	for i, v := range x {
		n, e := strconv.ParseUint(v, 10, 32)
		m, f := strconv.ParseUint(y[i], 10, 32)
		if e != nil || f != nil || strconv.FormatUint(n, 10) != v {
			return false
		}
		if cmp == 0 && n != m {
			cmp = -1
			if n > m {
				cmp = 1
			}
		}
	}
	return cmp > 0
}
func installerName(system, arch string) string {
	if system == "windows" && arch == "amd64" {
		return "Codex-Usage-Lens-Windows-x64.exe"
	}
	if system == "linux" && (arch == "amd64" || arch == "arm64") {
		return "Codex-Usage-Lens-Linux-" + arch + ".deb"
	}
	return ""
}
func decodeRelease(raw []byte, key string) (release, error) {
	var signed struct{ Data, Signature []byte }
	var r release
	pk, e := base64.StdEncoding.DecodeString(strings.TrimSpace(key))
	if e != nil || len(pk) != ed25519.PublicKeySize || json.Unmarshal(raw, &signed) != nil || !ed25519.Verify(pk, signed.Data, signed.Signature) || json.Unmarshal(signed.Data, &r) != nil || !newer(r.Version, "0.0.0") {
		return release{}, fmt.Errorf("invalid feed")
	}
	return r, nil
}
func download(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", url, nil)
	if e != nil {
		return nil, e
	}
	client := http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 6 {
			return fmt.Errorf("redirect refused")
		}
		return nil
	}}
	res, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if e != nil || int64(len(data)) > limit {
		return nil, fmt.Errorf("invalid download")
	}
	return data, nil
}
func currentRelease(ctx context.Context) (release, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	raw, e := download(ctx, stableURL, 65536)
	if e != nil {
		return release{}, e
	}
	return decodeRelease(raw, publicKey)
}
func (m *manager) monitorUpdates() {
	last := ""
	for {
		if _, e := os.Stat(filepath.Join(m.dir, "manual-updates")); os.IsNotExist(e) {
			r, e := currentRelease(context.Background())
			if e == nil && newer(r.Version, lensVersion) && last != r.Version {
				if notify("Codex Usage Lens "+r.Version+" · Open Lens to update") == nil {
					last = r.Version
				}
			}
		}
		time.Sleep(time.Hour)
	}
}
func verified(r release, name string, data []byte) bool {
	return name != "" && len(data) > 0 && fmt.Sprintf("%x", sha256.Sum256(data)) == r.Hashes[name]
}
func (m *manager) updates(w http.ResponseWriter, q *http.Request) {
	if q.Method != "POST" || q.Header.Get("Origin") != "http://"+q.Host || q.Header.Get("X-Lens") != "2" {
		http.Error(w, "Forbidden", 403)
		return
	}
	var input struct{ Action, Version string }
	if json.NewDecoder(io.LimitReader(q.Body, 1024)).Decode(&input) != nil {
		http.Error(w, "Invalid", 400)
		return
	}
	flag := filepath.Join(m.dir, "manual-updates")
	var err error
	var latest string
	opened := false
	switch input.Action {
	case "status":
	case "off":
		if err = os.MkdirAll(m.dir, 0700); err == nil {
			err = os.WriteFile(flag, nil, 0600)
		}
	case "on":
		err = os.Remove(flag)
		if os.IsNotExist(err) {
			err = nil
		}
	case "check", "install":
		r, e := currentRelease(q.Context())
		if e != nil {
			http.Error(w, "Feed", 502)
			return
		}
		if newer(r.Version, lensVersion) {
			latest = r.Version
		}
		if input.Action == "install" {
			name := installerName(runtime.GOOS, runtime.GOARCH)
			if name == "" || latest == "" || latest != input.Version || !installerLock.TryLock() {
				http.Error(w, "Unavailable", 409)
				return
			}
			defer installerLock.Unlock()
			ctx, cancel := context.WithTimeout(q.Context(), 4*time.Minute)
			defer cancel()
			data, e := download(ctx, "https://github.com/ituk06/codex-usage-lens/releases/download/v"+latest+"/"+name, 64<<20)
			if e != nil || !verified(r, name, data) {
				http.Error(w, "Download", 502)
				return
			}
			dir, e := os.MkdirTemp("", "Lens-update-")
			if e != nil {
				http.Error(w, "Storage", 500)
				return
			}
			file := filepath.Join(dir, name)
			if e = os.WriteFile(file, data, 0700); e != nil {
				http.Error(w, "Storage", 500)
				return
			}
			if !m.TryLock() {
				http.Error(w, "Busy", 409)
				return
			}
			defer m.Unlock()
			c := exec.Command(file)
			if runtime.GOOS == "linux" {
				c = exec.Command("xdg-open", file)
			}
			if err = c.Start(); err == nil {
				opened = true
				go c.Wait()
			}
		}
	default:
		http.Error(w, "Invalid", 400)
		return
	}
	if err != nil {
		http.Error(w, "Update", 500)
		return
	}
	_, e := os.Stat(flag)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"version": lensVersion, "latest": latest, "auto": os.IsNotExist(e), "opened": opened})
	if opened && m.stop != nil {
		time.AfterFunc(time.Second, func() {
			select {
			case m.stop <- struct{}{}:
			default:
			}
		})
	}
}
