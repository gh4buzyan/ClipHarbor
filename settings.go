package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Preferences struct {
	Folder, Quality, Lang string
	Auto, History         bool
	LastCheck             int64
}
type Tool struct {
	Name, ID string
	Ready    bool
}

var configPath string
var prefs Preferences
var maintenance string
var previews int

func loadPrefs(root string) {
	configPath = filepath.Join(root, "settings.json")
	prefs = Preferences{Folder: folder(), Quality: "best", Lang: "en", History: true}
	if b, err := os.ReadFile(configPath); err == nil {
		p := prefs
		if json.Unmarshal(b, &p) == nil && validPrefs(p) {
			prefs = p
		}
	}
	dest = prefs.Folder
}
func validPrefs(p Preferences) bool {
	return filepath.IsAbs(p.Folder) && !strings.HasPrefix(p.Folder, "\\\\") && !strings.HasPrefix(p.Folder, "//") && one(p.Quality, "best", "2160", "1080", "720", "480") && one(p.Lang, "en", "de", "hy", "ru", "fr", "es", "it", "ar")
}
func storePrefs(p Preferences) error {
	b, _ := json.MarshalIndent(p, "", "  ")
	f, e := os.CreateTemp(filepath.Dir(configPath), "settings-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	ec := f.Close()
	if e != nil {
		return e
	}
	if ec != nil {
		return ec
	}
	if e = os.Rename(f.Name(), configPath); e != nil {
		return e
	}
	prefs = p
	dest = p.Folder
	return nil
}
func available(name string) bool { _, e := exec.LookPath(name); return e == nil }
func tools() []Tool {
	return []Tool{{"FFmpeg + ffprobe", "Gyan.FFmpeg", available("ffmpeg") && available("ffprobe")}, {"Deno", "DenoLand.Deno", available("deno")}, {"yt-dlp", "yt-dlp.yt-dlp", available("yt-dlp")}}
}

// Add WinGet portable aliases to this process only, including after a fresh installation.
func addAliases() {
	if runtime.GOOS != "windows" {
		return
	}
	paths := []string{os.Getenv("PATH")}
	for _, p := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WinGet", "Links"), filepath.Join(os.Getenv("ProgramFiles"), "WinGet", "Links"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps")} {
		if filepath.IsAbs(p) {
			paths = append(paths, p)
		}
	}
	os.Setenv("PATH", strings.Join(paths, ";"))
}
func wingetArgs(action, id string) []string {
	return []string{action, "--id", id, "--exact", "--source", "winget", "--silent", "--disable-interactivity", "--accept-source-agreements", "--accept-package-agreements"}
}
func due(p Preferences, now int64) bool { return p.Auto && now-p.LastCheck >= 7*86400 }
func maintain(ctx context.Context, mode string) Result {
	mu.Lock()
	if maintenance != "" || cancel != nil || previews > 0 {
		mu.Unlock()
		return fail("Wait for the current task to finish.")
	}
	if mode == "weekly" && !due(prefs, time.Now().Unix()) {
		mu.Unlock()
		return Result{}
	}
	maintenance = "Checking tools…"
	mu.Unlock()
	defer func() { mu.Lock(); maintenance = ""; last = time.Now(); mu.Unlock() }()
	if !available("winget") {
		return fail("Install or update Microsoft App Installer from the Microsoft Store, then reopen Clip Harbor.")
	}
	var problems []string
	for _, tool := range tools() {
		action := "install"
		if tool.Ready {
			if mode == "missing" {
				continue
			}
			action = "upgrade"
		} else if mode == "weekly" {
			continue
		}
		mu.Lock()
		maintenance = "Checking " + tool.Name + "…"
		mu.Unlock()
		child, stop := context.WithTimeout(ctx, 10*time.Minute)
		c := exec.CommandContext(child, "winget", wingetArgs(action, tool.ID)...)
		quiet(c)
		e := c.Run()
		stop()
		if ctx.Err() != nil {
			return fail("Setup interrupted. Reopen Settings and check the tools.")
		}
		// WinGet reports APPINSTALLER_CLI_ERROR_UPDATE_NOT_APPLICABLE when already current.
		if e != nil && !(c.ProcessState != nil && uint32(c.ProcessState.ExitCode()) == 0x8A15002B) {
			problems = append(problems, fmt.Sprintf("%s (%v)", tool.Name, e))
		}
	}
	if len(problems) > 0 {
		return fail("WinGet could not finish for " + strings.Join(problems, ", ") + ". Check your network and App Installer. Manually installed tools may need their own updater.")
	}
	for _, tool := range tools() {
		if !tool.Ready {
			return fail(tool.Name + " is still missing from PATH. Restart Clip Harbor after installation, then check Settings.")
		}
	}
	if mode != "missing" {
		mu.Lock()
		p := prefs
		p.LastCheck = time.Now().Unix()
		e := storePrefs(p)
		mu.Unlock()
		if e != nil {
			return fail("Cannot save the update date.")
		}
	}
	return Result{Note: "All tools detected."}
}
func settingsAPI(w http.ResponseWriter, r *http.Request) {
	send := func(x any) { json.NewEncoder(w).Encode(x) }
	switch r.URL.Path {
	case "/prefs":
		mu.Lock()
		defer mu.Unlock()
		send(map[string]any{"settings": prefs, "defaultFolder": folder(), "tools": tools(), "winget": available("winget"), "due": due(prefs, time.Now().Unix())})
	case "/browse":
		send(map[string]string{"Folder": browse()})
	case "/save":
		var p Preferences
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&p) != nil || !validPrefs(p) {
			send(fail("Choose an existing local folder and valid defaults."))
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if cancel != nil || maintenance != "" || previews != 0 {
			send(fail("Save after the current task finishes."))
			return
		}
		p.Folder = filepath.Clean(p.Folder)
		f, e := os.CreateTemp(p.Folder, ".clipharbor-test-*")
		if e != nil {
			send(fail("Cannot write to that folder. Choose an existing folder you can edit."))
			return
		}
		f.Close()
		os.Remove(f.Name())
		p.LastCheck = prefs.LastCheck
		if e := storePrefs(p); e != nil {
			send(fail("Could not save settings. Check the permissions on your application data folder."))
			return
		}
		send(Result{Note: "Saved"})
	case "/missing", "/upgrade", "/weekly":
		send(maintain(r.Context(), r.URL.Path[1:]))
	}
}
func explain(problem string) string {
	lower := strings.ToLower(problem)
	for _, x := range [][2]string{{"429", "The site is limiting requests. Wait before retrying."}, {"403", "Access denied. Update yt-dlp and check if this video is public."}, {"sign in", "This video needs a login. Clip Harbor does not import cookies."}, {"private video", "The source requires permission."}, {"unsupported url", "Try the direct video page instead of a profile or search page."}, {"geo", "This video may be unavailable in your region."}, {"no space", "Free up disk space or choose another folder."}, {"permission denied", "Select a writable folder in Settings."}, {"timed out", "Check your internet connection and retry."}, {"ffmpeg", "Check FFmpeg and ffprobe in Settings."}} {
		if strings.Contains(lower, x[0]) {
			return x[1] + " " + problem
		}
	}
	return problem
}
