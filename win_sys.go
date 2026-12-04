//go:build windows

package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	user32   = windows.NewLazySystemDLL("user32.dll")

	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetTickCount64       = kernel32.NewProc("GetTickCount64")
	procEmptyWorkingSet      = kernel32.NewProc("K32EmptyWorkingSet")
	procSHFileOperationW     = shell32.NewProc("SHFileOperationW")
	procSHQueryRecycleBinW   = shell32.NewProc("SHQueryRecycleBinW")
	procSHEmptyRecycleBinW   = shell32.NewProc("SHEmptyRecycleBinW")
	procMessageBoxW          = user32.NewProc("MessageBoxW")
	procShowWindow           = user32.NewProc("ShowWindow")
)

func init() {
	// no "insert disk" popups for empty card readers / DVD drives
	windows.SetErrorMode(windows.SEM_FAILCRITICALERRORS | windows.SEM_NOOPENFILEERRORBOX)
}

const createNoWindow = 0x08000000

func appDataDir() string {
	b := os.Getenv("LOCALAPPDATA")
	if b == "" {
		b = os.TempDir()
	}
	return filepath.Join(b, "StorageSenseX")
}

func fatalBox(msg string) {
	t, _ := windows.UTF16PtrFromString(AppName)
	m, _ := windows.UTF16PtrFromString(msg)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}

// ---------------------------------------------------------------- window

func openWindow(url string) {
	wv := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  filepath.Join(appDataDir(), "webview"),
		WindowOptions: webview2.WindowOptions{
			Title:  AppName,
			Width:  1380,
			Height: 880,
			IconId: 1,
			Center: true,
		},
	})
	if wv == nil {
		// WebView2 runtime missing -> use default browser
		u, _ := windows.UTF16PtrFromString(url)
		op, _ := windows.UTF16PtrFromString("open")
		windows.ShellExecute(0, op, u, nil, nil, windows.SW_SHOWNORMAL)
		t, _ := windows.UTF16PtrFromString(AppName)
		m, _ := windows.UTF16PtrFromString("StorageSense X has opened in your web browser.\n\n(WebView2 was not found, so the browser is used instead.)\n\nPress OK to close the app.")
		procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x40)
		return
	}
	defer wv.Destroy()
	if h := wv.Window(); h != nil {
		procShowWindow.Call(uintptr(h), 3) // SW_MAXIMIZE
	}
	wv.Navigate(url)
	wv.Run()
}

// ---------------------------------------------------------------- process helpers

func hiddenAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

func decodeOut(b []byte) string {
	// some tools (sfc) write UTF-16LE
	if len(b) >= 4 && b[1] == 0 && b[3] == 0 {
		u := make([]uint16, len(b)/2)
		for i := range u {
			u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
		}
		return string(utf16.Decode(u))
	}
	return string(b)
}

func runCmd(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.SysProcAttr = hiddenAttr()
	out, err := c.CombinedOutput()
	return decodeOut(out), err
}

// runCmdLine runs an exe with a verbatim command line tail (for uninstall strings)
func runCmdLine(exe, tail string, hidden bool, timeout time.Duration) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, exe)
	attr := &syscall.SysProcAttr{CmdLine: `"` + exe + `" ` + tail}
	if hidden {
		attr.HideWindow = true
		attr.CreationFlags = createNoWindow
	}
	c.SysProcAttr = attr
	err := c.Run()
	code := 0
	if c.ProcessState != nil {
		code = c.ProcessState.ExitCode()
	}
	if ctx.Err() == context.DeadlineExceeded {
		return code, ctx.Err()
	}
	return code, err
}

// runStream runs a command and streams its output lines into the job log
func runStream(j *Job, timeout time.Duration, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.SysProcAttr = hiddenAttr()
	pr, pw := io.Pipe()
	c.Stdout, c.Stderr = pw, pw
	if err := c.Start(); err != nil {
		return err
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		r := bufio.NewReader(pr)
		var line []byte
		last := ""
		flush := func() {
			s := strings.TrimSpace(strings.ReplaceAll(string(line), "\x00", ""))
			line = line[:0]
			if s != "" && s != last {
				last = s
				j.Logf("  " + s)
			}
		}
		for {
			b, err := r.ReadByte()
			if err != nil {
				flush()
				return
			}
			if b == '\n' || b == '\r' {
				flush()
				continue
			}
			line = append(line, b)
		}
	}()
	err := c.Wait()
	pw.Close()
	wg.Wait()
	return err
}

func psEncode(script string) string {
	full := "[Console]::OutputEncoding=[Text.Encoding]::UTF8;$ProgressPreference='SilentlyContinue';$ErrorActionPreference='SilentlyContinue';" + script
	u := utf16.Encode([]rune(full))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		b[2*i] = byte(v)
		b[2*i+1] = byte(v >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func runPS(script string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", psEncode(script))
	c.SysProcAttr = hiddenAttr()
	out, err := c.Output()
	return strings.TrimSpace(strings.TrimPrefix(string(out), "\ufeff")), err
}

// psQuote makes a single-quoted PowerShell string literal
func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// ---------------------------------------------------------------- system info

type Drive struct {
	Root  string `json:"root"`
	Label string `json:"label"`
	FS    string `json:"fs"`
	Type  string `json:"type"`
	Total int64  `json:"total"`
	Free  int64  `json:"free"`
}

func getDrives() []Drive {
	var out []Drive
	mask, _ := windows.GetLogicalDrives()
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		rp, _ := windows.UTF16PtrFromString(root)
		t := windows.GetDriveType(rp)
		typ := map[uint32]string{2: "USB / Removable", 3: "Local disk", 4: "Network", 5: "CD/DVD", 6: "RAM disk"}[t]
		if typ == "" || t == 5 {
			continue
		}
		var free, total, tfree uint64
		if err := windows.GetDiskFreeSpaceEx(rp, &free, &total, &tfree); err != nil {
			continue
		}
		name := make([]uint16, 261)
		fsn := make([]uint16, 261)
		_ = windows.GetVolumeInformation(rp, &name[0], 261, nil, nil, nil, &fsn[0], 261)
		out = append(out, Drive{Root: root, Label: windows.UTF16ToString(name), FS: windows.UTF16ToString(fsn), Type: typ, Total: int64(total), Free: int64(tfree)})
	}
	return out
}

type memStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

func memStatus() memStatusEx {
	var m memStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m)))
	return m
}

func regStr(root registry.Key, path, name string) string {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return ""
	}
	defer k.Close()
	s, _, _ := k.GetStringValue(name)
	return s
}

func sysInfo() map[string]interface{} {
	cv := `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
	prod := regStr(registry.LOCAL_MACHINE, cv, "ProductName")
	build := regStr(registry.LOCAL_MACHINE, cv, "CurrentBuild")
	if b := atoiSafe(build); b >= 22000 {
		prod = strings.Replace(prod, "Windows 10", "Windows 11", 1)
	}
	disp := regStr(registry.LOCAL_MACHINE, cv, "DisplayVersion")
	cpu := strings.TrimSpace(regStr(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "ProcessorNameString"))
	host, _ := os.Hostname()
	m := memStatus()
	up, _, _ := procGetTickCount64.Call()
	return map[string]interface{}{
		"os": prod + " " + disp, "build": build, "cpu": cpu, "host": host, "user": os.Getenv("USERNAME"),
		"ramTotal": m.TotalPhys, "ramFree": m.AvailPhys, "ramLoad": m.MemoryLoad,
		"uptimeHours": float64(up) / 3600000.0,
		"model": regStr(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\BIOS`, "SystemProductName"),
		"maker": regStr(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\BIOS`, "SystemManufacturer"),
	}
}

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func isAdmin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

var (
	qwMu    sync.Mutex
	qwCache map[string]interface{}
	qwTime  time.Time
)

func quickWins() map[string]interface{} {
	qwMu.Lock()
	defer qwMu.Unlock()
	if qwCache != nil && time.Since(qwTime) < 45*time.Second {
		return qwCache
	}
	sd := os.Getenv("SystemDrive") + `\`
	tmp1, _, _ := dirSize(os.Getenv("TEMP"), 300000)
	tmp2, _, _ := dirSize(filepath.Join(os.Getenv("SystemRoot"), "Temp"), 300000)
	rb, _ := recycleBinSize()
	var hib int64
	if st, err := os.Stat(sd + "hiberfil.sys"); err == nil {
		hib = st.Size()
	}
	var wold int64
	if _, err := os.Stat(sd + "Windows.old"); err == nil {
		wold, _, _ = dirSize(sd+"Windows.old", 0)
	}
	wu, _, _ := dirSize(filepath.Join(os.Getenv("SystemRoot"), "SoftwareDistribution", "Download"), 0)
	qwCache = map[string]interface{}{"temp": tmp1 + tmp2, "recycle": rb, "hiberfil": hib, "windowsOld": wold, "wuCache": wu}
	qwTime = time.Now()
	return qwCache
}

func openURL(u string) {
	c := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u)
	_ = c.Start()
}

func openInExplorer(p string) {
	if p == "" {
		return
	}
	c := exec.Command("explorer.exe")
	st, err := os.Stat(p)
	if err == nil && st.IsDir() {
		c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe "` + p + `"`}
	} else {
		c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + p + `"`}
	}
	_ = c.Start()
}

// ---------------------------------------------------------------- recycle bin

type shFileOp struct {
	Hwnd          uintptr
	Func          uint32
	From          *uint16
	To            *uint16
	Flags         uint16
	Aborted       int32
	NameMappings  uintptr
	ProgressTitle *uint16
}

func recycle(p string) error {
	u := utf16.Encode([]rune(p))
	u = append(u, 0, 0)
	op := shFileOp{Func: 3, From: &u[0], Flags: 0x40 | 0x10 | 0x4 | 0x400}
	r, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if r != 0 {
		return syscall.Errno(r)
	}
	if op.Aborted != 0 {
		return errStr("cancelled")
	}
	if exists(p) {
		return errStr("the file still exists (it may be in use)")
	}
	return nil
}

type errStr string

func (e errStr) Error() string { return string(e) }

type shQueryRB struct {
	Size  uint32
	Bytes int64
	Items int64
}

func recycleBinSize() (int64, int) {
	q := shQueryRB{Size: uint32(unsafe.Sizeof(shQueryRB{}))}
	procSHQueryRecycleBinW.Call(0, uintptr(unsafe.Pointer(&q)))
	return q.Bytes, int(q.Items)
}

func emptyRecycleBin() error {
	if sz, n := recycleBinSize(); sz == 0 && n == 0 {
		return nil
	}
	r, _, _ := procSHEmptyRecycleBinW.Call(0, 0, 1|2|4)
	if r != 0 {
		if sz, _ := recycleBinSize(); sz == 0 {
			return nil
		}
		return syscall.Errno(r)
	}
	return nil
}
