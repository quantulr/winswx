package app

import (
	"errors"
	"io"
	"mygo/internal/locales"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// App is the state the window shows, in signals: the view builds the
// interface from it once, and only what reads a signal changes with it.
type App struct {
	dir     string // the services directory, in the user data directory
	dataDir string // the user data directory, "" when unavailable

	services *ui.Signal[[]service]       // the directories in dir: a service each
	busy     *ui.Signal[map[string]bool] // the services with a WinSW command running
	opErr    *ui.Signal[string]          // why the last operation failed
	loadErr  *ui.Signal[string]          // why the services could not be read, "" when they could
	winsw    *ui.Signal[string]          // the bundled WinSW executable, "" when it is missing
	win      *mygo.Window                // the window, nil before it is made
	queryGen int                         // counts status queries, so a stale one is ignored

	dialog         *ui.Signal[dialogMode] // the dialog that shows, none when closed
	editDir        string                 // the directory of the service being edited
	moreName       *ui.Signal[string]     // the service whose More menu is open
	moreOpen       *ui.Signal[bool]       // the More menu is open
	deleting       *ui.Signal[string]     // the service asked about for deletion
	confirmDelete  *ui.Signal[bool]       // the delete alert shows
	firewallNotice *ui.Signal[bool]       // the first-run firewall notice shows

	logsDir      *ui.Signal[string]   // the service whose logs the dialog shows
	logsOptions  *ui.Signal[[]string] // the log files the segmented control offers
	logsExisting *ui.Signal[[]bool]   // whether each option's file exists
	logsFile     *ui.Signal[string]   // the log file shown
	logsText     *ui.Signal[string]   // its tail
	logsTrunc    *ui.Signal[bool]     // the tail is not the whole file
	logsErr      *ui.Signal[string]   // why the logs could not be read
	logsTab      *ui.Signal[int]      // the log chosen in the segmented control
	logsScroll   *ui.ScrollState      // where the log shows, kept while its dialog reopens

	dlgOpen *ui.Signal[bool]   // the dialog is open
	dlgErr  *ui.Signal[string] // why the dialog could not be saved
	newName *ui.Signal[string] // the name in the dialog
	newExe  *ui.Signal[string] // the executable in the dialog
	newArgs *ui.Signal[string] // the arguments in the dialog
}

// newApp returns the app with its signals, without loading anything.
func newApp() *App {
	return &App{
		services:       ui.NewSignalFunc[[]service](nil, nil),
		busy:           ui.NewSignalFunc[map[string]bool](nil, nil),
		opErr:          ui.NewSignal(""),
		loadErr:        ui.NewSignal(""),
		winsw:          ui.NewSignal(""),
		dialog:         ui.NewSignal(dialogNone),
		moreName:       ui.NewSignal(""),
		moreOpen:       ui.NewSignal(false),
		deleting:       ui.NewSignal(""),
		confirmDelete:  ui.NewSignal(false),
		firewallNotice: ui.NewSignal(false),
		logsDir:        ui.NewSignal(""),
		logsOptions:    ui.NewSignalFunc[[]string](nil, nil),
		logsExisting:   ui.NewSignalFunc[[]bool](nil, nil),
		logsFile:       ui.NewSignal(""),
		logsText:       ui.NewSignal(""),
		logsTrunc:      ui.NewSignal(false),
		logsErr:        ui.NewSignal(""),
		logsTab:        ui.NewSignal(0),
		logsScroll:     ui.NewScrollState(),
		dlgOpen:        ui.NewSignal(false),
		dlgErr:         ui.NewSignal(""),
		newName:        ui.NewSignal(""),
		newExe:         ui.NewSignal(""),
		newArgs:        ui.NewSignal(""),
	}
}

// winswExe returns the path of the WinSW executable that ships with the
// app in its resources.
func winswExe() (string, error) {
	dir, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "bin", "winsw.exe"), nil
}

// load creates the services directory in the user data directory if it is
// missing, then lists the directories in it. Each directory is a service.
// The statuses are queried in the background.
func (a *App) load() {
	a.dataDir = ""
	userData, err := mygo.App.Path(mygo.PathUserData)
	if err == nil {
		a.dataDir = userData
		a.dir = filepath.Join(userData, "services")
		err = os.MkdirAll(a.dir, 0o755)
	}
	var entries []os.DirEntry
	if err == nil {
		entries, err = os.ReadDir(a.dir)
	}
	if err != nil {
		a.loadErr.Set(err.Error())
		a.services.Set(nil)
		return
	}
	a.loadErr.Set("")
	winsw := ""
	if exe, err := winswExe(); err == nil {
		if info, err := os.Stat(exe); err == nil && !info.IsDir() {
			winsw = exe
		}
	}
	a.winsw.Set(winsw)
	known := make(map[string]serviceStatus)
	for _, s := range a.services.Peek() {
		known[s.name] = s.status
	}
	list := make([]service, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		config := serviceConfig(a.dir, name) != ""
		status, ok := known[name]
		if !ok {
			status = statusUnknown
			if winsw != "" && config {
				status = statusChecking
			}
		}
		list = append(list, service{name: name, status: status, hasConfig: config})
	}
	a.services.Set(list)
	a.refreshStatuses()
}

// refreshStatuses asks WinSW for the state of every service in the
// background: a query takes hundreds of milliseconds, and the view must
// not wait for them.
func (a *App) refreshStatuses() {
	win := a.win
	winsw := a.winsw.Peek()
	if win == nil || winsw == "" {
		return
	}
	a.queryGen++
	gen := a.queryGen
	list := a.services.Peek()
	names := make([]string, len(list))
	configs := make([]string, len(list))
	for i, s := range list {
		names[i] = s.name
		configs[i] = serviceConfig(a.dir, s.name)
	}
	go func() {
		statuses := make([]serviceStatus, len(names))
		sem := make(chan struct{}, 4)
		var wg sync.WaitGroup
		for i := range names {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				statuses[i] = queryService(winsw, configs[i])
			}(i)
		}
		wg.Wait()
		byName := make(map[string]serviceStatus, len(names))
		for i, name := range names {
			byName[name] = statuses[i]
		}
		win.Update(func() {
			if gen != a.queryGen {
				return // a newer query supersedes this one
			}
			cur := a.services.Peek()
			updated := make([]service, len(cur))
			copy(updated, cur)
			for i := range updated {
				if s, ok := byName[updated[i].name]; ok {
					updated[i].status = s
				}
			}
			a.services.Set(updated)
		})
	}()
}

// run executes a WinSW command on a service in the background, then
// reloads the services to show the result. WinSW installs and starts
// services with the rights of the app, which needs to be elevated.
// serviceWinsw returns the WinSW executable services are installed and
// run from. It lives in the user data directory, apart from the app's own
// files, so that a running service does not lock what an update replaces.
func (a *App) serviceWinsw() (string, error) {
	userData, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(userData, "bin", "winsw.exe")
	if _, err := os.Stat(dest); err == nil {
		return dest, nil
	}
	exe := a.winsw.Peek()
	if exe == "" {
		return "", errors.New("the bundled winsw.exe is missing")
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	src, err := os.Open(exe)
	if err != nil {
		return "", err
	}
	defer src.Close()
	tmp := dest + ".download"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, src); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return "", err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return dest, nil
}

func (a *App) run(name, command string) {
	win := a.win
	if win == nil || a.winsw.Peek() == "" || a.busy.Peek()[name] {
		return
	}
	config := serviceConfig(a.dir, name)
	if config == "" {
		a.opErr.Set(name + ": " + locales.ErrNoConfig())
		return
	}
	winsw, err := a.serviceWinsw()
	if err != nil {
		a.opErr.Set(err.Error())
		return
	}
	busy := a.busy.Peek()
	next := make(map[string]bool, len(busy)+1)
	for k, v := range busy {
		next[k] = v
	}
	next[name] = true
	a.busy.Set(next)
	a.opErr.Set("")
	go func() {
		cmd := exec.Command(winsw, command, config)
		hideWindow(cmd)
		out, err := cmd.CombinedOutput()
		win.Update(func() {
			busy := a.busy.Peek()
			next := make(map[string]bool, len(busy))
			for k, v := range busy {
				next[k] = v
			}
			delete(next, name)
			a.busy.Set(next)
			if err != nil {
				msg := name + " " + command + ": " + err.Error()
				if line := firstLine(string(out)); line != "" {
					msg += ": " + line
				}
				a.opErr.Set(msg)
			}
			a.load()
		})
	}()
}

// firstLine returns the first non-empty line of s.
func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}

// New returns the app, with its services loaded.
func New() *App {
	a := newApp()
	a.load()
	if runtime.GOOS == "windows" && a.loadErr.Peek() == "" {
		a.firewallNotice.Set(!a.firewallNoticeSeen())
	}
	return a
}

// Focus brings the window forward, as a second launch asks.
func (a *App) Focus() {
	if a.win == nil {
		return
	}
	a.win.Restore()
	a.win.Focus()
}

// OpenWindow shows the app's window once MyGo is ready.
func (a *App) OpenWindow() {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:         "winswx",
		TitleBarStyle: mygo.TitleBarHidden,
		Width:         640,
		Height:        480,
		MinWidth:      320,
		MinHeight:     280,
		// Opens where the user left it last time.
		StateKey: "main",
		// The window shows the interface MyGo draws, not a web page.
		Content: ui.View(a.view),
	})
	a.win = win
	// Services added or removed on disk, and their states, show when the
	// window comes back to the front.
	win.OnFocus(func() { win.Update(a.load) })
	a.refreshStatuses()
}
