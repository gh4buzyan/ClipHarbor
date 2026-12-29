package main

import (
	"bufio"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui.html
var page []byte

type Job struct {
	Link, Quality, Mode, Lang, Start, End string
	Subs, Text                            bool
}
type Entry struct{ Name, Date, Note string }
type Result struct {
	Title, Thumbnail                    string
	Duration, Filesize, Filesize_approx float64
	Error, Note, Name                   string
}

var dest = folder()
var history []Entry
var file string
var mu sync.Mutex
var cancel context.CancelFunc
var last = time.Now()
var progress string

func update(s string)     { mu.Lock(); progress = s; mu.Unlock() }
func number(s string) int { n, _ := strconv.Atoi(s); return n }

var stamp = regexp.MustCompile(`^\d{1,3}:[0-5]\d(:[0-5]\d)?$`)

func seconds(s string) int {
	if !stamp.MatchString(s) {
		return -1
	}
	n := 0
	for _, p := range strings.Split(s, ":") {
		n = n*60 + number(p)
	}
	return n
}
func fail(s string) Result { return Result{Error: s} }

var tags = regexp.MustCompile("<[^>]+>")

func transcript(b []byte, lo, hi int) string {
	var a []string
	last := ""
	for _, block := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n\n") {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 3 || !strings.Contains(lines[1], " --> ") {
			continue
		}
		t := strings.Split(lines[1], " --> ")
		if len(t) != 2 || len(t[0]) < 8 || len(t[1]) < 8 {
			continue
		}
		if hi > 0 && (seconds(t[0][:8]) >= hi || seconds(t[1][:8]) < lo) {
			continue
		}
		for _, l := range lines[2:] {
			s := strings.TrimSpace(html.UnescapeString(tags.ReplaceAllString(l, "")))
			if s != "" && s != last {
				a = append(a, s)
				last = s
			}
		}
	}
	return strings.Join(a, " ") + "\n"
}
func run(ctx context.Context, j Job, preview bool) Result {
	u, e := url.Parse(j.Link)
	if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return fail("Use a full https:// video link.")
	}
	if !one(j.Mode, "video", "audio", "captions") || !one(j.Quality, "best", "2160", "1080", "720", "480") || !one(j.Lang, "en", "de", "hy", "ru", "fr", "es", "it", "ar") {
		return fail("Check the output options.")
	}
	clip := j.Start != "" || j.End != ""
	lo, hi := seconds(j.Start), seconds(j.End)
	if clip && (lo < 0 || hi <= lo) {
		return fail("Use mm:ss or hh:mm:ss. End must be after start.")
	}
	if j.Mode == "captions" && !j.Subs && !j.Text {
		return fail("Choose subtitles or transcript.")
	}
	args := []string{"--ignore-config", "--no-playlist", "-I", "1", "--encoding", "utf-8", "--no-color", "--newline", "--socket-timeout", "20", "--retries", "2", "--windows-filenames"}
	if j.Mode == "audio" {
		args = append(args, "-f", "ba/b")
	} else if j.Quality != "best" {
		args = append(args, "-S", "res:"+j.Quality)
	}
	if preview {
		args = append(args, "--simulate", "--print", "%(.{title,thumbnail,duration,filesize,filesize_approx})j")
	} else {
		if _, e := os.Stat(dest); e != nil && dest != folder() {
			return fail("Folder unavailable. Choose a new location in Settings.")
		}
		if e := os.MkdirAll(dest, 0755); e != nil {
			return fail(e.Error())
		}
		if _, err := exec.LookPath("ffmpeg"); err != nil {
			return fail("FFmpeg is missing. Open Settings and install missing tools.")
		}
	}
	tmp := ""
	if !preview {
		tmp, e = os.MkdirTemp(dest, ".clipharbor-")
		if e != nil {
			return fail(e.Error())
		}
		defer os.RemoveAll(tmp)
		suffix := ""
		if clip {
			suffix = fmt.Sprintf(" [%d-%ds]", lo, hi)
		}
		if j.Mode == "audio" {
			suffix += " [audio]"
		} else if j.Mode == "video" {
			suffix += " [" + j.Quality + "]"
		}
		args = append(args, "-P", dest, "-o", "%(title).85s [%(id).32s]"+suffix+".%(ext)s", "--no-overwrites", "--progress", "--no-simulate", "--print", "after_move:FILE:%(filepath)s")
		if j.Mode == "audio" {
			args = append(args, "-x", "--audio-format", "mp3", "--audio-quality", "192K")
		}
		if j.Mode == "captions" {
			args = append(args, "--skip-download", "--print", "video:FILE:%(filename)s")
		} else if clip {
			args = append(args, "--download-sections", fmt.Sprintf("*%d-%d", lo, hi), "--force-keyframes-at-cuts")
		}
		if j.Subs || j.Text {
			args = append(args, "--write-subs", "--write-auto-subs", "--sub-langs", j.Lang+","+j.Lang+"-orig,"+j.Lang+"-[A-Z]{2}", "--sub-format", "srt/vtt/best", "--convert-subs", "srt", "-P", "subtitle:"+tmp, "-o", "subtitle:track.%(ext)s")
		}
	}
	c := exec.CommandContext(ctx, "yt-dlp", append(args, "--", j.Link)...)
	quiet(c)
	c.Cancel = func() error { return kill(c) }
	c.WaitDelay = time.Second * 3
	pipe, err := c.StdoutPipe()
	if err != nil {
		return fail(err.Error())
	}
	c.Stderr = c.Stdout
	if err = c.Start(); err != nil {
		return fail("Cannot start yt-dlp. Open Settings and install missing tools.")
	}
	sc := bufio.NewScanner(pipe)
	sc.Buffer(make([]byte, 8192), 8<<20)
	var res Result
	var path, problem string
	for sc.Scan() {
		s := strings.TrimSpace(sc.Text())
		switch {
		case preview && strings.HasPrefix(s, "{"):
			json.Unmarshal(sc.Bytes(), &res)
		case strings.HasPrefix(s, "FILE:"):
			path = s[5:]
		case strings.HasPrefix(s, "ERROR:"):
			problem = s
		case !preview && strings.HasPrefix(s, "[download]") && strings.Contains(s, "%"):
			update(strings.TrimSpace(s[10:]))
		case !preview && strings.HasPrefix(s, "[Merger]"):
			update("Merging audio and video...")
		case !preview && strings.HasPrefix(s, "[ExtractAudio]"):
			update("Converting to MP3...")
		}
	}
	if sc.Err() != nil {
		pipe.Close()
	}
	err = c.Wait()
	if ctx.Err() != nil {
		return fail("Canceled or timed out.")
	}
	if err != nil {
		if problem == "" {
			problem = "Download failed. Check the link, availability and yt-dlp version."
		}
		return fail(explain(problem))
	}
	if preview {
		if res.Title == "" {
			return fail("Preview unavailable. Try downloading directly.")
		}
		return res
	}
	if path == "" {
		return fail("No output path returned. Check that the link points to a single video.")
	}
	base := filepath.Join(dest, filepath.Base(strings.TrimSuffix(path, filepath.Ext(path))))
	if j.Mode != "captions" {
		if _, e = os.Stat(path); e != nil {
			return fail("No media file found.")
		}
		res.Name = filepath.Base(path)
	}
	if j.Subs || j.Text {
		entries, _ := os.ReadDir(tmp)
		var data []byte
		for _, f := range entries {
			if strings.HasSuffix(f.Name(), ".srt") {
				data, _ = os.ReadFile(filepath.Join(tmp, f.Name()))
				if f.Name() == "track."+j.Lang+".srt" {
					break
				}
			}
		}
		if len(data) == 0 {
			res.Note = "No matching captions returned. Try another language."
		} else {
			base += "." + j.Lang
			save := func(ext string, b []byte) {
				f, e := os.OpenFile(base+ext, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
				if os.IsExist(e) {
					res.Note = "Existing text files kept."
					e = nil
				} else if e == nil {
					_, e = f.Write(b)
					f.Close()
				}
				if e != nil {
					res.Note = e.Error()
				} else if res.Name == "" {
					res.Name = filepath.Base(base + ext)
				}
			}
			if clip {
				data = trimSRT(data, lo, hi)
			}
			if j.Subs {
				if len(data) > 0 {
					save(".srt", data)
				} else {
					res.Note = "No captions in this range."
				}
			}
			if j.Text {
				if clip {
					lo, hi = 0, 0
				}
				s := transcript(data, lo, hi)
				if len(s) > 1 {
					save(".txt", []byte(s))
				} else {
					res.Note = "No text in this range."
				}
			}
		}
	}
	if res.Name == "" {
		return fail(res.Note)
	}
	return res
}
func one(s string, opts ...string) bool {
	for _, v := range opts {
		if s == v {
			return true
		}
	}
	return false
}
func tm(ms int) string {
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}
func trimSRT(data []byte, lo, hi int) []byte {
	var b strings.Builder
	n := 0
	for _, block := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n\n") {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 3 {
			continue
		}
		t := strings.Split(lines[1], " --> ")
		if len(t) != 2 || len(t[0]) < 12 || len(t[1]) < 12 {
			continue
		}
		ms := func(s string) int { return seconds(s[:8])*1000 + number(s[9:12]) - lo*1000 }
		a, z := max(0, ms(t[0])), min((hi-lo)*1000, ms(t[1]))
		if z <= a {
			continue
		}
		n++
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", n, tm(a), tm(z), strings.Join(lines[2:], "\n"))
	}
	return []byte(b.String())
}
func main() {
	root, _ := os.UserConfigDir()
	root = filepath.Join(root, "ClipHarbor")
	os.MkdirAll(root, 0700)
	addAliases()
	loadPrefs(root)
	file = filepath.Join(root, "history.json")
	b, _ := os.ReadFile(file)
	json.Unmarshal(b, &history)
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return
	}
	address := l.Addr().String()
	origin := "http://" + address
	key := make([]byte, 24)
	rand.Read(key)
	token := hex.EncodeToString(key)
	go func() {
		for {
			time.Sleep(15 * time.Second)
			mu.Lock()
			if cancel == nil && maintenance == "" && time.Since(last) > 150*time.Second {
				os.Exit(0)
			}
			mu.Unlock()
		}
	}()
	launch(origin + "/#" + token)
	http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src https: data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		if r.Host != address {
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("X-Session") != token {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		send := func(x any) { json.NewEncoder(w).Encode(x) }
		mu.Lock()
		last = time.Now()
		mu.Unlock()
		switch r.URL.Path {
		case "/prefs", "/browse", "/save", "/upgrade", "/missing", "/weekly":
			settingsAPI(w, r)
		case "/status", "/clear", "/stop":
			mu.Lock()
			defer mu.Unlock()
			if r.URL.Path == "/clear" {
				history = nil
				os.Remove(file)
			}
			if r.URL.Path == "/stop" && cancel != nil {
				cancel()
			}
			send(map[string]any{"history": history, "progress": progress, "active": cancel != nil, "dest": dest, "maintenance": maintenance})
		case "/open":
			mu.Lock()
			openFolder()
			mu.Unlock()
			send(true)
		case "/preview", "/run":
			var j Job
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 20000)).Decode(&j) != nil {
				send(fail("Invalid link or options."))
				return
			}
			preview := r.URL.Path == "/preview"
			if preview {
				mu.Lock()
				if maintenance != "" {
					mu.Unlock()
					send(fail("Tool setup in progress."))
					return
				}
				previews++
				mu.Unlock()
				defer func() { mu.Lock(); previews--; mu.Unlock() }()
				ctx, end := context.WithTimeout(r.Context(), 50*time.Second)
				defer end()
				send(run(ctx, j, true))
				return
			}
			mu.Lock()
			if cancel != nil || maintenance != "" {
				mu.Unlock()
				send(fail("Another download is active."))
				return
			}
			ctx, end := context.WithCancel(r.Context())
			cancel = end
			progress = "Starting download..."
			mu.Unlock()
			res := run(ctx, j, false)
			end()
			mu.Lock()
			cancel = nil
			last = time.Now()
			if res.Name != "" && prefs.History {
				history = append([]Entry{{res.Name, time.Now().Format("02 Jan 2006  15:04"), res.Note}}, history...)
				history = history[:min(200, len(history))]
				b, _ := json.Marshal(history)
				if os.WriteFile(file, b, 0600) != nil {
					res.Note += " History could not be saved."
				}
			}
			mu.Unlock()
			send(res)
		}
	}))
}
