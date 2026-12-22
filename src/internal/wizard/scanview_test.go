package wizard

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// view renders the model the way bubbletea v2 does and returns the screen text.
func view(t *testing.T, m *ScanModel) string {
	t.Helper()
	var model tea.Model = m
	return model.View().Content
}

func TestScanViewRendersPhaseCountsAndOutcome(t *testing.T) {
	m := NewScanModel()
	if got := view(t, m); !strings.Contains(got, "osaat") || !strings.Contains(got, "Starting") {
		t.Fatalf("initial view lacks the header and starting phase:\n%s", got)
	}

	m.Update(PhaseMsg{Phase: "Reading applications"})
	m.Update(CountMsg{Key: "apps", Count: 3})
	m.Update(CountMsg{Key: "apps", Count: 7}) // replaces, does not append
	m.Update(CountMsg{Key: "casks", Count: 2})
	got := view(t, m)
	for _, want := range []string{"Reading applications", "apps", "7", "casks", "2", "elapsed:"} {
		if !strings.Contains(got, want) {
			t.Errorf("view lacks %q:\n%s", want, got)
		}
	}
	if len(m.counts) != 2 {
		t.Errorf("counts = %d, want 2 (a repeated key replaces its line)", len(m.counts))
	}
	if strings.Contains(got, "scan complete") {
		t.Error("view reports completion before DoneMsg")
	}

	_, cmd := m.Update(DoneMsg{Duration: 4 * time.Second})
	if cmd == nil {
		t.Error("DoneMsg returned no command; the program would never quit")
	}
	if got := view(t, m); !strings.Contains(got, "scan complete") {
		t.Errorf("view lacks the completion line:\n%s", got)
	}

	failed := NewScanModel()
	failed.Update(DoneMsg{Err: errors.New("boom")})
	if got := view(t, failed); !strings.Contains(got, "scan failed: boom") {
		t.Errorf("view lacks the failure line:\n%s", got)
	}
}

func TestScanViewQuitsOnKeyPress(t *testing.T) {
	// bubbletea v2 delivers key presses as tea.KeyPressMsg; the v1 tea.KeyMsg
	// case would never match, and q would stop quitting.
	for _, code := range []rune{'q'} {
		m := NewScanModel()
		_, cmd := m.Update(tea.KeyPressMsg{Code: code, Text: string(code)})
		if cmd == nil {
			t.Fatalf("key %q returned no command", code)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("key %q did not produce tea.QuitMsg", code)
		}
	}
	m := NewScanModel()
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if cmd != nil {
		t.Error("an unbound key returned a command")
	}
}
