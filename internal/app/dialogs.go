package app

import (
	"encoding/xml"
	"mygo/internal/locales"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dialogMode names the form the dialog shows.
type dialogMode uint8

// The forms of the dialog.
const (
	dialogNone dialogMode = iota
	dialogAdd
	dialogEdit
	dialogLogs
)

// dialogPanelStyle is how the panel of a dialog appears and leaves.
var dialogPanelStyle = s.Of(
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true, Pose: true, Colors: true}),
	s.Enter(s.Opacity(0), s.Scale(0.96)),
	s.Exit(s.Opacity(0), s.Scale(0.96)),
)

// addService creates a service directory and its WinSW configuration from
// the fields of the Add Service dialog.
func (a *App) addService() bool {
	name := a.newName.Get() // not trimmed: a name with spaces at its ends is refused
	exe := strings.TrimSpace(a.newExe.Get())
	args := strings.TrimSpace(a.newArgs.Get())
	if msg := validateServiceName(name); msg != "" {
		a.dlgErr.Set(msg)
		return false
	}
	if exe == "" {
		a.dlgErr.Set(locales.ErrExecutable())
		return false
	}
	if a.dir == "" {
		a.dlgErr.Set(locales.ErrServicesDir())
		return false
	}
	dir := filepath.Join(a.dir, name)
	if _, err := os.Stat(dir); err == nil {
		a.dlgErr.Set(locales.ServiceExists(name))
		return false
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.dlgErr.Set(err.Error())
		return false
	}
	config := filepath.Join(dir, name+".xml")
	body, err := serviceXML(name, exe, args)
	if err == nil {
		err = os.WriteFile(config, body, 0o644)
	}
	if err != nil {
		_ = os.RemoveAll(dir) // do not leave half a service behind
		a.dlgErr.Set(err.Error())
		return false
	}
	a.dlgErr.Set("")
	a.newName.Set("")
	a.newExe.Set("")
	a.newArgs.Set("")
	a.load()
	return true
}

// dialogView shows the Add or Edit Service form, and the logs of a service.
func (a *App) dialogView() {
	ui.DialogBase(a.dlgOpen, func(backdrop, panel ui.Element) {
		c := ui.Current()
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.4)))
		panel.Style(dialogPanelStyle,
			s.Padding(20), s.Gap(12), s.Radius(10),
			s.Background(s.Palette.Background),
			s.MaxWidth(func() float32 { return c.Size().Get().Width - 40 }),
			s.MaxHeight(func() float32 { return c.Size().Get().Height - 40 }),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: s.RGBA(0, 0, 0, 0.3)}),
		)
		if a.dialog.Peek() == dialogLogs {
			a.logsForm(c)
		} else {
			a.serviceForm(c)
		}
	})
}

// serviceForm shows the fields of a service, and the errors of saving it.
func (a *App) serviceForm(c *ui.Context) {
	w := ui.Untrack(func() float32 { return min(360, max(160, c.Size().Get().Width-80)) })
	title, action := locales.AddService(), locales.Add()
	if a.dialog.Peek() == dialogEdit {
		title, action = locales.EditService(), locales.Save()
	}
	ui.Text(title).Style(s.FontSize(18), s.FontWeight(s.Bold))
	name := ui.TextInput(a.newName).Placeholder(locales.ServiceName())
	name.OnSubmit(a.applyForm)
	name.AutoFocus().Label("Name").Style(s.Width(w))
	if a.dialog.Peek() == dialogEdit {
		name.Disabled(true).Tooltip(locales.ServiceIDReadOnly())
	}
	ui.Row().Style(s.Gap(8), s.Width(w)).Children(func() {
		exe := ui.TextInput(a.newExe).Placeholder(`C:\path\to\service.exe`)
		exe.OnSubmit(a.applyForm)
		exe.Label("Executable").Style(s.Grow(1))
		ui.Button(locales.Browse()).Style(s.Cursor(s.CursorPointer)).OnClick(func() {
			a.pickExecutable()
		})
	})
	args := ui.TextInput(a.newArgs).Placeholder(locales.ArgumentsOptional())
	args.OnSubmit(a.applyForm)
	args.Label("Arguments").Style(s.Width(w))
	ui.Show(func() bool { return a.dlgErr.Get() != "" }, func() {
		ui.Text(func() string { return a.dlgErr.Get() }).
			Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Wrap(true), s.Width(w))
	})
	ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
		ui.Button(locales.Cancel()).OnClick(func() {
			a.dlgOpen.Set(false)
		})
		ui.PrimaryButton(action).OnClick(a.applyForm)
	})
}

// applyForm saves the dialog's fields, and closes the dialog when saved.
func (a *App) applyForm() {
	saved := false
	if a.dialog.Peek() == dialogEdit {
		saved = a.saveService()
	} else {
		saved = a.addService()
	}
	if saved {
		a.dlgOpen.Set(false)
	}
}

// openAddDialog shows the form of a new service.
func (a *App) openAddDialog() {
	a.dialog.Set(dialogAdd)
	a.dlgErr.Set("")
	a.newName.Set("")
	a.newExe.Set("")
	a.newArgs.Set("")
	a.dlgOpen.Set(true)
}

// openEditDialog shows the form of an existing service, filled in from
// its WinSW configuration.
func (a *App) openEditDialog(name string) {
	config := serviceConfig(a.dir, name)
	if config == "" {
		a.opErr.Set(name + ": " + locales.ErrNoConfig())
		return
	}
	data, err := os.ReadFile(config)
	if err != nil {
		a.opErr.Set(err.Error())
		return
	}
	var cfg struct {
		Executable string `xml:"executable"`
		Arguments  string `xml:"arguments"`
	}
	if err := xml.Unmarshal(data, &cfg); err != nil {
		a.opErr.Set(name + ": " + err.Error())
		return
	}
	a.dialog.Set(dialogEdit)
	a.editDir = name
	a.dlgErr.Set("")
	a.newName.Set(name)
	a.newExe.Set(cfg.Executable)
	a.newArgs.Set(cfg.Arguments)
	a.dlgOpen.Set(true)
}

// deleteAlert asks before removing a service and its files.
func (a *App) deleteAlert() {
	ui.AlertDialog(a.confirmDelete,
		func() string { return locales.DeleteTitle(a.deleting.Get()) },
		locales.DeleteMessage(),
		ui.AlertButton{Label: locales.Cancel()},
		ui.AlertButton{Label: locales.DeleteAction(), Destructive: true, OnClick: a.deleteService})
}

// deleteService removes the directory of the service being deleted.
func (a *App) deleteService() {
	name := a.deleting.Get()
	a.deleting.Set("")
	if name == "" || a.dir == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) {
		return
	}
	if err := os.RemoveAll(filepath.Join(a.dir, name)); err != nil {
		a.opErr.Set(err.Error())
		return
	}
	a.opErr.Set("")
	a.load()
}

// saveService applies the dialog's fields to the service being edited.
// Its ID never changes: the fields that shadow it are ignored.
func (a *App) saveService() bool {
	name := a.editDir
	exe := strings.TrimSpace(a.newExe.Get())
	args := strings.TrimSpace(a.newArgs.Get())
	if exe == "" {
		a.dlgErr.Set(locales.ErrExecutable())
		return false
	}
	config := serviceConfig(a.dir, name)
	if config == "" {
		a.dlgErr.Set(locales.ErrNoConfig())
		return false
	}
	data, err := os.ReadFile(config)
	if err != nil {
		a.dlgErr.Set(err.Error())
		return false
	}
	updated, err := updateServiceXML(data, name, exe, args)
	if err != nil {
		a.dlgErr.Set(err.Error())
		return false
	}
	if err := os.WriteFile(config, updated, 0o644); err != nil {
		a.dlgErr.Set(err.Error())
		return false
	}
	a.dlgErr.Set("")
	a.newName.Set("")
	a.newExe.Set("")
	a.newArgs.Set("")
	a.load()
	return true
}

// pickExecutable asks for the executable of the service with the system's
// file dialog.
func (a *App) pickExecutable() {
	if a.win == nil {
		return
	}
	win := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      win,
			Title:       "Choose an executable",
			ButtonLabel: "Choose",
			Filters:     []mygo.FileFilter{{Name: "Programs", Extensions: []string{"exe"}}},
		})
		win.Update(func() {
			switch {
			case err != nil:
				a.dlgErr.Set(err.Error())
			case len(paths) > 0:
				a.newExe.Set(paths[0])
				a.dlgErr.Set("")
			}
		})
	}()
}
