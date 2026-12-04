package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// ======================================================= Apps

type App struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Version         string `json:"version"`
	Publisher       string `json:"publisher"`
	InstallDate     string `json:"installDate"`
	InstallLocation string `json:"installLocation"`
	Uninstall       string `json:"uninstall"`
	QuietUninstall  string `json:"quietUninstall"`
	RegKey          string `json:"regKey"`
	Scope           string `json:"scope"`  // Machine | User
	Arch            string `json:"arch"`   // 64-bit | 32-bit
	Source          string `json:"source"` // Win32 | Store | Unregistered
	Size            int64  `json:"size"`
	SizeSource      string `json:"sizeSource"` // folder | registry | ""
	Hidden          bool   `json:"hidden"`
	HiddenWhy       string `json:"hiddenWhy"`
	Exe             string `json:"exe"`
	SigStatus       string `json:"sigStatus"` // Valid | NotSigned | HashMismatch | NotTrusted | ... | Pending | NoFile
	Signer          string `json:"signer"`
	Official        string `json:"official"` // official | unofficial | suspicious | unknown | pending
	Essential       bool   `json:"essential"`
	EssentialWhy    string `json:"essentialWhy"`
	Locked          bool   `json:"locked"`
	PackageFullName string `json:"packageFullName,omitempty"`
	PackageFamily   string `json:"packageFamily,omitempty"`
	MsiGUID         string `json:"msiGuid,omitempty"`
	LastUsed        string `json:"lastUsed,omitempty"`
}

var (
	appsMu      sync.Mutex
	appsCache   []*App
	appsLoading bool
	appsStage   string
	appsLoaded  time.Time
)

func refreshApps() {
	appsMu.Lock()
	if appsLoading {
		appsMu.Unlock()
		return
	}
	appsLoading = true
	appsStage = "Reading registry and Store apps…"
	appsMu.Unlock()

	go func() {
		defer func() {
			appsMu.Lock()
			appsLoading = false
			appsStage = ""
			appsLoaded = time.Now()
			appsMu.Unlock()
		}()
		list := collectApps()
		for _, a := range list {
			classifyEssential(a)
			a.Locked = a.Essential && !expert()
			if a.Official == "" {
				a.Official = "pending"
			}
		}
		appsMu.Lock()
		appsCache = list
		appsStage = "Looking for unregistered programs…"
		appsMu.Unlock()

		// unregistered programs (installed outside Settings)
		unreg := findUnregisteredPrograms(list)
		for _, a := range unreg {
			a.Official = "pending"
		}
		appsMu.Lock()
		appsCache = append(appsCache, unreg...)
		appsStage = "Checking digital signatures (Official / Unofficial)…"
		appsMu.Unlock()

		verifyAppSignatures()

		appsMu.Lock()
		appsStage = "Calculating real folder sizes…"
		appsMu.Unlock()
		computeAppSizes()
	}()
}

func appsSnapshot() map[string]interface{} {
	appsMu.Lock()
	defer appsMu.Unlock()
	out := make([]App, 0, len(appsCache))
	var total int64
	for _, a := range appsCache {
		out = append(out, *a)
		total += a.Size
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Size > out[j].Size })
	return map[string]interface{}{
		"loading": appsLoading, "stage": appsStage, "apps": out, "total": total,
		"loaded": !appsLoaded.IsZero(),
	}
}

func findApp(id string) *App {
	appsMu.Lock()
	defer appsMu.Unlock()
	for _, a := range appsCache {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func removeAppFromCache(id string) {
	appsMu.Lock()
	defer appsMu.Unlock()
	for i, a := range appsCache {
		if a.ID == id {
			appsCache = append(appsCache[:i], appsCache[i+1:]...)
			return
		}
	}
}

func classifyOfficial(a *App) {
	switch a.SigStatus {
	case "Valid":
		a.Official = "official"
	case "NotSigned":
		a.Official = "unofficial"
	case "HashMismatch", "NotTrusted", "UnknownError", "Incompatible":
		a.Official = "suspicious"
	case "Store":
		a.Official = "official"
	case "Developer", "None":
		a.Official = "unofficial"
	default:
		a.Official = "unknown"
	}
}

var hwVendors = []string{"intel", "advanced micro", "amd", "nvidia", "realtek", "qualcomm", "mediatek", "synaptics", "elan", "dolby", "dts", "broadcom", "killer", "rivet", "lenovo", "hp ", "hp inc", "hewlett", "dell", "asus", "asustek", "acer", "msi", "micro-star", "conexant", "waves", "cirrus", "goodix", "samsung", "microsoft", "nahimic", "a-volute", "logitech", "huawei", "xiaomi", "lg electronics", "toshiba", "sony", "fujitsu", "gigabyte", "razer", "alps", "smart sound", "maxx"}
var hwWords = []string{"driver", "chipset", "graphics", "audio", "sound", "bluetooth", "wi-fi", "wifi", "wireless", "wlan", "lan", "ethernet", "network", "touchpad", "trackpad", "precision", "fingerprint", "biometric", "thunderbolt", "management engine", "serial io", "rapid storage", "optane", "firmware", "bios", "uefi", "hotkey", "keyboard", "camera", "webcam", "card reader", "usb", "dptf", "dynamic tuning", "platform", "power management", "battery", "system interface", "radeon", "geforce", "physx", "hd audio", "control panel", "smart sound", "armoury", "vantage", "myasus", "support assist", "command center", "dragon center", "icue", "gpu", "display"}

var msEssentialWords = []string{"visual c++", ".net", "dotnet", "webview2", "directx", "windows sdk", "windows driver", "update health", "pc health", "edge update", "windows app runtime", "vclibs", "ui.xaml", "desktop runtime", "asp.net", "windows desktop runtime", "windows subsystem", "gaming services"}

func classifyEssential(a *App) {
	n := strings.ToLower(a.Name)
	p := strings.ToLower(a.Publisher)
	if a.Source == "Store" {
		return // store essential flags come from the platform collector
	}
	if strings.Contains(p, "microsoft") {
		for _, w := range msEssentialWords {
			if strings.Contains(n, w) {
				a.Essential, a.EssentialWhy = true, "Runtime/system component — many apps depend on it"
				return
			}
		}
		if n == "microsoft edge" || strings.HasPrefix(n, "microsoft edge webview") {
			a.Essential, a.EssentialWhy = true, "Edge/WebView2 — Windows and this app depend on it"
			return
		}
	}
	if strings.Contains(n, "runtime") && (strings.Contains(n, "visual c") || strings.Contains(n, "java") == false && strings.Contains(n, "redistributable")) {
		a.Essential, a.EssentialWhy = true, "Runtime library — required by other software"
		return
	}
	vendor := false
	for _, v := range hwVendors {
		if strings.Contains(p, v) || strings.HasPrefix(n, strings.TrimSpace(v)) {
			vendor = true
			break
		}
	}
	if vendor {
		for _, w := range hwWords {
			if strings.Contains(n, w) {
				a.Essential, a.EssentialWhy = true, "Hardware driver / device control software — required for your PC to work"
				return
			}
		}
	}
}

// ======================================================= Leftovers / unregistered

type LeftRoot struct {
	Path  string
	Label string
	Depth int // 1 = check children; 2 = also check grandchildren under publisher folders
}

type Leftover struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Where    string    `json:"where"`
	Size     int64     `json:"size"`
	Files    int       `json:"files"`
	Newest   time.Time `json:"newest"`
	Kind     string    `json:"kind"` // program | data | empty | store
	KindText string    `json:"kindText"`
	Conf     string    `json:"conf"` // high | medium | low
	Why      string    `json:"why"`
	Locked   string    `json:"locked,omitempty"`
}

var (
	leftMu      sync.Mutex
	leftCache   []Leftover
	leftLoading bool
	leftStage   string
	leftLoaded  bool
)

// folders that are never treated as leftovers
var leftSkip = map[string]bool{}

// top-level drive folders that are never "programs"
var rootSkip = map[string]bool{
	"program files": true, "program files (x86)": true, "programdata": true, "users": true, "perflogs": true, "recovery": true,
	"system volume information": true, "windows.old": true, "drivers": true, "inetpub": true, "esd": true, "swsetup": true,
	"xboxgames": true, "onedrivetemp": true, "msocache": true, "boot": true, "efi": true, "config.msi": true, "documents and settings": true,
	"intel": true, "amd": true, "nvidia": true, "dell": true, "hp": true, "lenovo": true, "asus": true, "oem": true, "logs": true, "temp": true, "tmp": true,
}

func init() {
	for _, s := range []string{
		"microsoft", "windows", "windows defender", "windows defender advanced threat protection", "windows mail", "windows media player",
		"windows multimedia platform", "windows nt", "windows photo viewer", "windows portable devices", "windows security", "windows sidebar",
		"windowspowershell", "windowsapps", "modifiablewindowsapps", "common files", "internet explorer", "microsoft.net", "microsoft office",
		"microsoft onedrive", "onedrive", "reference assemblies", "msbuild", "uninstall information", "package cache", "packages", "temp",
		"tmp", "microsoft shared", "dotnet", "installshield installation information", "regid.1991-06.com.microsoft", "ssh", "usoshared",
		"usoprivate", "softwaredistribution", "ntuser", "desktop", "documents", "downloads", "music", "pictures", "videos", "favorites",
		"links", "saved games", "searches", "contacts", "3d objects", "application data", "comms", "connecteddevicesplatform",
		"crashdumps", "d3dscache", "history", "iconcache", "inetcache", "peerdistrepub", "programs", "publishers", "virtualstore",
		"placeholdertilelogofolder", "fontcache", "storagesense x", "storagesensex", "sentinelone", "regid.1991-06.com.microsoft",
		"intel", "amd", "nvidia", "nvidia corporation", "realtek", "dell", "hp", "lenovo", "asus", "packagemanagement", "ssh",
		"device stage", "mozilla maintenance service", "google", "microsoft visual studio", "nuget", "npm", "npm-cache", "pip",
		"comms", "ms-playwright", "claude", "anthropic", "anthropicclaude", "claude-code", "squirreltemp", "cef",
		"elevateddiagnostics", "isolatedstorage", "diagnostics", "toastnotificationmanagercompat", "temporary internet files",
		"assembly", "deployment", "gamedvr", "fontconfig", "local settings", "my documents", "start menu", "templates",
		"sendto", "recent", "nethood", "printhood", "cookies", "identities",
	} {
		leftSkip[s] = true
	}
}

var (
	storeFamMu    sync.Mutex
	storeFamilies = map[string]bool{}
)

func refreshLeftovers() {
	leftMu.Lock()
	if leftLoading {
		leftMu.Unlock()
		return
	}
	leftLoading = true
	leftStage = "Building the list of installed apps…"
	leftMu.Unlock()

	go func() {
		defer func() {
			leftMu.Lock()
			leftLoading, leftLoaded, leftStage = false, true, ""
			leftMu.Unlock()
		}()
		// we need the installed list first
		appsMu.Lock()
		have := appsCache != nil
		appsMu.Unlock()
		if !have {
			refreshApps()
		}
		for i := 0; i < 600; i++ { // wait until registry/store part is loaded (max ~5 min)
			appsMu.Lock()
			ready := appsCache != nil && (appsStage == "" || !strings.HasPrefix(appsStage, "Registry"))
			appsMu.Unlock()
			if ready {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
		appsMu.Lock()
		var installed []*App
		for _, a := range appsCache {
			if a.Source != "Unregistered" {
				installed = append(installed, a)
			}
		}
		appsMu.Unlock()

		if len(installed) < 10 {
			leftMu.Lock()
			leftCache = nil
			leftStage = ""
			leftMu.Unlock()
			return // installed list incomplete -> never guess leftovers
		}
		leftMu.Lock()
		leftStage = "Scanning for old folders…"
		leftMu.Unlock()
		res := scanLeftovers(installed)
		leftMu.Lock()
		leftCache = res
		leftMu.Unlock()
	}()
}

func leftoversSnapshot() map[string]interface{} {
	leftMu.Lock()
	defer leftMu.Unlock()
	var total int64
	out := make([]Leftover, 0, len(leftCache))
	for _, l := range leftCache {
		if _, err := os.Stat(l.Path); err != nil {
			continue
		}
		out = append(out, l)
		total += l.Size
	}
	return map[string]interface{}{"loading": leftLoading, "stage": leftStage, "items": out, "total": total, "loaded": leftLoaded}
}

type matcher struct {
	names     []string // normalized app names + publishers
	locations []string // lower-case install locations
	families  map[string]bool
}

func buildMatcher(apps []*App) *matcher {
	m := &matcher{families: map[string]bool{}}
	seen := map[string]bool{}
	add := func(s string) {
		s = normName(s)
		if len(s) >= 3 && !seen[s] {
			seen[s] = true
			m.names = append(m.names, s)
		}
	}
	for _, a := range apps {
		add(a.Name)
		add(a.Publisher)
		// first meaningful word of name, e.g. "Adobe Photoshop 2024" -> "adobe"
		for _, w := range strings.Fields(a.Name) {
			if len(normName(w)) >= 4 {
				add(w)
				break
			}
		}
		if a.InstallLocation != "" {
			m.locations = append(m.locations, strings.TrimRight(strings.ToLower(filepath.Clean(a.InstallLocation)), `\/`))
		}
		if a.Exe != "" {
			m.locations = append(m.locations, strings.ToLower(filepath.Dir(a.Exe)))
		}
		if a.PackageFamily != "" {
			m.families[strings.ToLower(a.PackageFamily)] = true
		}
	}
	return m
}

func (m *matcher) owned(path, name string) (bool, string) {
	lp := strings.ToLower(filepath.Clean(path))
	for _, loc := range m.locations {
		if loc == "" || len(loc) < 4 {
			continue
		}
		if loc == lp || strings.HasPrefix(loc, lp+string(filepath.Separator)) || strings.HasPrefix(lp, loc+string(filepath.Separator)) {
			return true, "install location"
		}
	}
	n := normName(name)
	if len(n) < 3 {
		return true, "short name"
	}
	for _, an := range m.names {
		if an == n || (len(n) >= 4 && strings.Contains(an, n)) || (len(an) >= 5 && strings.Contains(n, an)) {
			return true, "name match: " + an
		}
	}
	return false, ""
}

func scanLeftovers(installed []*App) []Leftover {
	m := buildMatcher(installed)
	var out []Leftover
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)

	check := func(dir, name, where string, storeRoot bool) {
		defer wg.Done()
		sem <- struct{}{}
		defer func() { <-sem }()
		if storeRoot {
			fam := strings.ToLower(name)
			if m.families[fam] || !strings.Contains(fam, "_") {
				return
			}
		} else {
			if ok, _ := m.owned(dir, name); ok {
				return
			}
		}
		size, files, newest := dirSize(dir, 200000)
		l := Leftover{Path: dir, Name: name, Where: where, Size: size, Files: files, Newest: newest}
		hasExe := false
		if !storeRoot {
			hasExe = containsExe(dir, 3)
		}
		switch {
		case storeRoot:
			l.Kind, l.KindText = "store", "Store app data — app is no longer installed"
		case files == 0:
			l.Kind, l.KindText = "empty", "Empty folder"
		case hasExe:
			l.Kind, l.KindText = "program", "Program files (exe) — not registered in Settings"
		default:
			l.Kind, l.KindText = "data", "Data / settings only — the app seems to be uninstalled"
		}
		age := time.Since(newest)
		switch {
		case files == 0 || age > 180*24*time.Hour:
			l.Conf = "high"
		case age > 30*24*time.Hour:
			l.Conf = "medium"
		default:
			l.Conf = "low"
		}
		if newest.IsZero() {
			l.Why = "Does not match any installed app"
		} else {
			l.Why = "Does not match any installed app · last changed " + humanAge(age) + " ago"
		}
		if l.Conf == "low" {
			l.Why += " · used recently — be careful"
		}
		l.Locked = protectedReason(dir)
		if size == 0 && files > 0 {
			l.Kind = "empty"
		}
		mu.Lock()
		out = append(out, l)
		mu.Unlock()
	}

	for _, root := range leftoverRoots() {
		ents, err := os.ReadDir(root.Path)
		if err != nil {
			continue
		}
		storeRoot := root.Label == "Store app data"
		if storeRoot {
			storeFamMu.Lock()
			n := len(storeFamilies)
			for f := range storeFamilies {
				m.families[f] = true
			}
			storeFamMu.Unlock()
			if n < 5 {
				continue // store list not available -> never guess
			}
		}
		for _, e := range ents {
			if !e.IsDir() || e.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
				continue
			}
			name := e.Name()
			ln := strings.ToLower(name)
			if !storeRoot && (leftSkip[ln] || strings.HasPrefix(ln, "{") || strings.HasPrefix(ln, ".") || strings.HasPrefix(ln, "microsoft") || strings.HasPrefix(ln, "windows")) {
				continue
			}
			if storeRoot && (strings.HasPrefix(ln, "microsoft.") || strings.HasPrefix(ln, "windows.")) {
				// built-in packages: only flag them if family is truly gone
				if m.families[ln] {
					continue
				}
			}
			full := filepath.Join(root.Path, name)
			if !storeRoot && root.Depth == 2 {
				// publisher folder? if the folder itself matches a publisher, look one level deeper
				if ok, why := m.owned(full, name); ok && strings.HasPrefix(why, "name match") {
					subs, _ := os.ReadDir(full)
					for _, s := range subs {
						if s.IsDir() && s.Type()&(os.ModeSymlink|os.ModeIrregular) == 0 && !leftSkip[strings.ToLower(s.Name())] {
							wg.Add(1)
							go check(filepath.Join(full, s.Name()), name+`\`+s.Name(), root.Label, false)
						}
					}
					continue
				}
			}
			wg.Add(1)
			go check(full, name, root.Label, storeRoot)
		}
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool { return out[i].Size > out[j].Size })
	return out
}

func containsExe(dir string, depth int) bool {
	if depth < 0 {
		return false
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range ents {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".exe") {
			return true
		}
	}
	for _, e := range ents {
		if e.IsDir() && e.Type()&(os.ModeSymlink|os.ModeIrregular) == 0 {
			if containsExe(filepath.Join(dir, e.Name()), depth-1) {
				return true
			}
		}
	}
	return false
}

// findUnregisteredPrograms: folders with .exe in program locations that no installed entry owns
func findUnregisteredPrograms(installed []*App) []*App {
	m := buildMatcher(installed)
	var out []*App
	for _, root := range programRoots() {
		ents, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if !e.IsDir() || e.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
				continue
			}
			ln := strings.ToLower(e.Name())
			if leftSkip[ln] || rootSkip[ln] || strings.HasPrefix(ln, "microsoft") || strings.HasPrefix(ln, "windows") || strings.HasPrefix(ln, "{") || strings.HasPrefix(ln, "$") || strings.HasPrefix(ln, ".") {
				continue
			}
			full := filepath.Join(root, e.Name())
			if protectedReason(full) != "" {
				continue
			}
			if ok, _ := m.owned(full, e.Name()); ok {
				continue
			}
			exe := mainExe(full)
			if exe == "" {
				continue
			}
			st, _ := os.Stat(full)
			date := ""
			if st != nil {
				date = st.ModTime().Format("2006-01-02")
			}
			out = append(out, &App{
				ID: "unreg:" + strings.ToLower(full), Name: e.Name(), InstallLocation: full, Source: "Unregistered",
				Scope: "—", Exe: exe, InstallDate: date, Hidden: true,
				HiddenWhy: "Not registered in Settings > Apps (portable, manually copied, or a partial uninstall)",
			})
		}
	}
	return out
}

// mainExe picks the most likely main executable of a folder (largest exe in top 2 levels, skipping uninstallers)
func mainExe(dir string) string {
	best, bestSize := "", int64(0)
	var walk func(d string, depth int)
	walk = func(d string, depth int) {
		ents, err := os.ReadDir(d)
		if err != nil {
			return
		}
		for _, e := range ents {
			full := filepath.Join(d, e.Name())
			if e.IsDir() {
				if depth < 2 && e.Type()&(os.ModeSymlink|os.ModeIrregular) == 0 {
					walk(full, depth+1)
				}
				continue
			}
			ln := strings.ToLower(e.Name())
			if !strings.HasSuffix(ln, ".exe") || strings.Contains(ln, "unins") || strings.Contains(ln, "setup") || strings.Contains(ln, "update") || strings.Contains(ln, "crash") || strings.Contains(ln, "helper") {
				continue
			}
			if info, err := e.Info(); err == nil && info.Size() > bestSize {
				best, bestSize = full, info.Size()
			}
		}
	}
	walk(dir, 0)
	return best
}

func computeAppSizes() {
	appsMu.Lock()
	list := append([]*App(nil), appsCache...)
	appsMu.Unlock()
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, a := range list {
		loc := a.InstallLocation
		if loc == "" || protectedReason(loc) != "" && a.Source != "Store" {
			continue
		}
		if st, err := os.Stat(loc); err != nil || !st.IsDir() {
			continue
		}
		wg.Add(1)
		go func(a *App, loc string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			sz, n, newest := dirSize(loc, 400000)
			appsMu.Lock()
			if n > 0 && sz > 0 {
				a.Size, a.SizeSource = sz, "folder"
			}
			if !newest.IsZero() {
				a.LastUsed = newest.Format("2006-01-02")
			}
			appsMu.Unlock()
		}(a, loc)
	}
	wg.Wait()
}

// ======================================================= Drivers

type Driver struct {
	Name     string `json:"name"`
	Class    string `json:"class"`
	Provider string `json:"provider"`
	Version  string `json:"version"`
	Date     string `json:"date"`
	Inf      string `json:"inf"`
	Signed   bool   `json:"signed"`
	Signer   string `json:"signer"`
	Status   string `json:"status"` // whql | signed | unsigned
	Device   string `json:"device"`
}

var (
	drvMu      sync.Mutex
	drvCache   []Driver
	drvLoading bool
	drvErr     string
)

func refreshDrivers() {
	drvMu.Lock()
	if drvLoading {
		drvMu.Unlock()
		return
	}
	drvLoading = true
	drvMu.Unlock()
	go func() {
		list, err := collectDrivers()
		for i := range list {
			d := &list[i]
			s := strings.ToLower(d.Signer)
			switch {
			case d.Signed && strings.Contains(s, "microsoft windows"):
				d.Status = "whql"
			case d.Signed:
				d.Status = "signed"
			default:
				d.Status = "unsigned"
			}
		}
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].Class != list[j].Class {
				return list[i].Class < list[j].Class
			}
			return list[i].Name < list[j].Name
		})
		drvMu.Lock()
		drvCache, drvLoading = list, false
		drvErr = ""
		if err != nil {
			drvErr = err.Error()
		}
		drvMu.Unlock()
	}()
}

func driversSnapshot() map[string]interface{} {
	drvMu.Lock()
	defer drvMu.Unlock()
	return map[string]interface{}{"loading": drvLoading, "items": drvCache, "err": drvErr}
}

// ======================================================= Cleaner

type CleanTarget struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Group    string   `json:"group"`
	Desc     string   `json:"desc"`
	Paths    []string `json:"paths"` // folders (contents cleaned) or glob patterns
	MinAge   int      `json:"minAgeHours"`
	Size     int64    `json:"size"`
	Files    int      `json:"files"`
	Default  bool     `json:"default"`
	Risk     string   `json:"risk"` // safe | care
	Special  string   `json:"special,omitempty"`
	Excludes []string `json:"-"`
}

var (
	cleanMu      sync.Mutex
	cleanCache   []CleanTarget
	cleanLoading bool
)

func refreshCleaner() {
	cleanMu.Lock()
	if cleanLoading {
		cleanMu.Unlock()
		return
	}
	cleanLoading = true
	cleanMu.Unlock()
	go func() {
		ts := cleanerTargets()
		var wg sync.WaitGroup
		for i := range ts {
			wg.Add(1)
			go func(t *CleanTarget) {
				defer wg.Done()
				if t.Special == "recycle" {
					t.Size, t.Files = recycleBinSize()
					return
				}
				for _, f := range expandTargets(t) {
					t.Size += f.size
					t.Files++
				}
			}(&ts[i])
		}
		wg.Wait()
		cleanMu.Lock()
		cleanCache, cleanLoading = ts, false
		cleanMu.Unlock()
	}()
}

func cleanerSnapshot() map[string]interface{} {
	cleanMu.Lock()
	defer cleanMu.Unlock()
	var total int64
	for _, t := range cleanCache {
		total += t.Size
	}
	return map[string]interface{}{"loading": cleanLoading, "items": cleanCache, "total": total, "loaded": cleanCache != nil}
}

type cfile struct {
	path string
	size int64
	dir  bool
}

// expandTargets lists all files that would be deleted for a target
func expandTargets(t *CleanTarget) []cfile {
	var out []cfile
	cut := time.Now().Add(-time.Duration(t.MinAge) * time.Hour)
	for _, pat := range t.Paths {
		matches := []string{pat}
		if strings.ContainsAny(pat, "*?[") {
			matches, _ = filepath.Glob(pat)
		}
		for _, mp := range matches {
			st, err := os.Lstat(mp)
			if err != nil {
				continue
			}
			if !st.IsDir() {
				if t.MinAge == 0 || st.ModTime().Before(cut) {
					out = append(out, cfile{mp, st.Size(), false})
				}
				continue
			}
			_ = filepath.WalkDir(mp, func(p string, d os.DirEntry, err error) error {
				if err != nil {
					if d != nil && d.IsDir() && p != mp {
						return filepath.SkipDir
					}
					return nil
				}
				if p == mp {
					return nil
				}
				if d.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
					if d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
				if d.IsDir() {
					return nil
				}
				info, err := d.Info()
				if err != nil {
					return nil
				}
				if t.MinAge > 0 && info.ModTime().After(cut) {
					return nil
				}
				out = append(out, cfile{p, info.Size(), false})
				return nil
			})
		}
	}
	return out
}

func runCleaner(ids []string, j *Job) bool {
	cleanMu.Lock()
	var targets []CleanTarget
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	for _, t := range cleanerTargets() {
		if want[t.ID] {
			targets = append(targets, t)
		}
	}
	cleanMu.Unlock()

	var freedAll int64
	for i := range targets {
		t := &targets[i]
		j.Logf("▶ " + t.Name)
		if t.Special == "recycle" {
			sz, _ := recycleBinSize()
			if err := emptyRecycleBin(); err != nil {
				j.Logf("  Recycle Bin: " + err.Error())
			} else {
				freedAll += sz
				j.Logf("  Recycle Bin emptied — " + humanBytes(sz) + " free")
			}
			continue
		}
		if t.Special == "wu" {
			stopServices([]string{"wuauserv", "bits"}, j)
		}
		if t.Special == "windowsold" {
			for _, p := range t.Paths {
				if _, err := os.Stat(p); err == nil {
					sz, _, _ := dirSize(p, 0)
					ok, pend := forceDeleteTree(p, j)
					if ok {
						freedAll += sz
						j.Logf("  Windows.old removed — " + humanBytes(sz))
					} else if pend > 0 {
						j.Logf("  " + itoa(pend) + " files will be deleted after restart")
					}
				}
			}
			continue
		}
		files := expandTargets(t)
		var freed int64
		var fail int
		for _, f := range files {
			if err := os.Remove(f.path); err != nil {
				_ = makeWritable(f.path)
				if err2 := os.Remove(f.path); err2 != nil {
					fail++
					continue
				}
			}
			freed += f.size
		}
		// remove now-empty sub folders (not the roots themselves)
		for _, p := range t.Paths {
			if !strings.ContainsAny(p, "*?[") {
				removeEmptyDirs(p, true)
			} else if ms, _ := filepath.Glob(p); ms != nil {
				for _, mp := range ms {
					if st, err := os.Stat(mp); err == nil && st.IsDir() {
						removeEmptyDirs(mp, true)
					}
				}
			}
		}
		freedAll += freed
		msg := "  " + humanBytes(freed) + " free (" + itoa(len(files)-fail) + " files)"
		if fail > 0 {
			msg += " · " + itoa(fail) + " files were in use (skipped)"
		}
		j.Logf(msg)
		if t.Special == "wu" {
			startServices([]string{"wuauserv", "bits"}, j)
		}
		if t.Special == "thumbs" {
			j.Logf("  Tip: thumbnails will be rebuilt automatically")
		}
	}
	j.Logf("✔ Total " + humanBytes(freedAll) + " freed")
	j.Result = map[string]int64{"freed": freedAll}
	go refreshCleaner()
	return true
}

func removeEmptyDirs(root string, keepRoot bool) {
	ents, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range ents {
		if e.IsDir() && e.Type()&(os.ModeSymlink|os.ModeIrregular) == 0 {
			removeEmptyDirs(filepath.Join(root, e.Name()), false)
		}
	}
	if !keepRoot {
		_ = os.Remove(root) // only succeeds when empty
	}
}

// ======================================================= delete

func deletePaths(paths []string, mode string, j *Job) bool {
	allOK := true
	var freed int64
	for _, p := range paths {
		if why := protectedReason(p); why != "" {
			j.Logf("✖ Protected, skip: " + p + " (" + why + ")")
			allOK = false
			continue
		}
		st, err := os.Lstat(p)
		if err != nil {
			j.Logf("– Already gone: " + p)
			continue
		}
		var sz int64
		if st.IsDir() {
			sz, _, _ = dirSize(p, 0)
		} else {
			sz = st.Size()
		}
		switch mode {
		case "recycle":
			if err := recycle(p); err != nil {
				j.Logf("✖ Could not move to Recycle Bin: " + p + " — " + err.Error() + " (try Force Delete)")
				allOK = false
				continue
			}
			j.Logf("✔ Moved to Recycle Bin: " + p + " (" + humanBytes(sz) + ")")
		case "permanent":
			if err := os.RemoveAll(p); err != nil {
				_ = makeWritableTree(p)
				if err := os.RemoveAll(p); err != nil {
					j.Logf("✖ Could not delete: " + p + " — " + err.Error() + " (try Force Delete)")
					allOK = false
					continue
				}
			}
			j.Logf("✔ Permanently delete: " + p + " (" + humanBytes(sz) + ")")
		case "force":
			ok, pend := forceDeleteTree(p, j)
			if !ok {
				if pend > 0 {
					j.Logf("⏳ " + p + ": " + itoa(pend) + " locked items will be deleted after RESTART")
				} else {
					j.Logf("✖ Force delete fail: " + p)
					allOK = false
				}
				continue
			}
			j.Logf("✔ Force deleted: " + p + " (" + humanBytes(sz) + ")")
		default:
			j.Logf("unknown mode")
			return false
		}
		freed += sz
	}
	j.Logf("Total free: " + humanBytes(freed))
	j.Result = map[string]int64{"freed": freed}
	return allOK
}

// ======================================================= formatting

func humanBytes(b int64) string {
	const u = 1024
	if b < u {
		return itoa(int(b)) + " B"
	}
	div, exp := int64(u), 0
	for n := b / u; n >= u; n /= u {
		div *= u
		exp++
	}
	v := float64(b) / float64(div)
	return trimFloat(v) + " " + string("KMGTPE"[exp]) + "B"
}

func trimFloat(v float64) string {
	s := strings.TrimRight(strings.TrimRight(ftoa(v, 1), "0"), ".")
	return s
}

func humanAge(d time.Duration) string {
	days := int(d.Hours() / 24)
	switch {
	case days >= 365:
		return itoa(days/365) + " years"
	case days >= 30:
		return itoa(days/30) + " months"
	case days >= 1:
		return itoa(days) + " days"
	default:
		return itoa(int(d.Hours())) + " hours"
	}
}
