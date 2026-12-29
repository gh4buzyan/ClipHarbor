package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRange(t *testing.T) {
	for s, n := range map[string]int{"01:20": 80, "02:00:01": 7201, "00:60": -1, "": -1, "-1:00": -1} {
		if seconds(s) != n {
			t.Errorf("time %q", s)
		}
	}
	raw := []byte("1\r\n00:00:01,250 --> 00:00:02,100\r\n<i>Hi</i>\r\n\r\n2\r\n00:00:02,300 --> 00:00:05,000\r\nHi\r\nA &amp; B\r\n\r\n")
	b := trimSRT(raw, 2, 4)
	if !strings.Contains(string(b), "00:00:00,000 --> 00:00:00,100") || !strings.Contains(string(b), "00:00:00,300 --> 00:00:02,000") || transcript(b, 0, 0) != "Hi A & B\n" {
		t.Fatal(string(b))
	}
	if len(trimSRT(raw, 6, 8)) != 0 {
		t.Fatal("captions outside range")
	}
}
func TestPrefs(t *testing.T) {
	root := t.TempDir()
	loadPrefs(root)
	if prefs.Auto || !prefs.History {
		t.Fatal("unexpected defaults")
	}
	p := Preferences{Folder: root, Quality: "720", Lang: "hy", Auto: true, LastCheck: 1}
	if err := storePrefs(p); err != nil {
		t.Fatal(err)
	}
	loadPrefs(root)
	if prefs != p || dest != root {
		t.Fatal("preferences lost")
	}
	if due(p, 7*86400) || !due(p, 7*86400+1) {
		t.Fatal("weekly interval")
	}
	p.Folder = "relative"
	if validPrefs(p) {
		t.Fatal("relative folder")
	}
	os.WriteFile(filepath.Join(root, "settings.json"), []byte("{"), 0600)
	loadPrefs(root)
	if prefs.Quality != "best" {
		t.Fatal("fallback")
	}
}
func TestValidation(t *testing.T) {
	for _, j := range []Job{{Link: "file:///x"}, {Link: "https://example.org", Quality: "best", Lang: "en", Mode: "video", Start: "01:00", End: "00:10"}, {Link: "https://example.org", Quality: "best", Lang: "en", Mode: "captions"}} {
		if run(context.Background(), j, false).Error == "" {
			t.Fatal("accepted invalid request")
		}
	}
	if !strings.Contains(explain("HTTP Error 429"), "limiting") {
		t.Fatal("missing advice")
	}
}
func TestMaintenance(t *testing.T) {
	prefs.Auto = false
	if r := maintain(context.Background(), "weekly"); r != (Result{}) {
		t.Fatal(r)
	}
	if due(prefs, time.Now().Unix()) {
		t.Fatal("updates not opted in")
	}
	for _, tool := range tools() {
		args := strings.Join(wingetArgs("upgrade", tool.ID), " ")
		if !strings.Contains(args, "--id "+tool.ID+" --exact --source winget") || strings.Contains(args, "--all") {
			t.Fatal(args)
		}
	}
}
