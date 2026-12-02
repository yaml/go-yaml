package textarea

import (
	"strings"
	"testing"
)

func TestLosslessInput(t *testing.T) {
	input := strings.Repeat("key: \"a\tb\"\r\n", 150) + "invalid: \xff\xfe\n"
	m := New()
	m.CharLimit = 0
	m.SetValue(input)
	if m.Value() != input {
		t.Fatal("input changed or truncated")
	}
	m.CursorEnd()
	m.InsertString("tail\t")
	if !strings.Contains(m.Value(), "\xff\xfe") || !strings.Contains(m.Value(), "tail\t") {
		t.Fatal("editing lost bytes")
	}
}

func TestClickScrolledWrappedLines(t *testing.T) {
	m := New()
	m.CharLimit = 0
	m.SetWidth(20)
	m.SetHeight(3)
	m.SetValue("first\nsecond\nthird\nfourth\nfifth")
	m.row = 4
	m.CursorStart()
	m.repositionView()
	top := m.viewport.YOffset
	m.Click(8, 0)
	if m.row != top {
		t.Fatalf("click row %d, want %d", m.row, top)
	}
	m.SetValue(strings.Repeat("x", 50) + "\nlast")
	m.row = 0
	m.CursorStart()
	m.repositionView()
	m.Click(m.promptWidth+4, 1)
	if m.row != 0 || m.col == 0 {
		t.Fatal("wrapped click missed continuation")
	}
}

func TestGotoTopAfterLoadingLongInput(t *testing.T) {
	m := New()
	m.CharLimit = 0
	m.SetWidth(30)
	m.SetHeight(5)
	input := "first line\n" + strings.Repeat("more lines\n", 50)
	m.SetValue(input)
	m.View()
	m.repositionView()
	if m.viewport.YOffset == 0 {
		t.Fatal("expected loaded input to scroll to end")
	}
	m.GotoTop()
	m.SetWidth(20)
	m.SetHeight(4)
	m.repositionView()
	if m.Line() != 0 || m.col != 0 || m.viewport.YOffset != 0 {
		t.Fatal("cursor and viewport should start at line one")
	}
	if m.Value() != input {
		t.Fatal("navigation changed input")
	}
}

func TestManualScrollSurvivesBackgroundUpdates(t *testing.T) {
	m := New()
	m.CharLimit = 0
	m.SetWidth(30)
	m.SetHeight(4)
	input := "FIRST\n" + strings.Repeat("middle\n", 40) + "LAST"
	m.SetValue(input)
	m.GotoTop()
	m.Focus()
	m.Scroll(100)
	offset := m.viewport.YOffset
	m, _ = m.Update(nil)
	if offset == 0 || m.viewport.YOffset != offset || !strings.Contains(m.View(), "LAST") {
		t.Fatal("background update reset manual scroll")
	}
	if m.Value() != input {
		t.Fatal("scroll changed input")
	}
	m.Scroll(-100)
	if m.viewport.YOffset != 0 || !strings.Contains(m.View(), "FIRST") {
		t.Fatal("cannot scroll back to top")
	}
}

func TestTwoColumnTabs(t *testing.T) {
	m := New()
	m.Prompt = ""
	m.ShowLineNumbers = false
	m.SetWidth(20)
	m.SetHeight(4)
	m.SetValue("\tb: 123\n  next")
	m.row = 0
	m.SetCursor(1)
	if m.LineInfo().CharOffset != 2 {
		t.Fatal("tab cursor offset", m.LineInfo())
	}
	if !strings.Contains(m.View(), "⟶ b: 123") {
		t.Fatal("tab does not render in two columns", m.View())
	}
	m.CursorDown()
	if m.col != 2 {
		t.Fatal("vertical cursor did not retain display column", m.col)
	}
	m.CursorUp()
	if m.col != 1 {
		t.Fatal("vertical cursor did not account for tab", m.col)
	}
	for x, want := range []int{0, 0, 1, 2} {
		m.Click(x, 0)
		if m.col != want {
			t.Fatalf("click %d: got %d, want %d", x, m.col, want)
		}
	}
	if m.Value() != "\tb: 123\n  next" {
		t.Fatal("display changed raw tabs")
	}
	for _, row := range m.memoizedWrap([]rune("\t\t\t\t"), 4) {
		if displayWidth(row) > 5 {
			t.Fatal("tabs exceed wrap width", row)
		}
	}
}
