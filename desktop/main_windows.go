package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/appdata"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/authcache"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/viewer"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:dist
var assets embed.FS

type Desktop struct {
	ctx          context.Context
	dir, library string
	mu           sync.Mutex
	job          *task
	view         http.Handler
	closing      bool
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	root, err := appdata.Path()
	if err != nil {
		panic(err)
	}
	app := &Desktop{dir: filepath.Dir(exe), library: filepath.Join(root, "captures")}
	if len(os.Args) == 3 && os.Args[1] == "--library" {
		if path, e := filepath.Abs(os.Args[2]); e == nil {
			app.library = path
		}
	}
	files, err := fs.Sub(assets, "dist")
	if err != nil {
		panic(err)
	}
	err = wails.Run(&options.App{
		Title: "Bedrock Engineering Suite", Frameless: true, Width: 1240, Height: 760, MinWidth: 840, MinHeight: 610,
		BackgroundColour: options.NewRGB(18, 18, 18),
		Windows:          &windows.Options{Theme: windows.Dark, WebviewUserDataPath: filepath.Join(root, "WebView")},
		AssetServer:      &assetserver.Options{Assets: files, Handler: http.HandlerFunc(app.api)},
		OnStartup:        func(ctx context.Context) { app.ctx = ctx },
		OnBeforeClose:    app.beforeClose, Bind: []interface{}{app},
	})
	if err != nil {
		panic(err)
	}
}

func (d *Desktop) beforeClose(ctx context.Context) bool {
	d.mu.Lock()
	busy := d.job != nil && d.job.status.Running
	if !busy {
		d.closing = true
	}
	d.mu.Unlock()
	if busy {
		_, _ = runtime.MessageDialog(ctx, runtime.MessageDialogOptions{Type: runtime.InfoDialog, Title: "Task in progress", Message: "Stop the active task or wait for it to finish before closing Bedrock Engineering Suite."})
	}
	return busy
}

type Setup struct {
	Library, Proxy, Archive, Version string
	Protocol                         int32
}

func (d *Desktop) Setup() Setup {
	return Setup{d.library, d.binary(false), d.binary(true), protocol.CurrentVersion, protocol.CurrentProtocol}
}

func (d *Desktop) Pick(kind, name string) (string, error) {
	switch kind {
	case "dir":
		return runtime.OpenDirectoryDialog(d.ctx, runtime.OpenDialogOptions{Title: "Choose a folder", CanCreateDirectories: true})
	case "file":
		return runtime.OpenFileDialog(d.ctx, runtime.OpenDialogOptions{Title: "Open file"})
	case "save":
		return runtime.SaveFileDialog(d.ctx, runtime.SaveDialogOptions{Title: "Choose a new file", DefaultFilename: filepath.Base(name), CanCreateDirectories: true})
	}
	return "", errors.New("unknown picker")
}

type Profile struct {
	Name, State, Expiry string
	Default             bool
}

func (d *Desktop) Accounts() ([]Profile, error) {
	store, err := authcache.NewAccountStore()
	if err != nil {
		return nil, err
	}
	profiles, err := store.List()
	if err != nil {
		return nil, err
	}
	result := []Profile{}
	for _, a := range profiles {
		p := Profile{Name: a.Name, State: a.CacheState, Default: a.Default}
		if !a.CacheExpires.IsZero() {
			p.Expiry = a.CacheExpires.Local().Format("2006-01-02 15:04")
		}
		result = append(result, p)
	}
	return result, nil
}

type Session struct {
	Path, Name, Started, Ended, Status, Target string
	Events, Bytes, Errors                      uint64
}
type Library struct {
	Sessions []Session
	Skipped  int
}

func (d *Desktop) Sessions(root string) (Library, error) {
	list := Library{Sessions: []Session{}}
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) && root == d.library {
		return list, nil
	}
	if err != nil {
		return list, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(root, entry.Name())
		info, err := os.Lstat(filepath.Join(path, "manifest.json"))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 {
			list.Skipped++
			continue
		}
		m, err := capture.ReadManifest(path)
		if err != nil || m.Schema != capture.SchemaVersion {
			list.Skipped++
			continue
		}
		list.Sessions = append(list.Sessions, Session{path, m.CaptureID, m.StartedAt, m.EndedAt, m.Status, m.Options.Values["upstream_selector"], m.Counts.Events, m.Counts.BlobBytes, m.Counts.DecodeErrors})
	}
	sort.SliceStable(list.Sessions, func(i, j int) bool { return list.Sessions[i].Started > list.Sessions[j].Started })
	return list, nil
}

func (d *Desktop) OpenCapture(path string, live bool) error {
	open := viewer.Open
	if live {
		open = viewer.OpenLive
	}
	v, err := open(path, viewer.Options{})
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.view = v.Handler("workspace")
	return nil
}
func (d *Desktop) CloseCapture() {
	d.mu.Lock()
	d.view = nil
	d.mu.Unlock()
}
func (d *Desktop) api(w http.ResponseWriter, r *http.Request) {
	d.mu.Lock()
	view := d.view
	d.mu.Unlock()
	if view == nil || !strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}
	req := r.Clone(r.Context())
	req.URL.Path = "/workspace" + r.URL.Path
	view.ServeHTTP(w, req)
}
