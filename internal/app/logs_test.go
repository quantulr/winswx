package app

import (
	"fmt"
	"mygo/internal/locales"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestReadLogTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.log")
	if err := os.WriteFile(path, []byte("aa\nbb\ncc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, trunc, err := readLogTail(path, 100)
	if err != nil || trunc || got != "aa\nbb\ncc\n" {
		t.Fatalf("whole file = %q, trunc %v, %v", got, trunc, err)
	}
	got, trunc, err = readLogTail(path, 5)
	if err != nil || !trunc || got != "cc\n" {
		t.Fatalf("tail = %q, trunc %v, %v", got, trunc, err)
	}
}

func TestOpenLogs(t *testing.T) {
	dir := t.TempDir()
	serviceDir := filepath.Join(dir, "demo")
	if err := os.MkdirAll(serviceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(serviceDir, "demo.out.log"),
		[]byte("old\nlast line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(serviceDir, "demo.err.log"),
		[]byte("error line\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := newApp()
	a.dir = dir
	a.openLogsDialog("demo")
	if a.dialog.Peek() != dialogLogs {
		t.Fatal("the logs dialog did not open")
	}
	if a.logsFile.Peek() != "demo.out.log" {
		t.Fatalf("selected %q, want the output log", a.logsFile.Peek())
	}
	if !strings.Contains(a.logsText.Peek(), "last line") {
		t.Errorf("the log tail %q does not hold the last line", a.logsText.Peek())
	}
	tt := ui.NewTester(a.view, 480, 360)
	if !tt.HasText("last line") {
		t.Errorf("texts %q do not show the log", tt.Texts())
	}

	// Choosing the other segment reads the other log.
	a.logsTab.Set(2) // demo.err.log, the third option
	tt.Frame()
	if a.logsFile.Peek() != "demo.err.log" {
		t.Fatalf("the segmented control chose %q", a.logsFile.Peek())
	}
	if !strings.Contains(a.logsText.Peek(), "error line") {
		t.Errorf("the error log tail = %q", a.logsText.Peek())
	}
}

func TestLogsKeepHeight(t *testing.T) {
	dir := t.TempDir()
	serviceDir := filepath.Join(dir, "demo")
	if err := os.MkdirAll(serviceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	var big strings.Builder
	for i := 0; i < 4000; i++ {
		fmt.Fprintf(&big, "line %d with enough words to fill it\n", i)
	}
	if err := os.WriteFile(filepath.Join(serviceDir, "demo.out.log"),
		[]byte(big.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(serviceDir, "demo.err.log"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	a := newApp()
	a.dir = dir
	a.openLogsDialog("demo")
	tt := ui.NewTester(a.view, 480, 360)
	tt.Advance(300 * time.Millisecond)
	before, ok := tt.Find(locales.Close())
	if !ok {
		t.Fatal("Close not found")
	}
	a.logsTab.Set(2) // demo.err.log, empty
	tt.Frame()
	after, ok := tt.Find(locales.Close())
	if !ok {
		t.Fatal("Close not found after switching logs")
	}
	if before != after {
		t.Errorf("the dialog moved: Close at %v, then %v", before, after)
	}
}

func TestLogsSingleFile(t *testing.T) {
	dir := t.TempDir()
	serviceDir := filepath.Join(dir, "demo")
	if err := os.MkdirAll(serviceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(serviceDir, "demo.err.log"),
		[]byte("boom\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := newApp()
	a.dir = dir
	a.openLogsDialog("demo")
	want := []string{"demo.wrapper.log", "demo.out.log", "demo.err.log"}
	got := a.logsOptions.Peek()
	if len(got) != len(want) {
		t.Fatalf("options = %v, want %v", got, want)
	}
	for i, name := range want {
		if got[i] != name {
			t.Errorf("option %d = %q, want %q", i, got[i], name)
		}
	}
	existing := a.logsExisting.Peek()
	if existing[0] || existing[1] || !existing[2] {
		t.Errorf("existing = %v, want only the error log", existing)
	}
	if a.logsFile.Peek() != "demo.err.log" || a.logsTab.Peek() != 2 {
		t.Errorf("chose %q at %d, want the error log", a.logsFile.Peek(), a.logsTab.Peek())
	}

	tt := ui.NewTester(a.view, 480, 360)
	for _, label := range []string{"out.log", "err.log", "wrapper.log"} {
		if !tt.HasText(label) {
			t.Errorf("texts %q do not name %q", tt.Texts(), label)
		}
	}
	if !tt.HasText("boom") {
		t.Errorf("texts %q do not show the log", tt.Texts())
	}
}

func TestLogsNoFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	a := newApp()
	a.dir = dir
	a.openLogsDialog("demo")
	if a.logsFile.Peek() != "" {
		t.Fatalf("chose %q, want no log", a.logsFile.Peek())
	}
	tt := ui.NewTester(a.view, 480, 360)
	if !tt.HasText(locales.NoLogs()) {
		t.Errorf("texts %q do not show the empty state", tt.Texts())
	}
	for _, label := range []string{"out.log", "err.log", "wrapper.log"} {
		if tt.HasText(label) {
			t.Errorf("texts %q show %q without any log file", tt.Texts(), label)
		}
	}
}

func TestLogsWrapperDefault(t *testing.T) {
	dir := t.TempDir()
	serviceDir := filepath.Join(dir, "demo")
	if err := os.MkdirAll(serviceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"demo.out.log", "demo.err.log", "demo.wrapper.log"} {
		if err := os.WriteFile(filepath.Join(serviceDir, name), []byte(name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := newApp()
	a.dir = dir
	a.openLogsDialog("demo")
	if a.logsFile.Peek() != "demo.wrapper.log" || a.logsTab.Peek() != 0 {
		t.Fatalf("chose %q at %d, want the wrapper log", a.logsFile.Peek(), a.logsTab.Peek())
	}
	if !strings.Contains(a.logsText.Peek(), "demo.wrapper.log") {
		t.Errorf("the tail = %q", a.logsText.Peek())
	}
}
