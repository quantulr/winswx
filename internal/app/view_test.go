package app

import (
	"mygo/internal/locales"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// testApp returns the app with its signals, and the services given.
func testApp(services ...service) *App {
	a := newApp()
	if services != nil {
		a.services.Set(services)
	}
	return a
}

func TestViewShowsServiceActions(t *testing.T) {
	a := testApp(service{name: "caddy", status: statusStopped})
	tt := ui.NewTester(a.view, 480, 360)
	for _, label := range []string{"caddy", statusLabel(statusStopped), locales.Start(), locales.More()} {
		if !tt.HasText(label) {
			t.Errorf("texts %q do not show %q", tt.Texts(), label)
		}
	}

	a = testApp(service{name: "new", status: statusNotInstalled})
	tt = ui.NewTester(a.view, 480, 360)
	for _, label := range []string{"new", statusLabel(statusNotInstalled), locales.Install(), locales.More()} {
		if !tt.HasText(label) {
			t.Errorf("texts %q do not show %q", tt.Texts(), label)
		}
	}
}

func TestCardWidthFixed(t *testing.T) {
	a := testApp(
		service{name: "caddy", status: statusRunning},
		service{name: "mihomo", status: statusRunning},
		service{name: "clash", status: statusRunning},
	)
	tt := ui.NewTester(a.view, 480, 360)
	for _, width := range []float32{480, 700, 900, 1200, 400, 320} {
		tt.Resize(width, 360)
		tt.Frame()
		card, ok := tt.Find("caddy") // the card is labeled with its service
		if !ok {
			t.Fatalf("width %v: card not found", width)
		}
		if card.W != cardWidth {
			t.Errorf("width %v: card is %v wide, want %v", width, card.W, cardWidth)
		}
		// The card's content ends inside its 14 DIP padding.
		limit := card.X + card.W - 15
		for _, label := range []string{locales.Stop(), locales.More()} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("width %v: %s not found", width, label)
			}
			// The text sits 7 DIP of padding from the button's edge.
			if right := r.X + r.W + 8; right > limit {
				t.Errorf("width %v: %s ends at %.1f, past the card content at %.1f", width, label, right, limit)
			}
		}
	}
}

func TestButtonsUsePointerCursor(t *testing.T) {
	a := testApp(service{name: "caddy", status: statusStopped})
	tt := ui.NewTester(a.view, 480, 360)
	for _, label := range []string{locales.Start(), locales.More(), locales.Refresh()} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s not found", label)
		}
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if got := tt.Cursor(); got != s.CursorPointer {
			t.Errorf("cursor over %s = %v, want pointer", label, got)
		}
	}
}

func TestAddDialogOpens(t *testing.T) {
	a := testApp()
	tt := ui.NewTester(a.view, 480, 360)
	if err := tt.Click(locales.AddService()); err != nil {
		t.Fatalf("clicking Add Service: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	for _, want := range []string{locales.Browse(), locales.Cancel(), locales.Add()} {
		if !tt.HasText(want) {
			t.Errorf("texts %q do not show %q", tt.Texts(), want)
		}
	}
}

func TestCloseDialogAnimates(t *testing.T) {
	a := testApp()
	a.dir = t.TempDir()
	a.winsw.Set("winsw.exe")
	tt := ui.NewTester(a.view, 480, 360)
	if err := tt.Click(locales.AddService()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	if a.dlgOpen.Peek() {
		t.Fatal("Escape did not close the dialog")
	}
	tt.Advance(400 * time.Millisecond)
	if tt.HasText(locales.Browse()) {
		t.Error("the dialog stayed after its closing animation")
	}
}

func TestDeleteServiceFromMenu(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "demo", "demo.xml")
	if err := os.WriteFile(config, []byte("<service><id>demo</id><executable>x.exe</executable></service>"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testApp(service{name: "demo", status: statusNotInstalled, hasConfig: true})
	a.dir = dir
	a.winsw.Set("winsw.exe")
	tt := ui.NewTester(a.view, 480, 360)
	if err := tt.Click(locales.More()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click(locales.Delete()); err != nil {
		t.Fatal(err)
	}
	if !a.confirmDelete.Peek() {
		t.Fatal("the delete alert did not open")
	}
	if err := tt.Click(locales.DeleteAction()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "demo")); !os.IsNotExist(err) {
		t.Errorf("the service directory remains: %v", err)
	}
	if a.confirmDelete.Peek() {
		t.Error("the delete alert stayed open")
	}
}

func TestMoreMenuOpensAndToggles(t *testing.T) {
	a := testApp(service{name: "caddy", status: statusStopped})
	a.dir = t.TempDir()
	a.winsw.Set("winsw.exe")
	tt := ui.NewTester(a.view, 480, 360)
	if err := tt.Click(locales.More()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !a.moreOpen.Peek() {
		t.Fatal("the menu did not open")
	}
	if err := tt.Click(locales.More()); err != nil {
		t.Fatal(err)
	}
	if a.moreOpen.Peek() {
		t.Error("the menu did not close")
	}
}

func TestMoreMenuClosesOutside(t *testing.T) {
	a := testApp(service{name: "caddy", status: statusStopped})
	a.dir = t.TempDir()
	a.winsw.Set("winsw.exe")
	tt := ui.NewTester(a.view, 480, 360)
	if err := tt.Click(locales.More()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !a.moreOpen.Peek() {
		t.Fatal("the menu did not open")
	}
	tt.ClickAt(ui.Point{X: 30, Y: 60})
	tt.Advance(300 * time.Millisecond)
	if a.moreOpen.Peek() {
		t.Fatal("a press outside did not close the menu")
	}
}

func TestMoreMenuClosesOnEscape(t *testing.T) {
	a := testApp(service{name: "caddy", status: statusStopped})
	a.dir = t.TempDir()
	a.winsw.Set("winsw.exe")
	tt := ui.NewTester(a.view, 480, 360)
	if err := tt.Click(locales.More()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(300 * time.Millisecond)
	if a.moreOpen.Peek() {
		t.Fatal("Escape did not close the menu")
	}
}
