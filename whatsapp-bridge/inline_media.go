package main

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const maxInlineMediaBytes = 10 << 20

var errInlineMediaArgs = errors.New("Provide non-empty media_base64 and a plain filename, or media_path")

// materializeInlineMedia decodes an inline attachment into a private temp
// file the bridge itself created, so it needs no media-root validation.
// Returns "" when the request carries no inline media.
func materializeInlineMedia(b64, filename, mediaPath string) (string, func(), error) {
	noop := func() {}
	if b64 == "" && filename == "" {
		return "", noop, nil
	}
	name := strings.TrimSpace(filename)
	if b64 == "" || mediaPath != "" || name == "" || name != filepath.Base(name) ||
		name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
		return "", noop, errInlineMediaArgs
	}
	if i := strings.Index(b64, ","); strings.HasPrefix(b64, "data:") && i > 0 {
		b64 = b64[i+1:]
	}
	b64 = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, b64)
	if base64.StdEncoding.DecodedLen(len(b64)) > maxInlineMediaBytes+3 {
		return "", noop, errors.New("Attachment exceeds 10 MiB")
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(b64, "="))
	}
	if err != nil || len(data) == 0 {
		return "", noop, errors.New("Invalid media_base64")
	}
	if len(data) > maxInlineMediaBytes {
		return "", noop, errors.New("Attachment exceeds 10 MiB")
	}
	dir, err := os.MkdirTemp("", "wa-inline-")
	if err != nil {
		return "", noop, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		cleanup()
		return "", noop, err
	}
	return p, cleanup, nil
}
