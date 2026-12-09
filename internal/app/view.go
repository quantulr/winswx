package app

import (
	"fmt"
	"mygo/internal/locales"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Cards keep their width as the window resizes: the grid adds or drops
// columns instead.
const (
	cardWidth  = 200
	cardHeight = 112
)

// statusLabel says a service's status in the app's language.
func statusLabel(st serviceStatus) string {
	switch st {
	case statusChecking:
		return locales.StatusChecking()
	case statusRunning:
		return locales.StatusRunning()
	case statusStopped:
		return locales.StatusStopped()
	case statusStarting:
		return locales.StatusStarting()
	case statusStopping:
		return locales.StatusStopping()
	case statusPaused:
		return locales.StatusPaused()
	case statusNotInstalled:
		return locales.StatusNotInstalled()
	}
	return locales.StatusUnknown()
}

// statusColor is the color that shows status: green running, grey
// stopped, amber in between, red unknown.
func statusColor(st serviceStatus) s.Color {
	switch st {
	case statusRunning:
		return s.Palette.Success
	case statusStopped, statusChecking:
		return s.Palette.TextMuted
	case statusStarting, statusStopping, statusPaused, statusNotInstalled:
		return s.Palette.Warning
	default:
		return s.Palette.Danger
	}
}

// petalWash returns kero's petal backdrop: a wash of lavender, rose and
// cream in the light, and of deep plum in the dark, lit from the top
// right.
func petalWash(dark bool) (base, glow ui.LinearGradient) {
	stops := func(hexes ...string) []ui.GradientStop {
		out := make([]ui.GradientStop, len(hexes))
		for i, h := range hexes {
			out[i] = ui.GradientStop{Color: s.Hex(h), At: float32(i) / float32(len(hexes)-1)}
		}
		return out
	}
	glowOf := func(c s.Color) ui.LinearGradient {
		return ui.LinearGradient{Angle: 225, Oklab: true, Stops: []ui.GradientStop{
			{Color: c, At: 0},
			{Color: c.Alpha(0), At: 0.5},
		}}
	}
	if dark {
		return ui.LinearGradient{Angle: 180, Oklab: true,
				Stops: stops("#17141f", "#191620", "#1b1916")},
			glowOf(s.RGBA(120, 70, 120, 0.22))
	}
	return ui.LinearGradient{Angle: 180, Oklab: true,
			Stops: stops("#ebe0f3", "#f3e7f1", "#f7eee4", "#f6efcf")},
		glowOf(s.RGBA(247, 220, 241, 0.75))
}

// The looks the view shares.
var (
	cardStyle = s.Of(
		s.Width(cardWidth), s.Height(cardHeight), s.Gap(10), s.Padding(14), s.Radius(12),
		s.Justify(s.SpaceBetween),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.16)}),
		s.Hover(s.Y(-1), s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, 0.24)})),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Shadow: true, Pose: true, Colors: true}),
	)
	iconButton = s.Of(
		s.Padding(6, 8), s.BorderWidth(0), s.Radius(10), s.Cursor(s.CursorPointer),
	)
	menuRowStyle = s.Of(
		s.Gap(8), s.Align(s.Center), s.Padding(7, 10), s.Radius(9),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.Accent.Alpha(0.16))),
	)
	menuPanelStyle = s.Of(
		s.Padding(6), s.Radius(14), s.MinWidth(170),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 20, Color: s.RGBA(0, 0, 0, 0.35)}),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true, Pose: true, Colors: true}),
		s.Enter(s.Opacity(0), s.Scale(0.97)),
		s.Exit(s.Opacity(0), s.Scale(0.97)),
	)
)

// cardGlass is the glass of a service card: a faint tint comes over it
// while the pointer is over the card.
type cardGlass struct{}

func (cardGlass) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	tint := s.Transparent
	if p.Hovered() {
		tint = s.Palette.Text.Alpha(0.06)
	}
	glass.Glass{Tint: tint}.PaintMaterial(p, box, radii)
}

func (a *App) view() {
	c := ui.Current()
	dark := ui.Untrack(func() bool { return c.Theme().Dark })
	// kero's petal wash, which the glass of the Refresh button bends and
	// frosts.
	base, glow := petalWash(dark)
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), ui.GradientFill(base)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), ui.GradientFill(glow)).Children(func() {
			// The view draws the title bar: a strip of glass under the
			// window controls that drags the window.
			bar := c.TitleBar()
			ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
				b := bar.Get()
				return s.Of(s.Height(max(b.Height, 32)), s.Padding(0, b.Right+20, 0, b.Left+20), s.Align(s.Center))
			})).Children(func() {
				ui.Text("winswx").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Column().Style(s.Grow(1), s.Gap(12), s.Padding(16, 20)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(locales.Services()).Style(s.FontSize(20), s.FontWeight(s.Bold))
					ui.Text(func() string { return fmt.Sprint(len(a.services.Get())) }).Style(s.TextColor(s.Palette.TextMuted))
					ui.Spacer().Style(s.Grow(1))
					ui.Button("").Label(locales.AddService()).Tooltip(locales.AddService()).Style(iconButton).
						Material(glass.Glass{Interactive: true}).Children(func() {
						ui.Icon(plusIcon).Style(s.FontSize(16))
					}).OnClick(func() {
						a.openAddDialog()
					})
					ui.Button("").Label(locales.Refresh()).Tooltip(locales.Refresh()).Style(iconButton).
						Material(glass.Glass{Interactive: true}).Children(func() {
						ui.Icon(refreshIcon).Style(s.FontSize(16))
					}).OnClick(func() {
						a.load()
					})
					language := ui.Button("").Label(locales.Language()).Tooltip(locales.Language()).Style(iconButton).
						Material(glass.Glass{Interactive: true}).Children(func() {
						ui.Icon(languageIcon).Style(s.FontSize(16))
					})
					language.Menu(func(m *ui.Menu) {
						for _, tag := range mygo.App.Languages() {
							tag := tag
							m.Item(i18n.Autonym(tag)).Checked(tag == mygo.App.Locale()).OnClick(func() {
								mygo.App.SetLocale(tag)
							})
						}
					})
				})
				ui.Dynamic(func() {
					if opErr := a.opErr.Get(); opErr != "" {
						ui.Text(opErr).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Wrap(true))
					}
					loadErr, services := a.loadErr.Get(), a.services.Get()
					busy, winsw := a.busy.Get(), a.winsw.Get()
					switch {
					case loadErr != "":
						ui.Text(loadErr).Style(s.TextColor(s.Palette.Danger))
					case len(services) == 0:
						ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Text(locales.NoServices()).Style(s.TextColor(s.Palette.TextMuted))
						})
					default:
						gap := ui.Untrack(func() float32 { return c.Theme().Space(2) })
						size := c.Size().Get()
						avail := size.Width - 2*20 // the column's horizontal padding
						cols := max(1, int((avail+gap)/(cardWidth+gap)))
						tracks := make([]s.Track, cols)
						for i := range tracks {
							tracks[i] = s.Fixed(cardWidth)
						}
						ui.ScrollView().Style(s.Grow(1)).Children(func() {
							ui.Box().Style(s.Width(s.Fill), s.Gap(gap), s.Justify(s.Start),
								s.Columns(s.Tracks(tracks...))).Children(func() {
								for i, sv := range services {
									a.serviceCard(i, sv, busy)
								}
							})
						})
					}
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Spacer().Style(s.Grow(1))
						if winsw == "" {
							ui.Text(locales.WinswMissing()).Style(s.TextColor(s.Palette.Danger), s.FontSize(12))
						}
					})
				})
			})
		})
	})
	a.dialogView()
	a.deleteAlert()
	a.firewallNoticeAlert()
}

// serviceCard draws a service as a card in the grid, with its first
// letter as a badge, its status under its name, and its actions below.
func (a *App) serviceCard(i int, sv service, busy map[string]bool) {
	active := busy[sv.name]
	status := sv.status
	label := statusLabel(status)
	color := statusColor(status)
	if active {
		label, color = locales.Working(), s.Palette.Accent
	}
	card := ui.Column().Style(cardStyle).Label(sv.name)
	card.Material(cardGlass{})
	card.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			initial := strings.ToUpper(string([]rune(sv.name)[0]))
			tint := avatarColor(i)
			ui.Box().Style(s.Width(34), s.Height(34), s.Radius(9),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(tint.Alpha(0.16))).Children(func() {
				ui.Text(initial).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(tint))
			})
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(sv.name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
				ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(color))
					ui.Text(label).Style(s.FontSize(12), s.TextColor(color), s.SingleLine(true))
				})
			})
		})
		a.serviceButtons(sv, active)
	})
}

// actionButton is a button with an icon before its label.
func actionButton(primary bool, icon *ui.SVG, label string) ui.Element {
	var b ui.Element
	if primary {
		b = ui.PrimaryButton(label)
	} else {
		b = ui.Button(label)
	}
	return b.Style(s.Gap(4)).Children(func() {
		ui.Icon(icon).Style(s.FontSize(14))
	})
}

// serviceButtons shows the actions of a service, by its status.
func (a *App) serviceButtons(sv service, busy bool) {
	installed := sv.status == statusRunning || sv.status == statusStopped ||
		sv.status == statusStarting || sv.status == statusStopping || sv.status == statusPaused
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		label, command := "", ""
		var icon *ui.SVG
		switch sv.status {
		case statusRunning, statusPaused, statusStarting:
			label, command, icon = locales.Stop(), "stop", stopIcon
		case statusStopped:
			label, command, icon = locales.Start(), "start", playIcon
		case statusNotInstalled:
			label, command, icon = locales.Install(), "install", installIcon
		}
		if label != "" {
			b := actionButton(command != "stop", icon, label)
			b.Style(s.Padding(3, 7), s.Cursor(s.CursorPointer)).Disabled(busy)
			b.OnClick(func() {
				a.run(sv.name, command)
			})
		}
		editable := sv.hasConfig
		more := actionButton(false, moreIcon, locales.More())
		more.Style(s.Padding(3, 7), s.Cursor(s.CursorPointer)).Disabled(busy)
		more.OnClick(func() {
			if a.moreName.Peek() == sv.name && a.moreOpen.Peek() {
				a.moreOpen.Set(false)
			} else {
				a.moreName.Set(sv.name)
				a.moreOpen.Set(true)
			}
		})
		ui.Show(func() bool { return a.moreName.Get() == sv.name }, func() {
			ui.PopoverBase(more, a.moreOpen, func(panel ui.Element) {
				a.moreMenu(panel, sv, busy, installed, editable)
			}, ui.Placement{Side: ui.SideBottom, Offset: 6})
		})
	})
}

// moreMenu fills the More menu of a service. Each row closes the menu
// and runs what it says.
func (a *App) moreMenu(panel ui.Element, sv service, busy, installed, editable bool) {
	panel.Style(menuPanelStyle)
	panel.Material(glass.Glass{})
	menuItem(editIcon, locales.Edit(), !busy && editable, func() {
		a.moreOpen.Set(false)
		a.openEditDialog(sv.name)
	})
	menuItem(logsIcon, locales.ViewLogs(), !busy, func() {
		a.moreOpen.Set(false)
		a.openLogsDialog(sv.name)
	})
	menuSeparator()
	menuItem(restartIcon, locales.Restart(), !busy && installed, func() {
		a.moreOpen.Set(false)
		a.run(sv.name, "restart")
	})
	menuItem(uninstallIcon, locales.Uninstall(), !busy && sv.status == statusStopped, func() {
		a.moreOpen.Set(false)
		a.run(sv.name, "uninstall")
	})
	menuSeparator()
	menuItem(trashIcon, locales.Delete(), !busy && !installed, func() {
		a.moreOpen.Set(false)
		a.deleting.Set(sv.name)
		a.confirmDelete.Set(true)
	})
}

// menuItem draws a row of the More menu. A row that is disabled is muted
// and takes no click.
func menuItem(icon *ui.SVG, label string, enabled bool, onClick func()) {
	row := ui.Row().Style(menuRowStyle).Label(label)
	if enabled {
		row.OnClick(onClick)
	} else {
		row.Disabled(true)
	}
	fg := s.Palette.Text
	if !enabled {
		fg = s.Palette.TextMuted.Alpha(0.7)
	}
	row.Children(func() {
		ui.Icon(icon).Style(s.FontSize(14), s.TextColor(fg))
		ui.Text(label).Style(s.FontSize(13), s.TextColor(fg), s.SingleLine(true))
	})
}

// menuSeparator draws a hairline between groups of rows.
func menuSeparator() {
	ui.Box().Style(s.Height(1), s.Margin(4, 8), s.Background(s.Palette.Border.Alpha(0.7)))
}
