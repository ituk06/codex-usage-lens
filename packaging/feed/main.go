// Run from the repository root. Never distribute the private signing key.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func read(p string) []byte { b, e := os.ReadFile(p); must(e); return b }
func main() {
	home, e := os.UserConfigDir()
	must(e)
	dir := filepath.Join(home, "Lens Release Signing")
	must(os.MkdirAll(dir, 0700))
	key := filepath.Join(dir, "desktop.ed25519")
	pub := "packaging/desktop.pub"
	enc := base64.StdEncoding
	if len(os.Args) == 2 && os.Args[1] == "init" {
		if _, e := os.Stat(pub); !os.IsNotExist(e) {
			panic("public key already exists")
		}
		pk, sk, e := ed25519.GenerateKey(rand.Reader)
		must(e)
		f, e := os.OpenFile(key, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		must(e)
		_, e = f.Write(sk)
		must(e)
		must(f.Close())
		must(os.WriteFile(pub, []byte(enc.EncodeToString(pk)+"\n"), 0644))
		return
	}
	if len(os.Args) != 3 {
		panic("usage: VERSION INSTALLER_DIR")
	}
	sk := ed25519.PrivateKey(read(key))
	pk, e := enc.DecodeString(strings.TrimSpace(string(read(pub))))
	must(e)
	hashes := map[string]string{}
	for _, name := range []string{"Windows-x64.exe", "Linux-amd64.deb", "Linux-arm64.deb"} {
		name = "Codex-Usage-Lens-" + name
		hashes[name] = fmt.Sprintf("%x", sha256.Sum256(read(filepath.Join(os.Args[2], name))))
	}
	data, e := json.Marshal(struct {
		Version string
		Hashes  map[string]string
	}{os.Args[1], hashes})
	must(e)
	sig := ed25519.Sign(sk, data)
	if !ed25519.Verify(pk, data, sig) {
		panic("wrong key")
	}
	out, e := json.Marshal(struct{ Data, Signature []byte }{data, sig})
	must(e)
	must(os.MkdirAll("docs/updates/desktop", 0755))
	must(os.WriteFile("docs/updates/desktop/stable.json", append(out, '\n'), 0644))
}
