package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStable(t *testing.T) {
	for _, v := range []string{"2.1.9", "2.2.0", "2.3.0-beta", "03.0.0", "2.3.0/../", "3.0"} {
		if newer(v, lensVersion) {
			t.Fatal(v)
		}
	}
	if !newer("2.10.0", "2.9.9") {
		t.Fatal("numeric version")
	}
	pk, sk, _ := ed25519.GenerateKey(rand.Reader)
	key := base64.StdEncoding.EncodeToString(pk)
	name := installerName("linux", "arm64")
	file := []byte("deb")
	data, _ := json.Marshal(release{"2.3.0", map[string]string{name: fmt.Sprintf("%x", sha256.Sum256(file))}})
	sig := ed25519.Sign(sk, data)
	pack := func() []byte { b, _ := json.Marshal(map[string][]byte{"Data": data, "Signature": sig}); return b }
	r, e := decodeRelease(pack(), key)
	if e != nil || !verified(r, name, file) || verified(r, name, []byte("tampered")) || verified(r, installerName("linux", "amd64"), file) {
		t.Fatal("asset verification")
	}
	sig[0] ^= 1
	if _, e = decodeRelease(pack(), key); e == nil {
		t.Fatal("bad signature accepted")
	}
}
func TestPreferences(t *testing.T) {
	m := manager{dir: t.TempDir()}
	for _, a := range []string{"off", "status", "on"} {
		q := httptest.NewRequest("POST", "http://localhost/updates", strings.NewReader(`{"Action":"`+a+`"}`))
		w := httptest.NewRecorder()
		m.updates(w, q)
		if w.Code != 403 {
			t.Fatal("cross origin")
		}
		q.Header.Set("X-Lens", "2")
		q.Header.Set("Origin", "http://localhost")
		w = httptest.NewRecorder()
		m.updates(w, q)
		if w.Code != 200 || !strings.Contains(w.Body.String(), fmt.Sprintf(`"auto":%t`, a == "on")) {
			t.Fatal(w.Body.String())
		}
	}
}
