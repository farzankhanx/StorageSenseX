package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func itoa(n int) string               { return strconv.Itoa(n) }
func ftoa(f float64, prec int) string { return strconv.FormatFloat(f, 'f', prec, 64) }

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// protectedReason returns a non-empty reason when a path must never be deleted
// by the user-facing delete actions (Windows system, drive roots, profile roots…).
func protectedReason(p string) string {
	if p == "" {
		return "empty path"
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "invalid path"
	}
	c := filepath.Clean(abs)
	lc := c
	if runtime.GOOS == "windows" {
		lc = strings.ToLower(c)
	}
	sep := string(filepath.Separator)
	under := func(base string) bool {
		if base == "" {
			return false
		}
		b := filepath.Clean(base)
		if runtime.GOOS == "windows" {
			b = strings.ToLower(b)
		}
		return lc == b || strings.HasPrefix(lc, strings.TrimRight(b, sep)+sep)
	}
	equal := func(base string) bool {
		if base == "" {
			return false
		}
		b := filepath.Clean(base)
		if runtime.GOOS == "windows" {
			b = strings.ToLower(b)
		}
		return lc == b
	}

	// this program itself
	if exe, err := os.Executable(); err == nil {
		if equal(exe) {
			return "StorageSense X itself"
		}
	}
	if under(appDataDir()) {
		return "StorageSense X data"
	}

	if runtime.GOOS == "windows" {
		if len(lc) <= 3 && strings.HasSuffix(lc, `:\`) || len(lc) == 2 && lc[1] == ':' {
			return "A whole drive (root) cannot be deleted"
		}
		win := os.Getenv("SystemRoot")
		if win == "" {
			win = `C:\Windows`
		}
		if under(win) {
			return "Windows system folder — deleting it would break Windows"
		}
		sysDrive := os.Getenv("SystemDrive")
		if sysDrive == "" {
			sysDrive = "C:"
		}
		sd := sysDrive + `\`
		for _, s := range []string{"System Volume Information", "$Recycle.Bin", "Recovery", "Boot", "EFI", "$WinREAgent", "$SysReset", "Config.Msi", "Documents and Settings", "PerfLogs"} {
			if under(sd + s) {
				return "Windows system area"
			}
		}
		for _, f := range []string{"bootmgr", "BOOTNXT", "pagefile.sys", "hiberfil.sys", "swapfile.sys", "DumpStack.log.tmp"} {
			if equal(sd + f) {
				return "Windows system file (manage it from the Speed tab)"
			}
		}
		pf := os.Getenv("ProgramFiles")
		pfx := os.Getenv("ProgramFiles(x86)")
		pd := os.Getenv("ProgramData")
		up := os.Getenv("USERPROFILE")
		pub := os.Getenv("PUBLIC")
		for _, r := range []string{pf, pfx, pd, filepath.Join(pf, "Common Files"), filepath.Join(pfx, "Common Files"),
			sd + "Users", filepath.Join(sd+"Users", "Default"), filepath.Join(sd+"Users", "Default User"), filepath.Join(sd+"Users", "All Users"), pub,
			up, filepath.Join(up, "AppData"), os.Getenv("APPDATA"), os.Getenv("LOCALAPPDATA"), filepath.Join(up, "AppData", "LocalLow"),
			filepath.Join(up, "Desktop"), filepath.Join(up, "Documents"), filepath.Join(up, "Downloads"), filepath.Join(up, "Pictures"),
			filepath.Join(up, "Music"), filepath.Join(up, "Videos"), filepath.Join(up, "OneDrive"), filepath.Join(pd, "Microsoft"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft"), filepath.Join(os.Getenv("APPDATA"), "Microsoft"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Temp"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"),
		} {
			if equal(r) {
				return "Core system/user folder — delete items inside it, not the folder itself"
			}
		}
		for _, r := range []string{filepath.Join(pf, "WindowsApps"), filepath.Join(pf, "Windows Defender"), filepath.Join(pf, "Windows Defender Advanced Threat Protection"),
			filepath.Join(pd, "Microsoft", "Windows Defender"), filepath.Join(pf, "Windows NT"), filepath.Join(pfx, "Windows NT"),
			filepath.Join(pf, "Windows Security"), filepath.Join(pf, "Microsoft Update Health Tools"),
			filepath.Join(pd, "Microsoft", "Windows", "Start Menu"), filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu"),
		} {
			if under(r) {
				return "Protected part of Windows (Store apps / Defender)"
			}
		}
		if !expert() {
			for _, r := range []string{filepath.Join(pf, "Microsoft"), filepath.Join(pfx, "Microsoft"), filepath.Join(pf, "dotnet"), filepath.Join(pfx, "dotnet"),
				filepath.Join(pfx, "Microsoft", "EdgeWebView"), filepath.Join(pf, "Intel"), filepath.Join(pfx, "Intel"), filepath.Join(pf, "AMD"),
				filepath.Join(pf, "NVIDIA Corporation"), filepath.Join(pfx, "NVIDIA Corporation"), filepath.Join(pf, "Realtek"), filepath.Join(pfx, "Realtek"),
				filepath.Join(pd, "Package Cache")} {
				if under(r) {
					return "Driver/runtime files — can only be deleted in Expert Mode"
				}
			}
		}
		return ""
	}

	// non-windows (only used for testing the UI)
	if c == "/" {
		return "root"
	}
	for _, r := range []string{"/bin", "/boot", "/dev", "/etc", "/lib", "/lib64", "/proc", "/sbin", "/sys", "/usr", "/var/lib"} {
		if under(r) {
			return "system folder"
		}
	}
	if home, _ := os.UserHomeDir(); equal(home) {
		return "home folder"
	}
	return ""
}

// parseCmdExe splits an uninstall command line into (exe, rest)
func parseCmdExe(cmd string) (string, string) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return "", ""
	}
	if cmd[0] == '"' {
		if i := strings.Index(cmd[1:], `"`); i >= 0 {
			return cmd[1 : i+1], strings.TrimSpace(cmd[i+2:])
		}
		return strings.Trim(cmd, `"`), ""
	}
	l := strings.ToLower(cmd)
	if i := strings.Index(l, ".exe"); i >= 0 {
		return cmd[:i+4], strings.TrimSpace(cmd[i+4:])
	}
	parts := strings.SplitN(cmd, " ", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return parts[0], ""
}

// iconPath strips ",0" and quotes from a DisplayIcon value
func iconPath(v string) string {
	v = strings.TrimSpace(strings.Trim(strings.TrimSpace(v), `"`))
	if i := strings.LastIndex(v, ","); i > 2 {
		if _, err := strconv.Atoi(strings.TrimSpace(v[i+1:])); err == nil {
			v = strings.Trim(strings.TrimSpace(v[:i]), `"`)
		}
	}
	return expandPct(v)
}

// expandPct expands Windows style %VAR% references
func expandPct(s string) string {
	for {
		i := strings.Index(s, "%")
		if i < 0 {
			return s
		}
		j := strings.Index(s[i+1:], "%")
		if j < 0 {
			return s
		}
		name := s[i+1 : i+1+j]
		val := os.Getenv(name)
		if val == "" {
			return s
		}
		s = s[:i] + val + s[i+2+j:]
	}
}

// allowedURL only lets the UI open the author's own public links in the default browser.
func allowedURL(u string) bool {
	for _, p := range []string{"https://farzankhan.com", "https://github.com/", "https://www.instagram.com/", "https://instagram.com/", "https://www.youtube.com/", "https://youtube.com/"} {
		if strings.HasPrefix(u, p) && !strings.ContainsAny(u, "\"\\ <>\r\n\t") {
			return true
		}
	}
	return false
}
