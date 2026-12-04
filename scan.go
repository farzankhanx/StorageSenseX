package main

import (
	"container/heap"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Storage scanner: walks a root in parallel, keeps per-folder totals,
// the biggest files and per-type totals. Files of a folder are listed
// live from disk when the user opens it, so memory stays small.

type dirAgg struct {
	Size  int64
	Files int64
	Dirs  int64
}

type FileEntry struct {
	Path string    `json:"path"`
	Name string    `json:"name"`
	Size int64     `json:"size"`
	Mod  time.Time `json:"mod"`
}

type fileHeap []FileEntry

func (h fileHeap) Len() int            { return len(h) }
func (h fileHeap) Less(i, j int) bool  { return h[i].Size < h[j].Size }
func (h fileHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *fileHeap) Push(x interface{}) { *h = append(*h, x.(FileEntry)) }
func (h *fileHeap) Pop() interface{} {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

type scanState struct {
	mu       sync.Mutex
	Root     string
	Running  bool
	Done     bool
	Err      string
	Start    time.Time
	End      time.Time
	files    int64
	dirs     int64
	bytes    int64
	denied   int64
	dirsMap  map[string]*dirAgg // key: lower-case clean path
	top      fileHeap
	types    map[string]*typeAgg
	cancel   int32
}

type typeAgg struct {
	Cat   string `json:"cat"`
	Ext   string `json:"ext"`
	Size  int64  `json:"size"`
	Count int64  `json:"count"`
}

var scan = &scanState{}

const topN = 300

func keyOf(p string) string {
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		p = strings.ToLower(p)
	}
	return p
}

func startScan(root string) error {
	root = filepath.Clean(root)
	if runtime.GOOS == "windows" && len(root) == 2 && root[1] == ':' {
		root += `\`
	}
	st, err := os.Stat(root)
	if err != nil {
		return errors.New("Path not found: " + root)
	}
	if !st.IsDir() {
		return errors.New("Not a folder: " + root)
	}
	scan.mu.Lock()
	if scan.Running {
		scan.mu.Unlock()
		return errors.New("A scan is already running")
	}
	scan.Root = root
	scan.Running, scan.Done, scan.Err = true, false, ""
	scan.Start = time.Now()
	scan.files, scan.dirs, scan.bytes, scan.denied = 0, 0, 0, 0
	scan.dirsMap = map[string]*dirAgg{}
	scan.top = fileHeap{}
	scan.types = map[string]*typeAgg{}
	atomic.StoreInt32(&scan.cancel, 0)
	scan.mu.Unlock()

	go runScan(root)
	return nil
}

func stopScan() { atomic.StoreInt32(&scan.cancel, 1) }

func runScan(root string) {
	workers := runtime.NumCPU() * 4
	if workers < 8 {
		workers = 8
	}
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup

	// local accumulation per directory; totals are rolled up afterwards
	type local struct {
		path  string
		size  int64
		files int64
		subs  []string
	}
	var mu sync.Mutex
	locals := map[string]*local{}

	var walk func(dir string)
	walk = func(dir string) {
		defer wg.Done()
		if atomic.LoadInt32(&scan.cancel) == 1 {
			return
		}
		sem <- struct{}{}
		ents, err := os.ReadDir(dir)
		<-sem
		l := &local{path: dir}
		if err != nil {
			atomic.AddInt64(&scan.denied, 1)
		}
		var bigs []FileEntry
		var exts = map[string][2]int64{}
		for _, e := range ents {
			t := e.Type()
			if t&(os.ModeSymlink|os.ModeIrregular) != 0 {
				continue // junctions / symlinks: skip to avoid double counting
			}
			full := filepath.Join(dir, e.Name())
			if e.IsDir() {
				l.subs = append(l.subs, full)
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			sz := info.Size()
			l.size += sz
			l.files++
			ext := strings.ToLower(filepath.Ext(e.Name()))
			v := exts[ext]
			v[0] += sz
			v[1]++
			exts[ext] = v
			if sz > 1<<20 {
				bigs = append(bigs, FileEntry{Path: full, Name: e.Name(), Size: sz, Mod: info.ModTime()})
			}
		}
		atomic.AddInt64(&scan.files, l.files)
		atomic.AddInt64(&scan.dirs, 1)
		atomic.AddInt64(&scan.bytes, l.size)

		mu.Lock()
		locals[keyOf(dir)] = l
		mu.Unlock()

		scan.mu.Lock()
		for _, b := range bigs {
			if scan.top.Len() < topN {
				heap.Push(&scan.top, b)
			} else if b.Size > scan.top[0].Size {
				scan.top[0] = b
				heap.Fix(&scan.top, 0)
			}
		}
		for ext, v := range exts {
			ta := scan.types[ext]
			if ta == nil {
				ta = &typeAgg{Ext: ext, Cat: categoryOf(ext)}
				scan.types[ext] = ta
			}
			ta.Size += v[0]
			ta.Count += v[1]
		}
		scan.mu.Unlock()

		for _, s := range l.subs {
			wg.Add(1)
			go walk(s)
		}
	}
	wg.Add(1)
	walk(root)
	wg.Wait()

	// roll up sizes bottom-up
	agg := map[string]*dirAgg{}
	var roll func(k string) *dirAgg
	roll = func(k string) *dirAgg {
		if a, ok := agg[k]; ok {
			return a
		}
		l := locals[k]
		a := &dirAgg{}
		agg[k] = a
		if l == nil {
			return a
		}
		a.Size, a.Files = l.size, l.files
		for _, s := range l.subs {
			c := roll(keyOf(s))
			a.Size += c.Size
			a.Files += c.Files
			a.Dirs += 1 + c.Dirs
		}
		return a
	}
	roll(keyOf(root))

	scan.mu.Lock()
	scan.dirsMap = agg
	scan.Running, scan.Done = false, true
	if atomic.LoadInt32(&scan.cancel) == 1 {
		scan.Err = "Scan was stopped — sizes may be incomplete"
	}
	scan.End = time.Now()
	scan.mu.Unlock()
}

func scanStatus() map[string]interface{} {
	scan.mu.Lock()
	defer scan.mu.Unlock()
	el := time.Since(scan.Start)
	if !scan.Running && !scan.End.IsZero() {
		el = scan.End.Sub(scan.Start)
	}
	return map[string]interface{}{
		"root": scan.Root, "running": scan.Running, "done": scan.Done, "err": scan.Err,
		"files": atomic.LoadInt64(&scan.files), "dirs": atomic.LoadInt64(&scan.dirs),
		"bytes": atomic.LoadInt64(&scan.bytes), "denied": atomic.LoadInt64(&scan.denied),
		"elapsed": el.Seconds(),
	}
}

type DirItem struct {
	Name   string    `json:"name"`
	Path   string    `json:"path"`
	IsDir  bool      `json:"isDir"`
	Size   int64     `json:"size"` // -1 = not scanned
	Files  int64     `json:"files"`
	Mod    time.Time `json:"mod"`
	Ext    string    `json:"ext"`
	Cat    string    `json:"cat"`
	Link   bool      `json:"link"`
	Locked string    `json:"locked,omitempty"` // protected reason
}

func listDir(p string) (map[string]interface{}, error) {
	if p == "" {
		return nil, errors.New("path is required")
	}
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" && len(p) == 2 && p[1] == ':' {
		p += `\`
	}
	ents, err := os.ReadDir(p)
	if err != nil {
		return nil, errors.New("Could not open folder: " + err.Error())
	}
	scan.mu.Lock()
	m := scan.dirsMap
	done := scan.Done
	scan.mu.Unlock()

	items := make([]DirItem, 0, len(ents))
	var total int64
	for _, e := range ents {
		full := filepath.Join(p, e.Name())
		it := DirItem{Name: e.Name(), Path: full, IsDir: e.IsDir(), Size: -1}
		if e.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			it.Link = true
		}
		if info, err := e.Info(); err == nil {
			it.Mod = info.ModTime()
			if !e.IsDir() {
				it.Size = info.Size()
			}
		}
		if e.IsDir() {
			if done && m != nil && !it.Link {
				if a, ok := m[keyOf(full)]; ok {
					it.Size, it.Files = a.Size, a.Files
				}
			}
			if it.Link {
				it.Size = 0
			}
		} else {
			it.Ext = strings.ToLower(filepath.Ext(e.Name()))
			it.Cat = categoryOf(it.Ext)
			it.Files = 1
		}
		it.Locked = protectedReason(full)
		if it.Size > 0 {
			total += it.Size
		}
		items = append(items, it)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Size != items[j].Size {
			return items[i].Size > items[j].Size
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	parent := filepath.Dir(p)
	if parent == p {
		parent = ""
	}
	var dirTotal int64 = -1
	if done && m != nil {
		if a, ok := m[keyOf(p)]; ok {
			dirTotal = a.Size
		}
	}
	if dirTotal < 0 {
		dirTotal = total
	}
	return map[string]interface{}{
		"path": p, "parent": parent, "items": items, "total": dirTotal,
		"scanned": done && m != nil && m[keyOf(p)] != nil,
		"locked":  protectedReason(p),
	}, nil
}

func topFiles() []FileEntry {
	scan.mu.Lock()
	out := make([]FileEntry, len(scan.top))
	copy(out, scan.top)
	scan.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Size > out[j].Size })
	// drop files that no longer exist (deleted after scan)
	res := out[:0]
	for _, f := range out {
		if _, err := os.Stat(f.Path); err == nil {
			res = append(res, f)
		}
	}
	return res
}

func typeStats() map[string]interface{} {
	scan.mu.Lock()
	defer scan.mu.Unlock()
	cats := map[string]*typeAgg{}
	var exts []typeAgg
	for _, t := range scan.types {
		exts = append(exts, *t)
		c := cats[t.Cat]
		if c == nil {
			c = &typeAgg{Cat: t.Cat}
			cats[t.Cat] = c
		}
		c.Size += t.Size
		c.Count += t.Count
	}
	var cl []typeAgg
	for _, c := range cats {
		cl = append(cl, *c)
	}
	sort.Slice(cl, func(i, j int) bool { return cl[i].Size > cl[j].Size })
	sort.Slice(exts, func(i, j int) bool { return exts[i].Size > exts[j].Size })
	if len(exts) > 40 {
		exts = exts[:40]
	}
	return map[string]interface{}{"cats": cl, "exts": exts}
}

var catMap = map[string]string{}

func init() {
	add := func(cat string, exts ...string) {
		for _, e := range exts {
			catMap[e] = cat
		}
	}
	add("Videos", ".mp4", ".mkv", ".mov", ".avi", ".wmv", ".webm", ".flv", ".m4v", ".mts", ".3gp", ".ts")
	add("Images", ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".heic", ".tif", ".tiff", ".raw", ".cr2", ".nef", ".psd", ".svg", ".ico")
	add("Audio", ".mp3", ".wav", ".flac", ".aac", ".m4a", ".ogg", ".wma", ".opus", ".aiff")
	add("Documents", ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".txt", ".csv", ".odt", ".rtf", ".md", ".epub")
	add("Archives", ".zip", ".rar", ".7z", ".tar", ".gz", ".tgz", ".bz2", ".xz", ".iso", ".img", ".cab")
	add("Programs", ".exe", ".dll", ".msi", ".sys", ".msix", ".appx", ".apk", ".jar", ".bat", ".ps1", ".com", ".ocx", ".bin")
	add("Code / Dev", ".js", ".ts", ".py", ".go", ".java", ".c", ".cpp", ".h", ".cs", ".json", ".xml", ".html", ".css", ".node", ".pyc", ".lock", ".map")
	add("System / Cache", ".tmp", ".log", ".etl", ".dmp", ".cache", ".db", ".dat", ".pak", ".vhdx", ".vhd", ".pf", ".evtx", ".blf", ".regtrans-ms", ".ldb", ".sqlite")
	add("Projects / Media work", ".prproj", ".aep", ".drp", ".blend", ".veg", ".fcpxml", ".mogrt", ".cfa", ".pek", ".lrcat")
}

func categoryOf(ext string) string {
	if c, ok := catMap[ext]; ok {
		return c
	}
	if ext == "" {
		return "No extension"
	}
	return "Other"
}
