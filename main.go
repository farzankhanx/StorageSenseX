package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui
var uiFS embed.FS

const AppName = "StorageSense X"
const AppVersion = "2.0.0"
const AppAuthor = "Farzan Khan"

var (
	apiToken string
	listenAddr string
)

// ---------------------------------------------------------------- jobs

type Job struct {
	ID      string      `json:"id"`
	Title   string      `json:"title"`
	Log     []string    `json:"log"`
	Done    bool        `json:"done"`
	OK      bool        `json:"ok"`
	Started time.Time   `json:"started"`
	Result  interface{} `json:"result,omitempty"`
	mu      sync.Mutex
}

func (j *Job) Logf(s string) {
	j.mu.Lock()
	j.Log = append(j.Log, time.Now().Format("15:04:05")+"  "+s)
	j.mu.Unlock()
}

var (
	jobs   = map[string]*Job{}
	jobsMu sync.Mutex
	jobSeq int
)

func newJob(title string, fn func(j *Job) bool) *Job {
	jobsMu.Lock()
	jobSeq++
	j := &Job{ID: strconv.Itoa(jobSeq), Title: title, Started: time.Now()}
	jobs[j.ID] = j
	jobsMu.Unlock()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				j.Logf("ERROR: crash: " + toStr(r))
				j.mu.Lock()
				j.Done, j.OK = true, false
				j.mu.Unlock()
			}
		}()
		ok := fn(j)
		j.mu.Lock()
		j.Done, j.OK = true, ok
		j.mu.Unlock()
	}()
	return j
}

func toStr(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// ---------------------------------------------------------------- http helpers

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 8<<20)).Decode(v)
}

func errJSON(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	writeJSON(w, map[string]string{"error": msg})
}

func guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// block DNS-rebinding / cross-site calls
		if r.Host != listenAddr {
			errJSON(w, 403, "bad host")
			return
		}
		if r.Header.Get("X-Token") != apiToken {
			errJSON(w, 403, "bad token")
			return
		}
		h(w, r)
	}
}

// ---------------------------------------------------------------- settings

type Settings struct {
	ExpertMode bool   `json:"expertMode"`
	Language   string `json:"language"`
}

var (
	settings   Settings
	settingsMu sync.RWMutex
)

func settingsPath() string {
	return filepath.Join(appDataDir(), "settings.json")
}

func loadSettings() {
	b, err := os.ReadFile(settingsPath())
	if err == nil {
		_ = json.Unmarshal(b, &settings)
	}
}

func saveSettings() {
	_ = os.MkdirAll(appDataDir(), 0755)
	b, _ := json.MarshalIndent(settings, "", "  ")
	_ = os.WriteFile(settingsPath(), b, 0644)
}

func expert() bool {
	settingsMu.RLock()
	defer settingsMu.RUnlock()
	return settings.ExpertMode
}

// ---------------------------------------------------------------- main

func main() {
	logPath := filepath.Join(appDataDir(), "storagesense.log")
	_ = os.MkdirAll(appDataDir(), 0755)
	if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644); err == nil {
		log.SetOutput(f)
	}
	loadSettings()

	b := make([]byte, 16)
	_, _ = rand.Read(b)
	apiToken = hex.EncodeToString(b)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fatalBox("Could not start the local server: " + err.Error())
		return
	}
	listenAddr = ln.Addr().String()

	mux := http.NewServeMux()
	sub, _ := fs.Sub(uiFS, "ui")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	registerAPI(mux)

	go func() {
		if err := http.Serve(ln, mux); err != nil {
			log.Println("server:", err)
		}
	}()

	url := "http://" + listenAddr + "/?t=" + apiToken
	if os.Getenv("SSX_NOWINDOW") == "1" {
		log.SetOutput(os.Stderr)
		log.Println("URL:", url)
		select {}
	}
	openWindow(url) // blocks until window closed
}

// ---------------------------------------------------------------- API

func registerAPI(mux *http.ServeMux) {
	h := func(p string, f http.HandlerFunc) { mux.HandleFunc(p, guard(f)) }

	h("/api/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]interface{}{
			"app": AppName, "version": AppVersion, "author": AppAuthor, "sys": sysInfo(), "drives": getDrives(),
			"admin": isAdmin(), "settings": settings,
		})
	})
	h("/api/quickwins", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, quickWins())
	})
	h("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var req struct {
				ExpertMode *bool   `json:"expertMode"`
				Language   *string `json:"language"`
			}
			if err := readJSON(r, &req); err != nil {
				errJSON(w, 400, err.Error())
				return
			}
			settingsMu.Lock()
			if req.ExpertMode != nil {
				settings.ExpertMode = *req.ExpertMode
			}
			if req.Language != nil && len(*req.Language) <= 8 {
				settings.Language = *req.Language
			}
			s := settings
			settingsMu.Unlock()
			saveSettings()
			appsMu.Lock()
			for _, a := range appsCache {
				a.Locked = a.Essential && !s.ExpertMode
			}
			appsMu.Unlock()
		}
		writeJSON(w, settings)
	})
	h("/api/url", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ URL string }
		_ = readJSON(r, &req)
		if !allowedURL(req.URL) {
			errJSON(w, 400, "link not allowed")
			return
		}
		openURL(req.URL)
		writeJSON(w, map[string]bool{"ok": true})
	})
	h("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"ok": true})
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
	})

	// ---- storage
	h("/api/scan/start", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Path string }
		if err := readJSON(r, &req); err != nil || req.Path == "" {
			errJSON(w, 400, "path is required")
			return
		}
		if err := startScan(req.Path); err != nil {
			errJSON(w, 400, err.Error())
			return
		}
		writeJSON(w, scanStatus())
	})
	h("/api/scan/stop", func(w http.ResponseWriter, r *http.Request) {
		stopScan()
		writeJSON(w, scanStatus())
	})
	h("/api/scan/status", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, scanStatus()) })
	h("/api/scan/dir", func(w http.ResponseWriter, r *http.Request) {
		res, err := listDir(r.URL.Query().Get("path"))
		if err != nil {
			errJSON(w, 400, err.Error())
			return
		}
		writeJSON(w, res)
	})
	h("/api/scan/top", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, topFiles()) })
	h("/api/scan/types", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, typeStats()) })

	h("/api/delete", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Paths []string `json:"paths"`
			Mode  string   `json:"mode"` // recycle | permanent | force
		}
		if err := readJSON(r, &req); err != nil || len(req.Paths) == 0 {
			errJSON(w, 400, "paths are required")
			return
		}
		for _, p := range req.Paths {
			if why := protectedReason(p); why != "" {
				errJSON(w, 400, "This item is protected and cannot be deleted: "+p+" ("+why+")")
				return
			}
		}
		j := newJob("Delete ("+req.Mode+") — "+strconv.Itoa(len(req.Paths))+" item", func(j *Job) bool {
			return deletePaths(req.Paths, req.Mode, j)
		})
		writeJSON(w, j)
	})
	h("/api/open", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Path string }
		_ = readJSON(r, &req)
		openInExplorer(req.Path)
		writeJSON(w, map[string]bool{"ok": true})
	})
	h("/api/job", func(w http.ResponseWriter, r *http.Request) {
		jobsMu.Lock()
		j := jobs[r.URL.Query().Get("id")]
		jobsMu.Unlock()
		if j == nil {
			errJSON(w, 404, "job not found")
			return
		}
		j.mu.Lock()
		defer j.mu.Unlock()
		writeJSON(w, j)
	})

	// ---- apps
	h("/api/apps", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("refresh") == "1" {
			refreshApps()
		}
		writeJSON(w, appsSnapshot())
	})
	h("/api/apps/uninstall", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID   string `json:"id"`
			Mode string `json:"mode"` // normal | force
		}
		if err := readJSON(r, &req); err != nil {
			errJSON(w, 400, err.Error())
			return
		}
		a := findApp(req.ID)
		if a == nil {
			errJSON(w, 404, "app not found — please refresh")
			return
		}
		if a.Essential && !expert() {
			errJSON(w, 400, "This is an essential system/driver component (locked). Turn on Expert Mode in Settings to remove it.")
			return
		}
		cp := *a
		j := newJob(map[bool]string{true: "Force Remove: ", false: "Uninstall: "}[req.Mode == "force"]+a.Name, func(j *Job) bool {
			ok := uninstallApp(&cp, req.Mode, j)
			if ok {
				removeAppFromCache(cp.ID)
			}
			return ok
		})
		writeJSON(w, j)
	})

	// ---- leftovers
	h("/api/leftovers", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("refresh") == "1" {
			refreshLeftovers()
		}
		writeJSON(w, leftoversSnapshot())
	})

	// ---- drivers
	h("/api/drivers", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("refresh") == "1" {
			refreshDrivers()
		}
		writeJSON(w, driversSnapshot())
	})

	// ---- cleaner
	h("/api/cleaner", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("refresh") == "1" {
			refreshCleaner()
		}
		writeJSON(w, cleanerSnapshot())
	})
	h("/api/cleaner/clean", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			IDs []string `json:"ids"`
		}
		if err := readJSON(r, &req); err != nil || len(req.IDs) == 0 {
			errJSON(w, 400, "select at least one item")
			return
		}
		j := newJob("Cleaner — "+strconv.Itoa(len(req.IDs))+" category", func(j *Job) bool {
			return runCleaner(req.IDs, j)
		})
		writeJSON(w, j)
	})

	// ---- startup + speed
	h("/api/startup", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, startupItems())
	})
	h("/api/startup/set", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     string `json:"id"`
			Enable bool   `json:"enable"`
		}
		if err := readJSON(r, &req); err != nil {
			errJSON(w, 400, err.Error())
			return
		}
		if err := setStartup(req.ID, req.Enable); err != nil {
			errJSON(w, 400, err.Error())
			return
		}
		writeJSON(w, startupItems())
	})
	h("/api/speed/status", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, speedStatus()) })
	h("/api/speed/run", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Action string `json:"action"`
		}
		if err := readJSON(r, &req); err != nil {
			errJSON(w, 400, err.Error())
			return
		}
		title, ok := speedActions[req.Action]
		if !ok {
			errJSON(w, 400, "unknown action")
			return
		}
		j := newJob(title, func(j *Job) bool { return runSpeedAction(req.Action, j) })
		writeJSON(w, j)
	})
}

var speedActions = map[string]string{
	"flushdns":        "DNS cache flush",
	"freeram":         "Free up RAM (trim working sets)",
	"power_high":      "Power plan: High Performance",
	"power_ultimate":  "Power plan: Ultimate Performance",
	"power_balanced":  "Power plan: Balanced",
	"hiber_off":       "Turn off hibernation (remove hiberfil.sys)",
	"hiber_on":        "Hibernation on",
	"optimize":        "Drive optimize (SSD TRIM / HDD defrag)",
	"sfc":             "System files repair (SFC)",
	"dism":            "Windows image repair (DISM)",
	"restartexplorer": "Explorer restart",
	"storagesense":    "Windows component cleanup (DISM StartComponentCleanup)",
}

// ---------------------------------------------------------------- shared helpers

func normName(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func sortBySizeDesc[T any](xs []T, size func(T) int64) {
	sort.SliceStable(xs, func(i, k int) bool { return size(xs[i]) > size(xs[k]) })
}

// dirSize walks a folder and returns total bytes, file count and newest mtime.
// limit caps the number of entries visited (0 = no limit).
func dirSize(root string, limit int) (int64, int, time.Time) {
	var total int64
	var n int
	var newest time.Time
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 && p != root {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			if info, e := d.Info(); e == nil {
				total += info.Size()
				if info.ModTime().After(newest) {
					newest = info.ModTime()
				}
			}
			n++
			if limit > 0 && n >= limit {
				return fs.SkipAll
			}
		}
		return nil
	})
	return total, n, newest
}
