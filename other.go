//go:build !windows

package main

// Mock platform layer — only used to preview/test the UI on non-Windows machines.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func appDataDir() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".storagesensex")
}
func fatalBox(msg string) { fmt.Println(msg) }
func openWindow(url string) {
	fmt.Println("Open:", url)
	select {}
}
func isAdmin() bool { return true }

type Drive struct {
	Root  string `json:"root"`
	Label string `json:"label"`
	FS    string `json:"fs"`
	Type  string `json:"type"`
	Total int64  `json:"total"`
	Free  int64  `json:"free"`
}

func getDrives() []Drive {
	return []Drive{
		{Root: "/", Label: "Windows (C:)", FS: "NTFS", Type: "Local disk", Total: 476 << 30, Free: 61 << 30},
		{Root: "/tmp", Label: "Data (D:)", FS: "exFAT", Type: "USB / Removable", Total: 931 << 30, Free: 712 << 30},
	}
}

func sysInfo() map[string]interface{} {
	return map[string]interface{}{"os": "Windows 11 Home 24H2", "build": "26100", "cpu": "Intel(R) Core(TM) i7 (demo)", "host": "DESKTOP-DEMO", "user": "user",
		"ramTotal": 16 << 30, "ramFree": 5 << 30, "ramLoad": 68, "uptimeHours": 27.4, "model": "Laptop", "maker": "Demo PC"}
}

func quickWins() map[string]interface{} {
	return map[string]interface{}{"temp": 3650722201, "recycle": 1288490188, "hiberfil": 6871947673, "windowsOld": 20078972108, "wuCache": 2254857830}
}

func openInExplorer(p string)        {}
func openURL(u string)               {}
func recycle(p string) error         { return os.RemoveAll(p) }
func recycleBinSize() (int64, int)   { return 1288490188, 214 }
func emptyRecycleBin() error         { return nil }
func makeWritable(p string) error    { return os.Chmod(p, 0666) }
func makeWritableTree(p string) error { return nil }
func stopServices(n []string, j *Job)  {}
func startServices(n []string, j *Job) {}

func forceDeleteTree(p string, j *Job) (bool, int) {
	if why := protectedReason(p); why != "" {
		return false, 0
	}
	j.Logf("   (mock) takeown + icacls + kill processes")
	return os.RemoveAll(p) == nil, 0
}

func collectApps() []*App {
	mk := func(id, name, ver, pub, date, loc string, size int64, sig, signer, src string, hidden bool, why string) *App {
		return &App{ID: id, Name: name, Version: ver, Publisher: pub, InstallDate: date, InstallLocation: loc, Size: size, SizeSource: "registry",
			SigStatus: sig, Signer: signer, Source: src, Scope: "Machine (all users)", Arch: "64-bit", Hidden: hidden, HiddenWhy: why,
			Uninstall: `"C:\Program Files\` + name + `\uninstall.exe"`, RegKey: `HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\` + name, Exe: `C:\Program Files\` + name + `\` + name + `.exe`}
	}
	G := int64(1 << 30)
	M := int64(1 << 20)
	list := []*App{
		mk("a1", "Adobe Premiere Pro 2025", "25.1", "Adobe Inc.", "2026-09-12", "", 9*G, "Valid", "Adobe Inc.", "Win32", false, ""),
		mk("a2", "Adobe After Effects 2025", "25.0", "Adobe Inc.", "2026-09-12", "", 6*G, "Valid", "Adobe Inc.", "Win32", false, ""),
		mk("a3", "Google Chrome", "131.0.6778.86", "Google LLC", "2026-11-28", "", 980*M, "Valid", "Google LLC", "Win32", false, ""),
		mk("a4", "4K Video Downloader (cracked)", "4.21", "", "2026-03-02", "", 310*M, "NotSigned", "", "Win32", false, ""),
		mk("a5", "Realtek Audio Driver", "6.0.9600.1", "Realtek Semiconductor Corp.", "2025-12-01", "", 420*M, "Valid", "Realtek Semiconductor Corp.", "Win32", false, ""),
		mk("a6", "Microsoft Visual C++ 2015-2022 Redistributable (x64)", "14.40", "Microsoft Corporation", "2026-01-10", "", 24*M, "Valid", "Microsoft Corporation", "Win32", false, ""),
		mk("a7", "WinRAR 7.01 (64-bit)", "7.01", "win.rar GmbH", "2026-02-11", "", 9*M, "Valid", "win.rar GmbH", "Win32", false, ""),
		mk("a8", "Hidden Telemetry Helper", "1.0", "Unknown Ltd", "2025-08-01", "", 160*M, "HashMismatch", "Unknown Ltd", "Win32", true, "SystemComponent=1 flag — Windows Settings hides it on purpose"),
		mk("a9", "OBS Studio", "31.0", "OBS Project", "2026-10-04", "", 520*M, "Valid", "OBS Project", "Win32", false, ""),
		mk("a10", "Intel(R) Graphics Driver", "31.0.101", "Intel Corporation", "2026-06-01", "", 1400*M, "Valid", "Intel Corporation", "Win32", false, ""),
		{ID: "appx:1", Name: "WhatsApp", Version: "2.2450", Publisher: "WhatsApp Inc.", Source: "Store", Size: 380 * M, SigStatus: "Store", Signer: "Microsoft Store (verified)", Scope: "Store / Windows app", Arch: "—", InstallDate: "2026-07-14"},
		{ID: "appx:2", Name: "Microsoft.Windows.ShellExperienceHost", Version: "10.0", Publisher: "Microsoft", Source: "Store", Size: 60 * M, SigStatus: "System", Signer: "Microsoft Windows (System)", Scope: "Store / Windows app", Arch: "—", Hidden: true, HiddenWhy: "Built-in Windows system app — not shown in Settings", Essential: true, EssentialWhy: "Windows system app"},
	}
	for _, a := range list {
		if a.Source == "Store" {
			classifyOfficial(a)
		}
	}
	time.Sleep(600 * time.Millisecond)
	return list
}

func verifyAppSignatures() {
	time.Sleep(800 * time.Millisecond)
	appsMu.Lock()
	for _, a := range appsCache {
		if a.Source == "Unregistered" {
			a.SigStatus = "NotSigned"
		}
		classifyOfficial(a)
	}
	appsMu.Unlock()
}

func collectDrivers() ([]Driver, error) {
	return []Driver{
		{Name: "Intel(R) Iris(R) Xe Graphics", Class: "DISPLAY", Provider: "Intel Corporation", Version: "31.0.101.5590", Date: "2026-05-14", Inf: "oem42.inf", Signed: true, Signer: "Microsoft Windows Hardware Compatibility Publisher"},
		{Name: "Realtek(R) Audio", Class: "MEDIA", Provider: "Realtek Semiconductor Corp.", Version: "6.0.9600.1", Date: "2025-11-20", Inf: "oem17.inf", Signed: true, Signer: "Microsoft Windows Hardware Compatibility Publisher"},
		{Name: "Intel(R) Wi-Fi 6E AX211 160MHz", Class: "NET", Provider: "Intel", Version: "23.60.0.10", Date: "2026-03-01", Inf: "oem9.inf", Signed: true, Signer: "Microsoft Windows Hardware Compatibility Publisher"},
		{Name: "Standard SATA AHCI Controller", Class: "HDC", Provider: "Microsoft", Version: "10.0.26100.1", Date: "2006-06-21", Inf: "mshdc.inf", Signed: true, Signer: "Microsoft Windows"},
		{Name: "CH340 USB-Serial", Class: "PORTS", Provider: "wch.cn", Version: "3.5.2019.1", Date: "2019-01-30", Inf: "oem55.inf", Signed: true, Signer: "WCH"},
		{Name: "Virtual Audio Cable", Class: "MEDIA", Provider: "Unknown", Version: "1.0", Date: "2021-02-02", Inf: "oem61.inf", Signed: false, Signer: ""},
	}, nil
}

func leftoverRoots() []LeftRoot {
	b := filepath.Join(os.TempDir(), "ssx_mock")
	for _, d := range []string{"ProgramFiles/OldGame Studio/bin", "ProgramFiles/OBS Studio", "AppData/Roaming/Zoom", "AppData/Roaming/OldEditor", "AppData/Local/CapCut/User Data", "AppData/Local/EmptyApp"} {
		_ = os.MkdirAll(filepath.Join(b, d), 0755)
	}
	_ = os.WriteFile(filepath.Join(b, "ProgramFiles/OldGame Studio/bin/game.exe"), make([]byte, 3<<20), 0644)
	_ = os.WriteFile(filepath.Join(b, "AppData/Roaming/Zoom/data.db"), make([]byte, 5<<20), 0644)
	_ = os.WriteFile(filepath.Join(b, "AppData/Local/CapCut/User Data/cache.bin"), make([]byte, 9<<20), 0644)
	_ = os.WriteFile(filepath.Join(b, "AppData/Roaming/OldEditor/cfg.json"), []byte("{}"), 0644)
	old := time.Now().Add(-400 * 24 * time.Hour)
	_ = os.Chtimes(filepath.Join(b, "AppData/Roaming/Zoom/data.db"), old, old)
	return []LeftRoot{{filepath.Join(b, "ProgramFiles"), "Program Files", 2}, {filepath.Join(b, "AppData/Roaming"), "AppData\\Roaming", 2}, {filepath.Join(b, "AppData/Local"), "AppData\\Local", 2}}
}

func programRoots() []string { return []string{filepath.Join(os.TempDir(), "ssx_mock", "ProgramFiles")} }

func uninstallApp(a *App, mode string, j *Job) bool {
	j.Logf("(mock) " + mode + " uninstall " + a.Name)
	time.Sleep(time.Second)
	j.Logf("✔ done")
	return true
}

func cleanerTargets() []CleanTarget {
	t := os.TempDir()
	return []CleanTarget{
		{ID: "usertemp", Group: "Windows", Name: "Temporary files (your user)", Desc: "%TEMP% — only files older than 24 hours are removed.", Paths: []string{filepath.Join(t, "ssx_mock_temp")}, Default: true, Risk: "safe"},
		{ID: "recycle", Group: "Windows", Name: "Recycle Bin", Desc: "Empties the Recycle Bin — files cannot be restored.", Special: "recycle", Risk: "care"},
		{ID: "wu", Group: "Windows", Name: "Windows Update download cache", Desc: "Files of already-installed updates.", Paths: []string{"/usr/share/doc"}, Default: true, Risk: "safe"},
		{ID: "chrome", Group: "Browsers", Name: "Google Chrome cache", Desc: "Cache only — passwords and history stay safe.", Paths: []string{"/usr/share/locale"}, Default: true, Risk: "safe"},
		{ID: "adobe", Group: "Apps", Name: "Adobe media cache (Premiere / After Effects)", Desc: "Media Cache Files — rebuilt automatically.", Paths: []string{"/usr/share/man"}, Risk: "care"},
		{ID: "windowsold", Group: "Big wins", Name: "Previous Windows (Windows.old)", Desc: "You will not be able to roll back.", Paths: []string{"/usr/share/i18n"}, Special: "windowsold", Risk: "care"},
	}
}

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

var mockStartup = []StartupItem{
	{ID: "1", Name: "OneDrive", Command: `"C:\Program Files\Microsoft OneDrive\OneDrive.exe" /background`, Where: "Registry (current user)", Enabled: true, Signer: "Microsoft Corporation", Official: "official"},
	{ID: "2", Name: "Discord", Command: `C:\Users\user\AppData\Local\Discord\Update.exe --processStart Discord.exe`, Where: "Registry (current user)", Enabled: true, Signer: "Discord Inc.", Official: "official"},
	{ID: "3", Name: "SecurityHealth", Command: `%windir%\system32\SecurityHealthSystray.exe`, Where: "Registry (all users)", Enabled: true, Signer: "Microsoft Windows", Official: "official"},
	{ID: "4", Name: "UpdaterX", Command: `C:\Users\user\AppData\Roaming\upx\upx.exe -s`, Where: "Startup folder (current user)", Enabled: false, Official: "unofficial"},
}

func startupItems() []StartupItem { return mockStartup }
func setStartup(id string, en bool) error {
	for i := range mockStartup {
		if mockStartup[i].ID == id {
			mockStartup[i].Enabled = en
			return nil
		}
	}
	return errors.New("not found")
}

func speedStatus() map[string]interface{} {
	return map[string]interface{}{"plan": "Balanced", "hiberfil": 6871947673, "pagefile": 2684354560, "ramTotal": 16 << 30, "ramFree": 5 << 30, "ramLoad": 68, "startupOn": 3}
}

func runSpeedAction(a string, j *Job) bool {
	j.Logf("(mock) running " + a)
	time.Sleep(time.Second)
	j.Logf("✔ done")
	return true
}
