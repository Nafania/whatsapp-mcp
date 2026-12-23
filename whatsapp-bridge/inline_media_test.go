package main

import (
	"encoding/base64"
	"os"
	"testing"
)

func TestMaterializeInlineMedia(t *testing.T) {
	raw := []byte("\x89PNG\r\n\x1a\nhello")
	enc := base64.StdEncoding.EncodeToString(raw)
	for _, in := range []string{enc, "data:image/png;base64," + enc} {
		p, done, err := materializeInlineMedia(in, "pass.png", "")
		if err != nil || p == "" {
			t.Fatalf("err=%v p=%q", err, p)
		}
		got, _ := os.ReadFile(p)
		if string(got) != string(raw) {
			t.Fatal("content mismatch")
		}
		done()
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatal("not cleaned")
		}
	}
	if p, _, err := materializeInlineMedia("", "", ""); p != "" || err != nil {
		t.Fatal("empty should be noop")
	}
	for _, fn := range []string{"../x.png", "a/b.png", "", ".."} {
		if _, _, err := materializeInlineMedia(enc, fn, ""); err == nil {
			t.Fatalf("filename %q accepted", fn)
		}
	}
	if _, _, err := materializeInlineMedia(enc, "a.png", "/tmp/x"); err == nil {
		t.Fatal("both accepted")
	}
	if _, _, err := materializeInlineMedia("!!!", "a.png", ""); err == nil {
		t.Fatal("bad b64 accepted")
	}
}
