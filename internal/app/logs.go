package app

import (
	"io"
	"math"
	"mygo/internal/locales"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The look of the segmented control that chooses a log file.
var (
	logSegGroup = s.Of(
		s.Padding(3), s.Radius(10), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 10, Color: s.RGBA(0, 0, 0, 0.16)}),
	)
	logSegment = s.Of(
		s.Padding(4, 12), s.Radius(7), s.Cursor(s.CursorPointer),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
		s.Hover(s.Background(s.Palette.Text.Alpha(0.07))),
	)
)

// openLogsDialog shows the log files of a service.
func (a *App) openLogsDialog(name string) {
	a.logsDir.Set(filepath.Join(a.dir, name))
	a.logsFile.Set("")
	a.logsTab.Set(0)
	a.logsText.Set("")
	a.logsTrunc.Set(false)
	a.logsErr.Set("")
	a.dialog.Set(dialogLogs)
	a.dlgErr.Set("")
	a.reloadLogs()
	a.dlgOpen.Set(true)
}

// reloadLogs lists the log files in the service's directory and reads the
// tail of the selected one.
func (a *App) reloadLogs() {
	a.logsText.Set("")
	a.logsTrunc.Set(false)
	a.logsErr.Set("")
	dir := a.logsDir.Peek()
	entries, err := os.ReadDir(dir)
	if err != nil {
		a.logsOptions.Set(nil)
		a.logsExisting.Set(nil)
		a.logsErr.Set(err.Error())
		return
	}
	base := filepath.Base(dir)
	standard := []string{base + ".wrapper.log", base + ".out.log", base + ".err.log"}
	existing := make(map[string]bool, len(entries))
	var extra []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".log") {
			continue
		}
		name := entry.Name()
		existing[name] = true
		if name != standard[0] && name != standard[1] && name != standard[2] {
			extra = append(extra, name)
		}
	}
	options := append(append([]string{}, standard...), extra...)
	existingList := make([]bool, len(options))
	for i, name := range options {
		existingList[i] = existing[name]
	}

	// Keep the chosen log while it exists; else show the wrapper log,
	// else the first that exists.
	file := a.logsFile.Peek()
	tab := 0
	kept := false
	for i, name := range options {
		if name == file && existingList[i] {
			tab, kept = i, true
			break
		}
	}
	if !kept {
		file = ""
		for i, name := range options {
			if existingList[i] && strings.HasSuffix(name, ".wrapper.log") {
				file, tab = name, i
				break
			}
		}
		if file == "" {
			for i, name := range options {
				if existingList[i] {
					file, tab = name, i
					break
				}
			}
		}
	}
	a.logsOptions.Set(options)
	a.logsExisting.Set(existingList)
	a.logsFile.Set(file)
	a.logsTab.Set(tab)
	if file == "" {
		return
	}
	text, trunc, err := readLogTail(filepath.Join(dir, file), 64<<10)
	if err != nil {
		a.logsErr.Set(err.Error())
		return
	}
	a.logsText.Set(text)
	a.logsTrunc.Set(trunc)
	a.logsScroll.ScrollTo(0, math.MaxFloat32)
}

// logLabel names a log file without its service's prefix.
func (a *App) logLabel(name string) string {
	base := filepath.Base(a.logsDir.Peek())
	if rest, ok := strings.CutPrefix(name, base+"."); ok {
		return rest
	}
	return name
}

// readLogTail returns the last size bytes of path, dropping the partial
// line at the cut, and reports whether anything was left out.
func readLogTail(path string, size int64) (string, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", false, err
	}
	off := info.Size() - size
	if off < 0 {
		off = 0
	}
	if _, err := f.Seek(off, io.SeekStart); err != nil {
		return "", false, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return "", false, err
	}
	str := string(data)
	if off > 0 {
		if i := strings.IndexByte(str, '\n'); i >= 0 {
			str = str[i+1:]
		}
	}
	return strings.ToValidUTF8(str, "�"), off > 0, nil
}

// logsForm shows the log files of a service and the tail of the selected
// one, which Refresh reads again.
func (a *App) logsForm(c *ui.Context) {
	w := ui.Untrack(func() float32 { return min(800, max(320, c.Size().Get().Width-80)) })
	winH := ui.Untrack(func() float32 { return c.Size().Get().Height })
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(w)).Children(func() {
		ui.Text(locales.Logs()).Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.Text(func() string { return filepath.Base(a.logsDir.Get()) }).Style(s.TextColor(s.Palette.TextMuted))
		ui.Spacer().Style(s.Grow(1))
		ui.Button(locales.Refresh()).Style(s.FontSize(12), s.Padding(3, 7), s.Cursor(s.CursorPointer)).OnClick(func() {
			a.reloadLogs()
		})
	})
	ui.Dynamic(func() {
		options := a.logsOptions.Get()
		existing := a.logsExisting.Get()
		hasLogs := false
		for _, exists := range existing {
			if exists {
				hasLogs = true
				break
			}
		}
		if !hasLogs {
			return
		}
		labels := make([]string, len(options))
		for i, name := range options {
			labels[i] = a.logLabel(name)
		}
		ui.Row().Style(s.Width(w), s.Justify(s.Center)).Children(func() {
			seg := ui.SegmentedBase(a.logsTab)
			seg.Group.Style(logSegGroup).Material(glass.Glass{}).Label(locales.Logs()).
				Children(func() {
					for i, label := range labels {
						segment := seg.Segment().Style(logSegment).Label(label)
						if !existing[i] {
							segment.Disabled(true)
						}
						segment.Children(func() {
							ui.Text(label).Style(s.SingleLine(true))
						})
					}
				})
		})
	})
	// The control writes the chosen index.
	ui.Watch(a.logsTab.Get, func(tab, _ int) {
		options := a.logsOptions.Peek()
		existing := a.logsExisting.Peek()
		if tab < 0 || tab >= len(options) || !existing[tab] {
			return
		}
		if options[tab] == a.logsFile.Peek() {
			return
		}
		a.logsFile.Set(options[tab])
		a.reloadLogs()
	})
	// The log area and its note keep their room whatever the chosen file
	// holds, so that switching logs does not resize the dialog.
	height := max(80, winH-250)
	ui.Dynamic(func() {
		err, file := a.logsErr.Get(), a.logsFile.Get()
		text, trunc := a.logsText.Get(), a.logsTrunc.Get()
		switch {
		case err != "":
			ui.Text(err).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Width(w))
		case file == "":
			ui.Text(locales.NoLogs()).Style(s.TextColor(s.Palette.TextMuted), s.Width(w))
		default:
			ui.ScrollView().Style(s.Overflow(s.ScrollBoth), s.Width(w), s.Height(height),
				s.Padding(8), s.Radius(8), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border)).TrackScroll(a.logsScroll).
				Children(func() {
					if text == "" {
						ui.Text(locales.LogsEmpty()).Style(s.TextColor(s.Palette.TextMuted))
						return
					}
					ui.Text(text).Style(s.Font("Consolas"), s.FontSize(12),
						s.LineHeight(1.3), s.NoWrap(true)).Selectable()
				})
			ui.Row().Style(s.Height(16), s.Width(w)).Children(func() {
				if trunc {
					ui.Text(locales.LogsTruncated()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
			})
		}
	})
	ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Width(w)).Children(func() {
		ui.Button(locales.Close()).OnClick(func() {
			a.dlgOpen.Set(false)
		})
	})
}
