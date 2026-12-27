package ui

import (
	"image/color"
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

// TestFocusRingGeometry draws the ring of a focused button as the theme
// and the element set it, and reads where it is.
func TestFocusRingGeometry(t *testing.T) {
	white := color.RGBA{255, 255, 255, 255}
	red := style.RGB(255, 0, 0)
	// ring returns the columns, from the button's left edge at x=20, the
	// ring paints on the button's middle row, and its color there.
	ring := func(theme func(*Theme), elem func(Element)) (cols []int, at color.RGBA) {
		tt := NewTester(func() {
			th := *LightTheme()
			th.Background = style.RGB(255, 255, 255)
			th.Focus = red
			if theme != nil {
				theme(&th)
			}
			Current().SetTheme(&th)
			Column().Style(style.Padding(20), style.Align(style.Start)).Children(func() {
				b := Box().Style(style.Width(40), style.Height(20)).Focusable().OnClick(func() {}).Label("b")
				if elem != nil {
					elem(b)
				}
			})
		}, 100, 60)
		tt.Key(0, KeyTab)
		img := tt.Image()
		for x := 10; x < 30; x++ {
			if c := img.RGBAAt(x, 30); c != white {
				cols = append(cols, x-20)
				at = c
			}
		}
		return cols, at
	}
	for _, tc := range []struct {
		name  string
		theme func(*Theme)
		elem  func(Element)
		want  []int
		color color.RGBA
	}{
		{"default", nil, nil, []int{-3, -2}, color.RGBA{255, 0, 0, 255}},
		{"theme's width and offset", func(t *Theme) { t.FocusRingWidth, t.FocusRingOffset = 3, 2 }, nil, []int{-5, -4, -3}, color.RGBA{255, 0, 0, 255}},
		{"on the edge", func(t *Theme) { t.FocusRingOffset = 0 }, nil, []int{-2, -1}, color.RGBA{255, 0, 0, 255}},
		{"inside, set on the element", nil, func(e Element) { e.FocusRingOffset(-4) }, []int{2, 3}, color.RGBA{255, 0, 0, 255}},
		{"the element's color", nil, func(e Element) { e.FocusRingColor(style.RGB(0, 0, 255)) }, []int{-3, -2}, color.RGBA{0, 0, 255, 255}},
		{"turned off", nil, func(e Element) { e.FocusRing(false) }, nil, color.RGBA{}},
	} {
		cols, at := ring(tc.theme, tc.elem)
		if !slices.Equal(cols, tc.want) || at != tc.color {
			t.Errorf("%s: the ring covers columns %v in %v, want %v in %v", tc.name, cols, at, tc.want, tc.color)
		}
	}
}

// A widget that turned its ring off draws its own around a part of
// itself with Painter.FocusRing while FocusVisible, with the element's
// offset.
func TestPainterFocusRing(t *testing.T) {
	var box Element
	visible := []bool{}
	tt := NewTester(func() {
		th := *LightTheme()
		th.Background = style.RGB(255, 255, 255)
		th.Focus = style.RGB(255, 0, 0)
		Current().SetTheme(&th)
		Column().Style(style.Padding(20), style.Align(style.Start)).Children(func() {
			box = Box().Style(style.Width(60), style.Height(20)).Focusable().FocusRing(false).FocusRingOffset(0)
			box.Draw(func(p *Painter, r Rect) {
				visible = append(visible, box.FocusVisible())
				if box.FocusVisible() {
					p.FocusRing(Rect{X: r.X + 40, Y: r.Y, W: 20, H: 20}, 0)
				}
			})
		})
	}, 120, 60)
	tt.Key(0, KeyTab)
	if !visible[len(visible)-1] {
		t.Fatalf("FocusVisible is false after Tab")
	}
	img := tt.Image()
	if c := img.RGBAAt(59, 30); c.R != 255 || c.G != 0 {
		t.Errorf("no ring at the part's left edge: %v", c)
	}
	if c := img.RGBAAt(19, 30); c.G != 255 {
		t.Errorf("the element's own ring shows at its left edge: %v", c)
	}
	tt.ClickAt(Point{25, 30})
	if box.FocusVisible() {
		t.Errorf("FocusVisible after a click")
	}
}

// DimDisabled(false) keeps a widget's opacity while it is disabled.
func TestDimDisabled(t *testing.T) {
	for _, dim := range []bool{true, false} {
		tt := NewTester(func() {
			th := *LightTheme()
			th.Background = style.RGB(255, 255, 255)
			Current().SetTheme(&th)
			Column().Style(style.Padding(10)).Children(func() {
				PrimaryButton("Go").Disabled(true).DimDisabled(dim)
			})
		}, 140, 60)
		r, _ := tt.Find("Go")
		c := tt.Image().RGBAAt(int(r.X+3), int(r.Y+r.H/2))
		accent := LightTheme().Accent
		faded := c.R != accent.R || c.G != accent.G || c.B != accent.B
		if faded != dim {
			t.Errorf("DimDisabled(%v): the face is %v (accent %v)", dim, c, accent)
		}
		if err := tt.Click("Go"); err != nil || tt.Focused("Go") {
			t.Errorf("DimDisabled(%v): the disabled button took the press", dim)
		}
	}
}

// The ring of an element as wide as the box that clips it, as a row of a
// list, keeps its sides: they go inside, where nothing cuts them off.
func TestFocusRingAsWideAsItsClip(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	tt := NewTester(func() {
		th := *LightTheme()
		th.Background, th.Focus = style.RGB(255, 255, 255), style.RGB(255, 0, 0)
		Current().SetTheme(&th)
		Column().Style(style.Padding(20)).Children(func() {
			Column().Style(style.Width(60), style.Height(60), style.Padding(20, 0), style.Overflow(style.Clip)).Children(func() {
				Box().Style(style.Width(60), style.Height(20)).Focusable().OnClick(func() {}).Label("row")
			})
		})
	}, 100, 100)
	tt.Key(0, KeyTab)
	img := tt.Image()
	var cols, rows []int
	for x := range 100 {
		if img.RGBAAt(x, 50) == red {
			cols = append(cols, x-20)
		}
	}
	for y := range 100 {
		if img.RGBAAt(50, y) == red {
			rows = append(rows, y-40)
		}
	}
	if want := []int{0, 1, 58, 59}; !slices.Equal(cols, want) {
		t.Errorf("the ring's sides cover columns %v, want %v", cols, want)
	}
	if want := []int{-3, -2, 21, 22}; !slices.Equal(rows, want) {
		t.Errorf("its top and bottom cover rows %v, want %v", rows, want)
	}
}
