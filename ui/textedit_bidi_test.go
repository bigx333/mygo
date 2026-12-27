package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/text"

	"github.com/egoist/mygo/style"
)

// TestTextInputBidiSelection selects with Shift and the arrows from the
// middle of a Hebrew word rightward into the English after it: the
// selection covers what shows between the anchor and the caret, runes
// apart in the text's order, which copying, typing over it, undo and an
// input method's composition all take as it shows, in an input and an
// area.
func TestTextInputBidiSelection(t *testing.T) {
	for _, multi := range []bool{false, true} {
		v := NewSignal("abc אבג def")
		tt := NewTester(func() {
			if multi {
				TextArea(v).Label("field").AutoFocus().Style(style.Width(300))
			} else {
				TextInput(v).Label("field").AutoFocus().Style(style.Width(300))
			}
		}, 400, 200)
		ed := editOf(t, tt, "field")
		tt.e.handle(func() { ed.setSelection(6, 6) })
		tt.Frame()
		for range 3 {
			tt.Key(Shift, KeyRight)
		}
		if got := ed.ranges(); !slices.Equal(got, []text.Range{{Start: 4, End: 6}, {Start: 7, End: 8}}) {
			t.Fatalf("multi %v: the selection is %v", multi, got)
		}
		tt.Command("copy")
		if got := tt.Clipboard(); got != "אב " {
			t.Fatalf("multi %v: copied %q", multi, got)
		}
		tt.Type("X")
		if got := v.Peek(); got != "abc Xגdef" {
			t.Fatalf("multi %v: typing over it left %q", multi, got)
		}
		tt.Key(Cmd, KeyZ)
		if got := v.Peek(); got != "abc אבג def" || ed.selected() != "אב " {
			t.Fatalf("multi %v: undo left %q, selecting %q", multi, got, ed.selected())
		}
		c := tt.TextInputState().Client
		c.SetMarkedText(nil, "候補", TextInputRange{Start: 2, End: 2})
		tt.Frame()
		if got := v.Peek(); got != "abc גdef" {
			t.Fatalf("multi %v: a composition over it left %q", multi, got)
		}
		c.ReplaceText(nil, "é")
		tt.Frame()
		if got := v.Peek(); got != "abc éגdef" {
			t.Fatalf("multi %v: the composition committed %q", multi, got)
		}
		tt.Key(Cmd, KeyZ)
		if got := v.Peek(); got != "abc אבג def" || ed.selected() != "אב " {
			t.Fatalf("multi %v: undoing the composition left %q, selecting %q", multi, got, ed.selected())
		}
	}
}

// TestTextInputArrowsMoveVisually moves the caret with the arrows through
// a Hebrew word between English ones: Right goes right as the text shows,
// which is back in the text's order inside the Hebrew word, and Left
// comes back the same way.
func TestTextInputArrowsMoveVisually(t *testing.T) {
	v := NewSignal("abc אבג def")
	tt := NewTester(func() {
		TextInput(v).Label("field").AutoFocus().Style(style.Width(300))
	}, 400, 100)
	ed := editOf(t, tt, "field")
	tt.e.handle(func() { ed.setSelection(0, 0) })
	tt.Frame()
	var xs []float32 // the caret's 12 stops, from the left
	for i := range 12 {
		if i > 0 {
			tt.Key(0, KeyRight)
		}
		x, _, _ := ed.caretXY(ed.caret)
		xs = append(xs, x)
	}
	for i := 1; i < len(xs); i++ {
		if xs[i] <= xs[i-1] {
			t.Fatalf("Right went left on screen at step %d: %v", i, xs)
		}
	}
	for i := len(xs) - 1; i > 0; i-- {
		tt.Key(0, KeyLeft)
		if x, _, _ := ed.caretXY(ed.caret); x != xs[i-1] {
			t.Fatalf("Left from step %d is at %v, Right was at %v", i, x, xs[i-1])
		}
	}
}

// Left and Right leave a selection at its start and its end, also where it
// goes from the end of a line to the start of the next that the text wraps
// onto.
func TestArrowsLeaveASelectionAcrossAWrap(t *testing.T) {
	const words = "one two three four five six seven eight"
	v := NewSignal(words)
	tt := NewTester(func() {
		TextArea(v).Label("field").AutoFocus().Style(style.Width(150), style.Height(200))
	}, 400, 300)
	ed := editOf(t, tt, "field")
	l, _, _ := ed.position(0, 0)
	if len(l.Lines) < 2 {
		t.Fatal("the text does not wrap")
	}
	at := l.Lines[1].Start
	from, to := at-3, at+2
	for _, sel := range [][2]int{{from, to}, {to, from}} {
		for key, want := range map[Key]int{KeyLeft: from, KeyRight: to} {
			tt.e.handle(func() { ed.setSelection(sel[0], sel[1]) })
			tt.Frame()
			tt.Key(0, key)
			if ed.caret != want || ed.anchor != want {
				t.Errorf("selected %v, key %v: the caret is at %d (anchor %d), want %d", sel, key, ed.caret, ed.anchor, want)
			}
		}
	}
}
