//go:build windows

package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// ---------------------------------------------------------------- force delete

func makeWritable(p string) error {
	u, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return err
	}
	return windows.SetFileAttributes(u, windows.FILE_ATTRIBUTE_NORMAL)
}

func makeWritableTree(root string) error {
	_ = makeWritable(root)
	return filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		_ = makeWritable(p)
		return nil
	})
}

// forceDeleteTree deletes a file/folder "at any cost":
// attributes -> kill processes -> take ownership -> full control -> delete -> schedule delete on reboot.
// returns (deleted now, items scheduled for reboot)
func forceDeleteTree(p string, j *Job) (bool, int) {
	if why := protectedReason(p); why != "" {
		j.Logf("   ✖ protected: " + why)
		return false, 0
	}
	if !exists(p) {
		return true, 0
	}
	st, _ := os.Lstat(p)
	isDir := st != nil && st.IsDir()

	_ = makeWritableTree(p)
	if os.RemoveAll(p) == nil && !exists(p) {
		return true, 0
	}
	j.Logf("   Normal delete failed → closing programs that use it")
	if isDir {
		killProcessesUnder(p, j)
	} else {
		killProcessesUnder(filepath.Dir(p), j)
	}
	if os.RemoveAll(p) == nil && !exists(p) {
		return true, 0
	}
	j.Logf("   Taking ownership (takeown) + granting full permission (icacls)…")
	if isDir {
		_, _ = runCmd(30*time.Minute, "takeown.exe", "/f", p, "/r", "/d", "y")
		_, _ = runCmd(30*time.Minute, "icacls.exe", p, "/grant", "*S-1-5-32-544:F", "/t", "/c", "/q")
	} else {
		_, _ = runCmd(5*time.Minute, "takeown.exe", "/f", p)
		_, _ = runCmd(5*time.Minute, "icacls.exe", p, "/grant", "*S-1-5-32-544:F", "/c", "/q")
	}
	_ = makeWritableTree(p)
	if os.RemoveAll(p) == nil && !exists(p) {
		return true, 0
	}
	// still locked -> remove whatever we can, schedule the rest for next boot
	var files, dirs []string
	_ = filepath.WalkDir(p, func(x string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && d.Type()&os.ModeSymlink == 0 {
			dirs = append(dirs, x)
		} else {
			files = append(files, x)
		}
		return nil
	})
	if !isDir {
		files = []string{p}
		dirs = nil
	}
	pending := 0
	for _, f := range files {
		if os.Remove(f) == nil {
			continue
		}
		if delayDelete(f) == nil {
			pending++
		}
	}
	sort.Slice(dirs, func(a, b int) bool { return len(dirs[a]) > len(dirs[b]) })
	for _, d := range dirs {
		if os.Remove(d) == nil {
			continue
		}
		if delayDelete(d) == nil {
			pending++
		}
	}
	if !exists(p) {
		return true, 0
	}
	if pending > 0 {
		j.Logf("   Some files are locked by Windows → scheduled for deletion on restart")
	}
	return false, pending
}

func delayDelete(p string) error {
	u, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(u, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
}

func stopServices(names []string, j *Job) {
	for _, n := range names {
		_, _ = runCmd(2*time.Minute, "net.exe", "stop", n, "/y")
	}
	j.Logf("  (Windows Update service paused briefly)")
}

func startServices(names []string, j *Job) {
	for _, n := range names {
		_, _ = runCmd(2*time.Minute, "net.exe", "start", n)
	}
	j.Logf("  (Windows Update service restarted)")
}

// ---------------------------------------------------------------- cleaner targets

func cleanerTargets() []CleanTarget {
	L := os.Getenv("LOCALAPPDATA")
	R := os.Getenv("APPDATA")
	W := os.Getenv("SystemRoot")
	PD := os.Getenv("ProgramData")
	UP := os.Getenv("USERPROFILE")
	SD := os.Getenv("SystemDrive") + `\`
	j := filepath.Join

	chromium := func(base string) []string {
		var ps []string
		for _, sub := range []string{"Cache", "Code Cache", "GPUCache", "DawnCache", "DawnGraphiteCache", "DawnWebGPUCache", filepath.Join("Service Worker", "ScriptCache")} {
			ps = append(ps, j(base, "User Data", "*", sub))
		}
		ps = append(ps, j(base, "User Data", "ShaderCache"), j(base, "User Data", "GrShaderCache"), j(base, "User Data", "component_crx_cache"))
		return ps
	}
	electron := func(base string) []string {
		return []string{j(base, "Cache"), j(base, "Code Cache"), j(base, "GPUCache"), j(base, "DawnCache"), j(base, "Service Worker", "CacheStorage"), j(base, "CachedData"), j(base, "logs")}
	}

	ts := []CleanTarget{
		{ID: "usertemp", Group: "Windows", Name: "Temporary files (your user)", Desc: "%TEMP% — leftover temp files from installers and apps. Only files older than 24 hours are removed (running work stays safe).", Paths: []string{os.Getenv("TEMP")}, MinAge: 24, Default: true, Risk: "safe"},
		{ID: "wintemp", Group: "Windows", Name: "Windows Temp", Desc: `C:\Windows\Temp — system temp files (older than 24h).`, Paths: []string{j(W, "Temp")}, MinAge: 24, Default: true, Risk: "safe"},
		{ID: "recycle", Group: "Windows", Name: "Recycle Bin", Desc: "Empties the Recycle Bin — files cannot be restored afterwards.", Special: "recycle", Default: false, Risk: "care"},
		{ID: "wu", Group: "Windows", Name: "Windows Update download cache", Desc: "Downloaded files of updates that are already installed (SoftwareDistribution\\Download).", Paths: []string{j(W, "SoftwareDistribution", "Download")}, Special: "wu", Default: true, Risk: "safe"},
		{ID: "delivery", Group: "Windows", Name: "Delivery Optimization cache", Desc: "Cache used to share updates with other PCs.", Paths: []string{j(W, `ServiceProfiles\NetworkService\AppData\Local\Microsoft\Windows\DeliveryOptimization\Cache`)}, Default: true, Risk: "safe"},
		{ID: "dumps", Group: "Windows", Name: "Crash dumps + error reports", Desc: "Memory dump files created during crashes, plus Windows Error Reporting.", Paths: []string{j(L, "CrashDumps"), j(W, "Minidump"), j(W, "MEMORY.DMP"), j(W, "LiveKernelReports", "*.dmp"), j(PD, `Microsoft\Windows\WER\ReportArchive`), j(PD, `Microsoft\Windows\WER\ReportQueue`), j(L, `Microsoft\Windows\WER\ReportArchive`), j(L, `Microsoft\Windows\WER\ReportQueue`)}, Default: true, Risk: "safe"},
		{ID: "logs", Group: "Windows", Name: "Old log files", Desc: "Logs in Windows\\Logs older than 7 days.", Paths: []string{j(W, "Logs")}, MinAge: 24 * 7, Default: true, Risk: "safe"},
		{ID: "thumbs", Group: "Windows", Name: "Thumbnail + icon cache", Desc: "Explorer photo/video thumbnails. They are rebuilt automatically (folders may open a bit slower the first time).", Paths: []string{j(L, `Microsoft\Windows\Explorer\thumbcache_*.db`), j(L, `Microsoft\Windows\Explorer\iconcache_*.db`)}, Special: "thumbs", Default: false, Risk: "safe"},
		{ID: "shader", Group: "Windows", Name: "DirectX / GPU shader cache", Desc: "Game/GPU shader cache — rebuilt automatically.", Paths: []string{j(L, "D3DSCache"), j(L, "NVIDIA", "DXCache"), j(L, "NVIDIA", "GLCache"), j(L, "AMD", "DxCache"), j(L, "AMD", "GLCache"), j(L, "AMD", "VkCache"), j(L, "Intel", "ShaderCache"), j(os.Getenv("LOCALAPPDATA")+"Low", "Intel", "ShaderCache")}, Default: true, Risk: "safe"},
		{ID: "chrome", Group: "Browsers", Name: "Google Chrome cache", Desc: "Cache only — passwords, history and logins stay safe. Close Chrome first.", Paths: chromium(j(L, "Google", "Chrome")), Default: true, Risk: "safe"},
		{ID: "edge", Group: "Browsers", Name: "Microsoft Edge cache", Desc: "Cache only — passwords and history stay safe.", Paths: chromium(j(L, "Microsoft", "Edge")), Default: true, Risk: "safe"},
		{ID: "brave", Group: "Browsers", Name: "Brave cache", Desc: "Cache only.", Paths: chromium(j(L, "BraveSoftware", "Brave-Browser")), Default: true, Risk: "safe"},
		{ID: "opera", Group: "Browsers", Name: "Opera / Opera GX cache", Desc: "Cache only.", Paths: []string{j(L, "Opera Software", "*", "Cache"), j(R, "Opera Software", "*", "Code Cache"), j(R, "Opera Software", "*", "GPUCache")}, Default: true, Risk: "safe"},
		{ID: "firefox", Group: "Browsers", Name: "Firefox cache", Desc: "cache2 only — your profile stays safe.", Paths: []string{j(L, "Mozilla", "Firefox", "Profiles", "*", "cache2"), j(L, "Mozilla", "Firefox", "Profiles", "*", "startupCache")}, Default: true, Risk: "safe"},
		{ID: "apps", Group: "Apps", Name: "App caches (Discord, Teams, VS Code, Spotify, WhatsApp, Slack, Zoom)", Desc: "Cache and logs of Electron apps. Logins and settings stay safe.", Paths: appsCachePaths(L, R, electron), Default: true, Risk: "safe"},
		{ID: "adobe", Group: "Apps", Name: "Adobe media cache (Premiere / After Effects)", Desc: "Media Cache Files + peak files — rebuilt when you open a project. Often frees a lot of space.", Paths: []string{j(R, "Adobe", "Common", "Media Cache Files"), j(R, "Adobe", "Common", "Media Cache"), j(R, "Adobe", "Common", "Peak Files"), j(L, "Temp", "Adobe")}, Default: false, Risk: "care"},
		{ID: "dev", Group: "Developer", Name: "Developer caches (npm, pip, yarn, NuGet, Go, gradle)", Desc: "Package download caches. Packages will be downloaded again on next install.", Paths: []string{j(L, "npm-cache"), j(R, "npm-cache"), j(L, "pip", "Cache"), j(L, "Yarn", "Cache"), j(L, "NuGet", "v3-cache"), j(L, "go-build"), j(UP, ".gradle", "caches"), j(L, "ms-playwright")}, Default: false, Risk: "care"},
		{ID: "installers", Group: "Personal", Name: "Old installers in Downloads (.exe / .msi, 30+ days)", Desc: "Setup files in your Downloads folder that were already installed. Review the list before cleaning.", Paths: []string{j(UP, "Downloads", "*.exe"), j(UP, "Downloads", "*.msi")}, MinAge: 24 * 30, Default: false, Risk: "care"},
		{ID: "windowsold", Group: "Big wins", Name: "Previous Windows (Windows.old)", Desc: "The previous Windows installation left after an upgrade. After removing it you cannot roll back.", Paths: []string{j(SD, "Windows.old")}, Special: "windowsold", Default: false, Risk: "care"},
		{ID: "esd", Group: "Big wins", Name: "Windows upgrade leftovers ($WINDOWS.~BT / ESD)", Desc: "Temporary folders from upgrades/setup.", Paths: []string{j(SD, "$WINDOWS.~BT"), j(SD, "$WINDOWS.~WS"), j(SD, "ESD", "Download"), j(W, "SoftwareDistribution", "DataStore", "Logs")}, Default: false, Risk: "care"},
	}
	// only keep targets that have at least one existing path
	out := ts[:0]
	for _, t := range ts {
		if t.Special == "recycle" {
			out = append(out, t)
			continue
		}
		ok := false
		for _, p := range t.Paths {
			if strings.ContainsAny(p, "*?[") {
				if m, _ := filepath.Glob(p); len(m) > 0 {
					ok = true
				}
			} else if exists(p) {
				ok = true
			}
		}
		if ok {
			out = append(out, t)
		}
	}
	return out
}

func appsCachePaths(L, R string, electron func(string) []string) []string {
	j := filepath.Join
	var ps []string
	for _, b := range []string{j(R, "discord"), j(R, "Code"), j(R, "Microsoft", "Teams"), j(R, "Slack"), j(R, "WhatsApp")} {
		ps = append(ps, electron(b)...)
	}
	return append(ps, j(L, "Spotify", "Data"), j(R, "Code", "CachedExtensionVSIXs"), j(R, "Zoom", "logs"),
		j(L, "Packages", "MSTeams_8wekyb3d8bbwe", "LocalCache", "Microsoft", "MSTeams", "EBWebView", "Default", "Cache"),
		j(L, "Packages", "5319275A.WhatsAppDesktop_cv1g1gvanyjgm", "LocalCache", "EBWebView", "Default", "Cache"))
}

// ---------------------------------------------------------------- startup

type StartupItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Command   string `json:"command"`
	Where     string `json:"where"`
	Enabled   bool   `json:"enabled"`
	Exe       string `json:"exe"`
	Signer    string `json:"signer"`
	SigStatus string `json:"sigStatus"`
	Official  string `json:"official"`
}

type startSrc struct {
	tag      string
	root     registry.Key
	path     string
	view     uint32
	where    string
	apprRoot registry.Key
	apprSub  string
	folder   string
}

const approvedBase = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`

func startupSources() []startSrc {
	run := `Software\Microsoft\Windows\CurrentVersion\Run`
	return []startSrc{
		{"HKCU", registry.CURRENT_USER, run, registry.WOW64_64KEY, "Registry (current user)", registry.CURRENT_USER, "Run", ""},
		{"HKLM", registry.LOCAL_MACHINE, run, registry.WOW64_64KEY, "Registry (all users)", registry.LOCAL_MACHINE, "Run", ""},
		{"HKLM32", registry.LOCAL_MACHINE, run, registry.WOW64_32KEY, "Registry (all users, 32-bit)", registry.LOCAL_MACHINE, "Run32", ""},
		{"UFOLD", 0, "", 0, "Startup folder (current user)", registry.CURRENT_USER, "StartupFolder", filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\Startup`)},
		{"CFOLD", 0, "", 0, "Startup folder (all users)", registry.LOCAL_MACHINE, "StartupFolder", filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs\StartUp`)},
	}
}

func approvedState(root registry.Key, sub, name string) bool {
	k, err := registry.OpenKey(root, approvedBase+sub, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return true
	}
	defer k.Close()
	b, _, err := k.GetBinaryValue(name)
	if err != nil || len(b) == 0 {
		return true
	}
	return b[0]%2 == 0 // 02/06 = enabled, 03/07 = disabled
}

var startupSigCache = map[string]sigRes{}
var startupMu sync.Mutex

func startupItems() []StartupItem {
	startupMu.Lock()
	defer startupMu.Unlock()
	var out []StartupItem
	for _, s := range startupSources() {
		if s.folder != "" {
			ents, _ := os.ReadDir(s.folder)
			for _, e := range ents {
				if e.IsDir() || strings.EqualFold(e.Name(), "desktop.ini") {
					continue
				}
				full := filepath.Join(s.folder, e.Name())
				out = append(out, StartupItem{ID: s.tag + "|" + e.Name(), Name: strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())), Command: full, Where: s.where,
					Enabled: approvedState(s.apprRoot, s.apprSub, e.Name()), Exe: full})
			}
			continue
		}
		k, err := registry.OpenKey(s.root, s.path, registry.QUERY_VALUE|s.view)
		if err != nil {
			continue
		}
		names, _ := k.ReadValueNames(-1)
		for _, n := range names {
			v, _, err := k.GetStringValue(n)
			if err != nil {
				continue
			}
			exe, _ := parseCmdExe(expandPct(v))
			out = append(out, StartupItem{ID: s.tag + "|" + n, Name: n, Command: v, Where: s.where, Enabled: approvedState(s.apprRoot, s.apprSub, n), Exe: exe})
		}
		k.Close()
	}
	// signatures (cached)
	var need []string
	for _, it := range out {
		if it.Exe != "" && strings.HasSuffix(strings.ToLower(it.Exe), ".exe") {
			if _, ok := startupSigCache[strings.ToLower(it.Exe)]; !ok && exists(it.Exe) {
				need = append(need, it.Exe)
			}
		}
	}
	if len(need) > 0 {
		for k, v := range checkSignatures(need) {
			startupSigCache[k] = v
		}
	}
	for i := range out {
		r, ok := startupSigCache[strings.ToLower(out[i].Exe)]
		a := App{SigStatus: "NoFile"}
		if ok {
			a.SigStatus = r.S
			out[i].Signer = r.N
		}
		classifyOfficial(&a)
		out[i].SigStatus, out[i].Official = a.SigStatus, a.Official
	}
	sort.SliceStable(out, func(a, b int) bool { return strings.ToLower(out[a].Name) < strings.ToLower(out[b].Name) })
	return out
}

func setStartup(id string, enable bool) error {
	parts := strings.SplitN(id, "|", 2)
	if len(parts) != 2 {
		return errStr("invalid id")
	}
	for _, s := range startupSources() {
		if s.tag != parts[0] {
			continue
		}
		k, _, err := registry.CreateKey(s.apprRoot, approvedBase+s.apprSub, registry.SET_VALUE|registry.WOW64_64KEY)
		if err != nil {
			return errStr("could not write registry: " + err.Error())
		}
		defer k.Close()
		b := make([]byte, 12)
		if enable {
			b[0] = 2
		} else {
			b[0] = 3
			ft := windows.NsecToFiletime(time.Now().UnixNano())
			binary.LittleEndian.PutUint32(b[4:], ft.LowDateTime)
			binary.LittleEndian.PutUint32(b[8:], ft.HighDateTime)
		}
		return k.SetBinaryValue(parts[1], b)
	}
	return errStr("source not found")
}

// ---------------------------------------------------------------- speed

var guidRx = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

func speedStatus() map[string]interface{} {
	out, _ := runCmd(20*time.Second, "powercfg.exe", "/getactivescheme")
	plan := strings.TrimSpace(out)
	if i := strings.Index(plan, "("); i >= 0 {
		plan = strings.Trim(plan[i:], "() \r\n")
	}
	sd := os.Getenv("SystemDrive") + `\`
	var hib int64
	if st, err := os.Stat(sd + "hiberfil.sys"); err == nil {
		hib = st.Size()
	}
	var pf int64
	if st, err := os.Stat(sd + "pagefile.sys"); err == nil {
		pf = st.Size()
	}
	m := memStatus()
	en := 0
	for _, s := range startupItems() {
		if s.Enabled {
			en++
		}
	}
	return map[string]interface{}{"plan": plan, "hiberfil": hib, "pagefile": pf, "ramTotal": m.TotalPhys, "ramFree": m.AvailPhys, "ramLoad": m.MemoryLoad, "startupOn": en}
}

func runSpeedAction(a string, j *Job) bool {
	switch a {
	case "flushdns":
		out, err := runCmd(time.Minute, "ipconfig.exe", "/flushdns")
		j.Logf(strings.TrimSpace(out))
		return err == nil
	case "freeram":
		before := memStatus()
		n := trimAllWorkingSets()
		time.Sleep(1500 * time.Millisecond)
		after := memStatus()
		j.Logf(itoa(n) + " processes released unused memory")
		j.Logf("Free RAM: " + humanBytes(int64(before.AvailPhys)) + " → " + humanBytes(int64(after.AvailPhys)))
		return true
	case "power_high":
		return setPlan("8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c", j)
	case "power_balanced":
		return setPlan("381b4222-f694-41f0-9685-ff5bb260df2e", j)
	case "power_ultimate":
		list, _ := runCmd(30*time.Second, "powercfg.exe", "/list")
		for _, l := range strings.Split(list, "\n") {
			if strings.Contains(strings.ToLower(l), "ultimate") {
				if g := guidRx.FindString(l); g != "" {
					return setPlan(g, j)
				}
			}
		}
		out, _ := runCmd(30*time.Second, "powercfg.exe", "-duplicatescheme", "e9a42b02-d5df-448d-aa00-03f14749eb61")
		if g := guidRx.FindString(out); g != "" && !strings.EqualFold(g, "e9a42b02-d5df-448d-aa00-03f14749eb61") {
			return setPlan(g, j)
		}
		j.Logf("Ultimate plan is not available on this PC — using High Performance instead")
		return setPlan("8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c", j)
	case "hiber_off":
		out, err := runCmd(time.Minute, "powercfg.exe", "/hibernate", "off")
		j.Logf(strings.TrimSpace(out))
		j.Logf("Hibernation off — hiberfil.sys removed (Fast Startup is also turned off)")
		return err == nil
	case "hiber_on":
		out, err := runCmd(time.Minute, "powercfg.exe", "/hibernate", "on")
		j.Logf(strings.TrimSpace(out))
		return err == nil
	case "optimize":
		sd := os.Getenv("SystemDrive")
		j.Logf("Drive " + sd + " is being optimized (SSD = TRIM, HDD = defrag)…")
		err := runStream(j, 2*time.Hour, "defrag.exe", sd, "/O", "/U")
		return err == nil
	case "sfc":
		j.Logf("SFC scan can take 10–20 minutes…")
		err := runStream(j, 2*time.Hour, "sfc.exe", "/scannow")
		return err == nil
	case "dism":
		j.Logf("DISM RestoreHealth can take 10–30 minutes (internet required)…")
		err := runStream(j, 3*time.Hour, "dism.exe", "/Online", "/Cleanup-Image", "/RestoreHealth")
		return err == nil
	case "storagesense":
		j.Logf("Cleaning up old Windows components (WinSxS)…")
		err := runStream(j, 3*time.Hour, "dism.exe", "/Online", "/Cleanup-Image", "/StartComponentCleanup")
		return err == nil
	case "restartexplorer":
		_, _ = runCmd(30*time.Second, "taskkill.exe", "/f", "/im", "explorer.exe")
		time.Sleep(800 * time.Millisecond)
		var si windows.StartupInfo
		var pi windows.ProcessInformation
		exe, _ := windows.UTF16PtrFromString(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"))
		err := windows.CreateProcess(exe, nil, nil, nil, false, 0, nil, nil, &si, &pi)
		if err == nil {
			windows.CloseHandle(pi.Process)
			windows.CloseHandle(pi.Thread)
		}
		j.Logf("Explorer restarted")
		return err == nil
	}
	return false
}

func setPlan(guid string, j *Job) bool {
	out, err := runCmd(30*time.Second, "powercfg.exe", "/setactive", guid)
	if err != nil {
		j.Logf("✖ " + strings.TrimSpace(out))
		return false
	}
	cur, _ := runCmd(20*time.Second, "powercfg.exe", "/getactivescheme")
	j.Logf("✔ " + strings.TrimSpace(cur))
	return true
}

func trimAllWorkingSets() int {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	n := 0
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		if pe.ProcessID <= 4 {
			continue
		}
		h, e := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_QUERY_INFORMATION, false, pe.ProcessID)
		if e != nil {
			continue
		}
		if r, _, _ := procEmptyWorkingSet.Call(uintptr(h)); r != 0 {
			n++
		}
		windows.CloseHandle(h)
	}
	return n
}
