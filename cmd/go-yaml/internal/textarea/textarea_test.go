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
