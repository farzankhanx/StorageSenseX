//go:build windows

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/sys/windows/registry"
)

const uninstKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`

var guidRe = regexp.MustCompile(`(?i)^\{[0-9a-f-]{36}\}$`)
var msiInRe = regexp.MustCompile(`(?i)/[IX]\s*(\{[0-9a-f-]{36}\})`)

type regSrc struct {
	root  registry.Key
	hive  string
	view  uint32
	scope string
	arch  string
	tag   string
}

func collectApps() []*App {
	srcs := []regSrc{
		{registry.LOCAL_MACHINE, "HKLM", registry.WOW64_64KEY, "Machine (all users)", "64-bit", "HKLM64"},
		{registry.LOCAL_MACHINE, "HKLM", registry.WOW64_32KEY, "Machine (all users)", "32-bit", "HKLM32"},
		{registry.CURRENT_USER, "HKCU", registry.WOW64_64KEY, "Current user only", "", "HKCU"},
	}
	var apps []*App
	seenVisible := map[string]bool{}
	type pending struct {
		a      *App
		hidden bool
	}
	var all []pending

	for _, s := range srcs {
		k, err := registry.OpenKey(s.root, uninstKey, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE|s.view)
		if err != nil {
			continue
		}
		names, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, n := range names {
			sk, err := registry.OpenKey(s.root, uninstKey+`\`+n, registry.QUERY_VALUE|s.view)
			if err != nil {
				continue
			}
			gs := func(v string) string { x, _, _ := sk.GetStringValue(v); return strings.TrimSpace(x) }
			gi := func(v string) uint64 { x, _, _ := sk.GetIntegerValue(v); return x }
			name := gs("DisplayName")
			if name == "" || gs("ParentKeyName") != "" {
				sk.Close()
				continue
			}
			rt := strings.ToLower(gs("ReleaseType"))
			if rt == "update" || rt == "security update" || rt == "hotfix" || strings.HasPrefix(name, "Security Update for") || strings.HasPrefix(name, "Update for") {
				sk.Close()
				continue
			}
			a := &App{
				ID:              s.tag + `:` + n,
				Name:            name,
				Version:         gs("DisplayVersion"),
				Publisher:       gs("Publisher"),
				InstallLocation: strings.Trim(gs("InstallLocation"), `"`),
				Uninstall:       gs("UninstallString"),
				QuietUninstall:  gs("QuietUninstallString"),
				RegKey:          s.hive + `\` + uninstKey + `\` + n + map[uint32]string{registry.WOW64_32KEY: " [32-bit view]", registry.WOW64_64KEY: ""}[s.view],
				Scope:           s.scope,
				Arch:            s.arch,
				Source:          "Win32",
			}
			if a.Arch == "" {
				a.Arch = "—"
			}
			if d := gs("InstallDate"); len(d) == 8 {
				a.InstallDate = d[:4] + "-" + d[4:6] + "-" + d[6:]
			}
			if es := gi("EstimatedSize"); es > 0 {
				a.Size, a.SizeSource = int64(es)*1024, "registry"
			}
			if guidRe.MatchString(n) && gi("WindowsInstaller") == 1 {
				a.MsiGUID = n
			} else if m := msiInRe.FindStringSubmatch(a.Uninstall); m != nil {
				a.MsiGUID = m[1]
			}
			hidden := false
			if gi("SystemComponent") == 1 {
				hidden = true
				a.HiddenWhy = "SystemComponent=1 flag — Windows Settings hides it on purpose"
			} else if a.Uninstall == "" && a.MsiGUID == "" {
				hidden = true
				a.HiddenWhy = "Uninstall command missing — hidden or greyed out in Settings"
			} else if gi("NoRemove") == 1 {
				a.HiddenWhy = "NoRemove=1 — the Uninstall button is disabled in Settings"
			}
			a.Hidden = hidden
			// best exe for signature + derived location
			icon := iconPath(gs("DisplayIcon"))
			if strings.HasSuffix(strings.ToLower(icon), ".exe") && exists(icon) {
				a.Exe = icon
			}
			if a.InstallLocation == "" {
				a.InstallLocation = deriveLocation(a.Exe, a.Uninstall)
			}
			if a.InstallLocation != "" {
				a.InstallLocation = strings.TrimRight(expandPct(a.InstallLocation), `\`)
			}
			sk.Close()
			all = append(all, pending{a, hidden})
			if !hidden {
				seenVisible[normName(name)] = true
			}
		}
	}
	for _, p := range all {
		// hide-duplicates: MSI child components with the same name as a visible bundle
		if p.hidden && seenVisible[normName(p.a.Name)] {
			continue
		}
		apps = append(apps, p.a)
	}
	apps = append(apps, collectStoreApps()...)
	return apps
}

func deriveLocation(exe, uninstall string) string {
	cands := []string{}
	if exe != "" {
		cands = append(cands, filepath.Dir(exe))
	}
	if ue, _ := parseCmdExe(uninstall); ue != "" && !strings.Contains(strings.ToLower(ue), "msiexec") && !strings.Contains(strings.ToLower(ue), "rundll32") {
		cands = append(cands, filepath.Dir(expandPct(ue)))
	}
	for _, c := range cands {
		lc := strings.ToLower(c)
		if strings.Contains(lc, "package cache") || strings.Contains(lc, `\installer`) || strings.Contains(lc, `\windows\`) || strings.Contains(lc, "installshield installation information") {
			continue
		}
		if protectedReason(c) != "" {
			continue
		}
		// must be at least 2 levels below a drive root (e.g. C:\Program Files\App)
		if strings.Count(strings.TrimRight(c, `\`), `\`) < 2 {
			continue
		}
		if exists(c) {
			return c
		}
	}
	return ""
}

type appxPkg struct {
	Name     string `json:"Name"`
	Full     string `json:"Full"`
	Family   string `json:"Family"`
	Ver      string `json:"Ver"`
	Loc      string `json:"Loc"`
	Sig      string `json:"Sig"`
	NonRem   bool   `json:"NonRem"`
	Disp     string `json:"Disp"`
	Pub      string `json:"Pub"`
	Date     string `json:"Date"`
	Fw       bool   `json:"Fw"`
}

func collectStoreApps() []*App {
	script := `
$pk = Get-AppxPackage -AllUsers
if (-not $pk) { $pk = Get-AppxPackage }
$o = foreach ($p in $pk) {
  $fw = [bool]($p.IsFramework -or $p.IsResourcePackage)
  $disp = ''; $pub = ''
  if (-not $fw) { try { $m = Get-AppxPackageManifest -Package $p.PackageFullName; $disp = [string]$m.Package.Properties.DisplayName; $pub = [string]$m.Package.Properties.PublisherDisplayName } catch {} }
  $d = ''
  try { if ($p.InstallLocation) { $d = (Get-Item -LiteralPath $p.InstallLocation).CreationTime.ToString('yyyy-MM-dd') } } catch {}
  [pscustomobject]@{Name=$p.Name;Full=$p.PackageFullName;Family=$p.PackageFamilyName;Ver=[string]$p.Version;Loc=$p.InstallLocation;Sig=[string]$p.SignatureKind;NonRem=[bool]$p.NonRemovable;Disp=$disp;Pub=$pub;Date=$d;Fw=$fw}
}
ConvertTo-Json -InputObject @($o) -Compress -Depth 3`
	out, err := runPS(script, 3*time.Minute)
	if err != nil && out == "" {
		return nil
	}
	var pk []appxPkg
	if json.Unmarshal([]byte(out), &pk) != nil {
		return nil
	}
	seen := map[string]bool{}
	var apps []*App
	storeFamMu.Lock()
	for _, p := range pk {
		storeFamilies[strings.ToLower(p.Family)] = true
	}
	storeFamMu.Unlock()
	for _, p := range pk {
		if p.Fw || seen[p.Family] {
			continue
		}
		seen[p.Family] = true
		name := p.Disp
		if name == "" || strings.HasPrefix(name, "ms-resource:") {
			name = p.Name
		}
		pub := p.Pub
		if strings.HasPrefix(pub, "ms-resource:") {
			pub = ""
		}
		a := &App{
			ID: "appx:" + p.Family, Name: name, Version: p.Ver, Publisher: pub, InstallLocation: p.Loc,
			Source: "Store", Scope: "Store / Windows app", Arch: "—", PackageFullName: p.Full, PackageFamily: p.Family,
			SigStatus: p.Sig, InstallDate: p.Date,
		}
		switch p.Sig {
		case "System":
			a.Signer, a.Hidden, a.HiddenWhy = "Microsoft Windows (System)", true, "Built-in Windows system app — not shown in Settings"
		case "Store":
			a.Signer = "Microsoft Store (verified)"
		case "Developer":
			a.Signer = "Sideloaded (developer signed — not from the Store)"
		case "Enterprise":
			a.Signer = "Enterprise signed"
			a.SigStatus = "Valid"
		default:
			a.Signer = "Unsigned package"
		}
		if p.NonRem || p.Sig == "System" {
			a.Essential, a.EssentialWhy = true, "Windows system app — removing it may break Windows features"
		}
		classifyOfficial(a)
		apps = append(apps, a)
	}
	return apps
}

// ---------------------------------------------------------------- signatures

type sigRes struct {
	P string `json:"p"`
	S string `json:"s"`
	N string `json:"n"`
}

func checkSignatures(paths []string) map[string]sigRes {
	res := map[string]sigRes{}
	for i := 0; i < len(paths); i += 120 {
		end := i + 120
		if end > len(paths) {
			end = len(paths)
		}
		f, err := os.CreateTemp("", "ssx_sig_*.txt")
		if err != nil {
			continue
		}
		_, _ = f.WriteString("\ufeff" + strings.Join(paths[i:end], "\r\n"))
		f.Close()
		script := `$o = foreach ($p in (Get-Content -LiteralPath ` + psQuote(f.Name()) + ` -Encoding UTF8)) {
  if (-not $p) { continue }
  try { $s = Get-AuthenticodeSignature -LiteralPath $p -ErrorAction Stop; $n=''; if ($s.SignerCertificate) { $n = $s.SignerCertificate.GetNameInfo('SimpleName',$false) }; [pscustomobject]@{p=$p;s=[string]$s.Status;n=$n} } catch { [pscustomobject]@{p=$p;s='UnknownError';n=''} }
}
ConvertTo-Json -InputObject @($o) -Compress`
		out, _ := runPS(script, 4*time.Minute)
		os.Remove(f.Name())
		var rs []sigRes
		if json.Unmarshal([]byte(out), &rs) == nil {
			for _, r := range rs {
				res[strings.ToLower(r.P)] = r
			}
		}
	}
	return res
}

func verifyAppSignatures() {
	appsMu.Lock()
	type job struct {
		a                    *App
		exe, loc, uninstall string
	}
	var todo []job
	for _, a := range appsCache {
		if a.Source != "Store" {
			todo = append(todo, job{a, a.Exe, a.InstallLocation, a.Uninstall})
		}
	}
	appsMu.Unlock()

	// find the main exe of every app (outside the lock: touches disk)
	found := map[*App]string{}
	for _, t := range todo {
		exe := t.exe
		if exe == "" && t.loc != "" {
			exe = mainExe(t.loc)
		}
		if exe == "" {
			ue, _ := parseCmdExe(t.uninstall)
			ue = expandPct(ue)
			lu := strings.ToLower(ue)
			if ue != "" && !strings.Contains(lu, "msiexec") && !strings.Contains(lu, "rundll32") && exists(ue) {
				exe = ue
			}
		}
		found[t.a] = exe
	}

	var paths []string
	seen := map[string]bool{}
	appsMu.Lock()
	for _, t := range todo {
		a := t.a
		a.Exe = found[a]
		if a.Exe == "" {
			a.SigStatus = "NoFile"
			classifyOfficial(a)
			continue
		}
		if k := strings.ToLower(a.Exe); !seen[k] {
			seen[k] = true
			paths = append(paths, a.Exe)
		}
	}
	appsMu.Unlock()

	res := checkSignatures(paths)

	appsMu.Lock()
	for _, a := range appsCache {
		if a.Source == "Store" || a.Exe == "" {
			continue
		}
		if r, ok := res[strings.ToLower(a.Exe)]; ok {
			a.SigStatus, a.Signer = r.S, r.N
		} else {
			a.SigStatus = "UnknownError"
		}
		if a.SigStatus == "NotSupportedFileFormat" {
			a.SigStatus = "NotSigned"
		}
		classifyOfficial(a)
	}
	appsMu.Unlock()
}

// ---------------------------------------------------------------- drivers

func collectDrivers() ([]Driver, error) {
	script := `$o = Get-CimInstance Win32_PnPSignedDriver | Where-Object { $_.DeviceName } | ForEach-Object {
  $d=''; if ($_.DriverDate) { $d = $_.DriverDate.ToString('yyyy-MM-dd') }
  [pscustomobject]@{name=[string]$_.DeviceName;class=[string]$_.DeviceClass;provider=[string]$_.DriverProviderName;version=[string]$_.DriverVersion;date=$d;inf=[string]$_.InfName;signed=[bool]$_.IsSigned;signer=[string]$_.Signer;device=[string]$_.Manufacturer}
}
ConvertTo-Json -InputObject @($o) -Compress`
	out, err := runPS(script, 3*time.Minute)
	var list []Driver
	if e := json.Unmarshal([]byte(out), &list); e != nil {
		if err == nil {
			err = e
		}
		return nil, err
	}
	// de-dup identical rows
	seen := map[string]bool{}
	res := list[:0]
	for _, d := range list {
		k := d.Name + "|" + d.Inf + "|" + d.Version
		if seen[k] {
			continue
		}
		seen[k] = true
		res = append(res, d)
	}
	return res, nil
}

// ---------------------------------------------------------------- roots

func leftoverRoots() []LeftRoot {
	pf := os.Getenv("ProgramFiles")
	pfx := os.Getenv("ProgramFiles(x86)")
	pd := os.Getenv("ProgramData")
	roam := os.Getenv("APPDATA")
	local := os.Getenv("LOCALAPPDATA")
	up := os.Getenv("USERPROFILE")
	rs := []LeftRoot{
		{pf, "Program Files", 2},
		{pfx, "Program Files (x86)", 2},
		{pd, "ProgramData", 2},
		{roam, "AppData\\Roaming", 2},
		{local, "AppData\\Local", 2},
		{filepath.Join(local, "Programs"), "AppData\\Local\\Programs", 1},
		{filepath.Join(up, "AppData", "LocalLow"), "AppData\\LocalLow", 2},
		{filepath.Join(local, "Packages"), "Store app data", 1},
	}
	var out []LeftRoot
	seen := map[string]bool{}
	for _, r := range rs {
		if r.Path == "" || seen[strings.ToLower(r.Path)] {
			continue
		}
		seen[strings.ToLower(r.Path)] = true
		out = append(out, r)
	}
	return out
}

func programRoots() []string {
	return []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"), os.Getenv("SystemDrive") + `\`}
}

// ---------------------------------------------------------------- uninstall

func uninstallApp(a *App, mode string, j *Job) bool {
	force := mode == "force"
	j.Logf("App: " + a.Name + "  (" + a.Source + ")")
	if a.Source == "Store" {
		return removeStoreApp(a, force, j)
	}
	if !force {
		cmd := a.Uninstall
		if a.MsiGUID != "" {
			cmd = "MsiExec.exe /X" + a.MsiGUID
		}
		if cmd == "" {
			j.Logf("✖ This app has no uninstaller → use 'Force Remove'")
			return false
		}
		exe, tail := parseCmdExe(expandPct(cmd))
		if strings.EqualFold(filepath.Base(exe), "msiexec.exe") || strings.EqualFold(exe, "msiexec") {
			exe = filepath.Join(os.Getenv("SystemRoot"), "System32", "msiexec.exe")
			tail = msiInRe.ReplaceAllString(tail, "/X$1")
		}
		j.Logf("Starting uninstaller: " + exe + " " + tail)
		j.Logf("(Complete the steps in the uninstaller window…)")
		code, err := runCmdLine(exe, tail, false, 90*time.Minute)
		if err != nil {
			j.Logf("Uninstaller error: " + err.Error())
		}
		j.Logf("Uninstaller closed (exit code " + itoa(code) + ")")
		time.Sleep(1500 * time.Millisecond)
		if regKeyExists(a) {
			j.Logf("⚠ The app is still registered — it may have been cancelled or needs a restart. If it remains, use 'Force Remove'.")
			return false
		}
		j.Logf("✔ Uninstalled. Check the 'Leftover Folders' tab for remaining files.")
		return true
	}

	// ---------------- FORCE
	j.Logf("⚡ FORCE REMOVE started")
	loc := a.InstallLocation
	if loc != "" {
		if why := protectedReason(loc); why != "" || strings.Count(strings.TrimRight(loc, `\`), `\`) < 1 {
			j.Logf("⚠ Install folder looks protected or invalid, leaving it untouched: " + loc)
			loc = ""
		}
	}
	// 1. silent uninstaller (if any) — max 10 min
	if a.MsiGUID != "" {
		j.Logf("1) MSI silent uninstall: msiexec /x " + a.MsiGUID + " /qn")
		code, err := runCmdLine(filepath.Join(os.Getenv("SystemRoot"), "System32", "msiexec.exe"), "/x "+a.MsiGUID+" /qn /norestart", true, 10*time.Minute)
		j.Logf("   exit code " + itoa(code) + errSuffix(err))
	} else if a.QuietUninstall != "" {
		exe, tail := parseCmdExe(expandPct(a.QuietUninstall))
		j.Logf("1) Silent uninstaller: " + filepath.Base(exe) + " " + tail)
		code, err := runCmdLine(exe, tail, true, 10*time.Minute)
		j.Logf("   exit code " + itoa(code) + errSuffix(err))
	} else if exe, _ := parseCmdExe(expandPct(a.Uninstall)); exe != "" && exists(exe) {
		b := strings.ToLower(filepath.Base(exe))
		if regexp.MustCompile(`^unins\d+\.exe$`).MatchString(b) {
			j.Logf("1) Inno uninstaller silent mode")
			code, err := runCmdLine(exe, "/VERYSILENT /SUPPRESSMSGBOXES /NORESTART", true, 10*time.Minute)
			j.Logf("   exit code " + itoa(code) + errSuffix(err))
		} else {
			j.Logf("1) No silent uninstaller found — running force cleanup")
		}
	} else {
		j.Logf("1) Uninstaller missing — running force cleanup")
	}

	if loc != "" && exists(loc) {
		// 2. stop running processes
		j.Logf("2) Closing programs running from this folder…")
		killProcessesUnder(loc, j)
		// 3. services
		j.Logf("3) Removing this app's Windows services…")
		removeServicesUnder(loc, j)
		// 4. delete folder
		j.Logf("4) Install folder force delete: " + loc)
		ok, pend := forceDeleteTree(loc, j)
		if ok {
			j.Logf("   ✔ folder removed")
		} else if pend > 0 {
			j.Logf("   ⏳ " + itoa(pend) + " locked files will be deleted after RESTART")
		}
	} else {
		j.Logf("2-4) Install folder not found / already removed")
	}
	// 5. registry entry
	if a.Source != "Unregistered" && regKeyExists(a) {
		j.Logf("5) Removing registry entry: " + a.RegKey)
		if err := deleteRegKey(a); err != nil {
			j.Logf("   ✖ " + err.Error())
		} else {
			j.Logf("   ✔ entry removed")
		}
	}
	// 6. shortcuts
	j.Logf("6) Cleaning Start Menu / Desktop shortcuts…")
	removeShortcuts(a.Name, loc, j)
	j.Logf("✔ Force Remove complete. Check the 'Leftover Folders' tab for remaining AppData.")
	return true
}

func errSuffix(err error) string {
	if err != nil {
		return " (" + err.Error() + ")"
	}
	return ""
}

func regViewOf(a *App) (registry.Key, string, uint32) {
	tag := strings.SplitN(a.ID, ":", 2)
	if len(tag) != 2 {
		return 0, "", 0
	}
	switch tag[0] {
	case "HKLM64":
		return registry.LOCAL_MACHINE, uninstKey + `\` + tag[1], registry.WOW64_64KEY
	case "HKLM32":
		return registry.LOCAL_MACHINE, uninstKey + `\` + tag[1], registry.WOW64_32KEY
	case "HKCU":
		return registry.CURRENT_USER, uninstKey + `\` + tag[1], registry.WOW64_64KEY
	}
	return 0, "", 0
}

func regKeyExists(a *App) bool {
	root, path, view := regViewOf(a)
	if path == "" {
		return false
	}
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE|view)
	if err != nil {
		return false
	}
	k.Close()
	return true
}

func deleteRegKey(a *App) error {
	root, path, view := regViewOf(a)
	if path == "" {
		return errStr("registry path not found")
	}
	hive := map[registry.Key]string{registry.LOCAL_MACHINE: "HKLM", registry.CURRENT_USER: "HKCU"}[root]
	flag := "/reg:64"
	if view == registry.WOW64_32KEY {
		flag = "/reg:32"
	}
	out, err := runCmd(time.Minute, "reg.exe", "delete", hive+`\`+path, "/f", flag)
	if err != nil {
		return errStr(strings.TrimSpace(out))
	}
	return nil
}

func removeStoreApp(a *App, force bool, j *Job) bool {
	j.Logf("Removing Store app: " + a.PackageFullName)
	script := `try { Remove-AppxPackage -Package ` + psQuote(a.PackageFullName) + ` -AllUsers -ErrorAction Stop; 'OK' } catch { try { Remove-AppxPackage -Package ` + psQuote(a.PackageFullName) + ` -ErrorAction Stop; 'OK' } catch { 'ERR: ' + $_.Exception.Message } }`
	out, _ := runPS(script, 5*time.Minute)
	j.Logf("  " + out)
	ok := strings.HasPrefix(out, "OK")
	if force {
		// stop it coming back for new users
		name := strings.SplitN(a.PackageFamily, "_", 2)[0]
		ps := `Get-AppxProvisionedPackage -Online | Where-Object { $_.DisplayName -eq ` + psQuote(name) + ` } | ForEach-Object { Remove-AppxProvisionedPackage -Online -PackageName $_.PackageName | Out-Null; 'Provisioned package also removed: ' + $_.PackageName }`
		if o, _ := runPS(ps, 5*time.Minute); o != "" {
			j.Logf("  " + o)
		}
		data := filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages", a.PackageFamily)
		if exists(data) {
			j.Logf("  Removing app data folder: " + data)
			forceDeleteTree(data, j)
		}
		ok = true
	}
	if ok {
		j.Logf("✔ Done")
	}
	return ok
}

func killProcessesUnder(dir string, j *Job) {
	script := `$d = ` + psQuote(strings.TrimRight(dir, `\`)+`\`) + `
Get-CimInstance Win32_Process | Where-Object { $_.ExecutablePath -and $_.ExecutablePath.StartsWith($d, [StringComparison]::OrdinalIgnoreCase) } | ForEach-Object {
  try { Stop-Process -Id $_.ProcessId -Force -ErrorAction Stop; 'Closed: ' + $_.Name + ' (PID ' + $_.ProcessId + ')' } catch { 'Could not close: ' + $_.Name }
}`
	out, _ := runPS(script, 2*time.Minute)
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			j.Logf("   " + l)
		}
	}
}

func removeServicesUnder(dir string, j *Job) {
	script := `$d = ` + psQuote(strings.ToLower(strings.TrimRight(dir, `\`))) + `
Get-CimInstance Win32_Service | Where-Object { $_.PathName -and $_.PathName.ToLower().Contains($d) } | ForEach-Object {
  $n = $_.Name
  try { Stop-Service -Name $n -Force -ErrorAction SilentlyContinue } catch {}
  $r = & sc.exe delete $n 2>&1
  'Service removed: ' + $n + ' (' + $_.DisplayName + ')'
}`
	out, _ := runPS(script, 3*time.Minute)
	any := false
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			any = true
			j.Logf("   " + l)
		}
	}
	if !any {
		j.Logf("   no services found")
	}
}

func removeShortcuts(name, loc string, j *Job) {
	pd := os.Getenv("ProgramData")
	roam := os.Getenv("APPDATA")
	dirs := []string{
		filepath.Join(pd, `Microsoft\Windows\Start Menu\Programs`),
		filepath.Join(roam, `Microsoft\Windows\Start Menu\Programs`),
		filepath.Join(os.Getenv("PUBLIC"), "Desktop"),
		filepath.Join(os.Getenv("USERPROFILE"), "Desktop"),
		filepath.Join(os.Getenv("USERPROFILE"), "OneDrive", "Desktop"),
	}
	var qs []string
	for _, d := range dirs {
		qs = append(qs, psQuote(d))
	}
	nn := normName(name)
	script := `$name = ` + psQuote(nn) + `; $loc = ` + psQuote(strings.ToLower(strings.TrimRight(loc, `\`))) + `
$sh = New-Object -ComObject WScript.Shell
foreach ($root in @(` + strings.Join(qs, ",") + `)) {
  if (-not (Test-Path -LiteralPath $root)) { continue }
  Get-ChildItem -LiteralPath $root -Recurse -Filter *.lnk -ErrorAction SilentlyContinue | ForEach-Object {
    $t = ''; try { $t = $sh.CreateShortcut($_.FullName).TargetPath.ToLower() } catch {}
    $b = ($_.BaseName.ToLower() -replace '[^a-z0-9]','')
    $hit = ($loc -and $t -and $t.StartsWith($loc)) -or ($name.Length -ge 4 -and $b -eq $name)
    if ($hit) { Remove-Item -LiteralPath $_.FullName -Force; 'Shortcut removed: ' + $_.FullName }
  }
  if ($root -like '*Start Menu*') {
    Get-ChildItem -LiteralPath $root -Directory -ErrorAction SilentlyContinue | Where-Object { (($_.Name.ToLower() -replace '[^a-z0-9]','') -eq $name) -and $name.Length -ge 4 } | ForEach-Object { Remove-Item -LiteralPath $_.FullName -Recurse -Force; 'Start Menu folder removed: ' + $_.FullName }
  }
}`
	out, _ := runPS(script, 2*time.Minute)
	any := false
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			any = true
			j.Logf("   " + l)
		}
	}
	if !any {
		j.Logf("   no shortcuts found")
	}
}
