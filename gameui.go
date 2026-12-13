// Package gameui lays out anchored HUDs and menus and routes input without
// a renderer, window system or editor dependency.
package gameui

import (
	"fmt"
	"iter"
	"math"
)

// ID identifies a widget across layouts, independently of its text.
type ID string

// Action identifies the gameplay command dispatched by a control.
type Action string

// Event identifies both the source control and the command it invoked.
type Event struct {
	Source ID
	Action Action
}

// Rect includes the left and top edges and excludes the right and bottom.
type Rect struct{ Left, Top, Right, Bottom float64 }

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func (r Rect) finite() bool {
	return finite(r.Left) && finite(r.Top) && finite(r.Right) && finite(r.Bottom)
}

func (r Rect) empty() bool { return r.Left >= r.Right || r.Top >= r.Bottom }

func (r Rect) intersect(other Rect) Rect {
	return Rect{max(r.Left, other.Left), max(r.Top, other.Top),
		min(r.Right, other.Right), min(r.Bottom, other.Bottom)}
}

// Box positions each edge at a fraction of the parent span, then adds a
// signed offset in logical units. Equal anchors give a fixed-size axis.
type Box struct{ Anchors, Offsets Rect }

// Fill stretches a widget to its parent, inset equally on every side.
func Fill(inset float64) Box {
	return Box{Rect{0, 0, 1, 1}, Rect{inset, inset, -inset, -inset}}
}

func (b Box) valid() bool {
	a, o := b.Anchors, b.Offsets
	return a.finite() && o.finite() &&
		0 <= a.Left && a.Left <= a.Right && a.Right <= 1 &&
		0 <= a.Top && a.Top <= a.Bottom && a.Bottom <= 1 &&
		(a.Left != a.Right || o.Left < o.Right) && (a.Top != a.Bottom || o.Top < o.Bottom)
}

func (b Box) resolve(parent Rect, scale float64) Rect {
	x := func(a, d float64) float64 { return (1-a)*parent.Left + a*parent.Right + d*scale }
	y := func(a, d float64) float64 { return (1-a)*parent.Top + a*parent.Bottom + d*scale }
	a, o := b.Anchors, b.Offsets
	return Rect{x(a.Left, o.Left), y(a.Top, o.Top), x(a.Right, o.Right), y(a.Bottom, o.Bottom)}
}

// Widget is an authored control or container. A binding supplies text from
// a named field. Style is an opaque key for the rendering host.
type Widget struct {
	ID                   ID
	Box                  Box
	Text, Binding, Style string
	Action               Action
	Disabled             bool
	Children             []*Widget
}

type node struct {
	widget Widget
	parent int
}

// Screen is an immutable compiled tree, reusable across players and frames.
type Screen struct {
	nodes []node
	index map[ID]int
}

// Compile validates a tree against the available text fields. It snapshots
// all widget data. Each occurrence in the tree needs its own unique ID.
func Compile(root *Widget, fields ...string) (*Screen, error) {
	known := make(map[string]bool, len(fields))
	for _, key := range fields {
		if key == "" || known[key] {
			return nil, fmt.Errorf("empty or duplicate field %q", key)
		}
		known[key] = true
	}
	s := &Screen{index: make(map[ID]int)}
	active := map[*Widget]bool{}
	var add func(*Widget, int) error
	add = func(w *Widget, parent int) error {
		if w == nil || w.ID == "" {
			return fmt.Errorf("missing widget or ID")
		}
		if active[w] {
			return fmt.Errorf("cycle at widget %q", w.ID)
		}
		if _, ok := s.index[w.ID]; ok {
			return fmt.Errorf("duplicate widget %q", w.ID)
		}
		if !w.Box.valid() {
			return fmt.Errorf("widget %q: invalid anchors or offsets", w.ID)
		}
		if w.Binding != "" && (!known[w.Binding] || w.Text != "") {
			return fmt.Errorf("widget %q: unknown or conflicting text binding %q", w.ID, w.Binding)
		}
		i := len(s.nodes)
		s.index[w.ID] = i
		copyOf := *w
		copyOf.Children = nil
		s.nodes = append(s.nodes, node{copyOf, parent})
		active[w] = true
		for _, child := range w.Children {
			if err := add(child, i); err != nil {
				return err
			}
		}
		delete(active, w)
		return nil
	}
	if err := add(root, -1); err != nil {
		return nil, err
	}
	return s, nil
}

// Viewport describes physical dimensions and safe-area margins in pixels.
// Scale is the number of physical pixels per logical unit.
type Viewport struct {
	Width, Height, Scale float64
	Safe                 Insets
}

type Insets struct{ Left, Top, Right, Bottom float64 }

func (v Viewport) safeRect() Rect {
	m := v.Safe
	return Rect{m.Left, m.Top, v.Width - m.Right, v.Height - m.Bottom}
}

// Item is a resolved widget. Render at Bounds and scissor to Clip.
type Item struct {
	ID           ID
	Action       Action
	Text, Style  string
	Bounds, Clip Rect
	Disabled     bool
}

func (i Item) interactive() bool { return !i.Disabled && i.Action != "" && !i.Clip.empty() }

// Frame keeps drawing and input on the same snapshot.
type Frame struct {
	screen *Screen
	items  []Item
	view   Viewport
}

// Viewport returns the physical dimensions, margins and scale used for this layout.
func (f *Frame) Viewport() Viewport { return f.view }

// Layout resolves a complete frame against the current text values.
// Children anchor to their parent's full bounds and inherit its clip.
func (s *Screen) Layout(v Viewport, values map[string]string) (*Frame, error) {
	m := v.Safe
	safe := v.safeRect()
	if !finite(v.Scale) || v.Scale <= 0 || !safe.finite() || safe.empty() ||
		m.Left < 0 || m.Top < 0 || m.Right < 0 || m.Bottom < 0 {
		return nil, fmt.Errorf("invalid viewport, scale or safe area")
	}
	f := &Frame{screen: s, view: v, items: make([]Item, len(s.nodes))}
	for i, n := range s.nodes {
		w := n.widget
		parent := Item{Bounds: safe, Clip: safe}
		if n.parent >= 0 {
			parent = f.items[n.parent]
		}
		r := w.Box.resolve(parent.Bounds, v.Scale)
		if !r.finite() {
			return nil, fmt.Errorf("widget %q: layout overflow", w.ID)
		}
		text := w.Text
		if w.Binding != "" {
			var ok bool
			text, ok = values[w.Binding]
			if !ok {
				return nil, fmt.Errorf("widget %q: missing field %q", w.ID, w.Binding)
			}
		}
		f.items[i] = Item{ID: w.ID, Action: w.Action, Text: text, Style: w.Style, Bounds: r, Clip: r.intersect(parent.Clip), Disabled: w.Disabled || parent.Disabled}
	}
	return f, nil
}

// Items yields visible controls in paint order, with parents first.
func (f *Frame) Items() iter.Seq[Item] {
	return func(yield func(Item) bool) {
		for _, item := range f.items {
			if !item.Clip.empty() && !yield(item) {
				return
			}
		}
	}
}

// Lookup returns a resolved item, including a fully clipped one.
func (f *Frame) Lookup(id ID) (Item, bool) {
	i, ok := f.screen.index[id]
	if !ok {
		return Item{}, false
	}
	return f.items[i], true
}

// ParentClip limits effects such as shadows that extend outside a widget.
// The root inherits the viewport safe area. Unknown IDs return an empty clip.
func (f *Frame) ParentClip(id ID) Rect {
	i, ok := f.screen.index[id]
	if !ok {
		return Rect{}
	}
	if parent := f.screen.nodes[i].parent; parent >= 0 {
		return f.items[parent].Clip
	}
	return f.view.safeRect()
}

// Hit returns the topmost enabled action at physical pixel coordinates.
func (f *Frame) Hit(x, y float64) (Event, bool) {
	for j := len(f.items) - 1; j >= 0; j-- {
		i := f.items[j]
		c := i.Clip
		if i.interactive() && x >= c.Left && x < c.Right && y >= c.Top && y < c.Bottom {
			return Event{i.ID, i.Action}, true
		}
	}
	return Event{}, false
}

// Focus moves from current in document order and wraps. An unknown ID
// starts at the first control (last for reverse). No controls yields "".
func (f *Frame) Focus(current ID, reverse bool) ID {
	i, ok := f.screen.index[current]
	step := 1
	if reverse {
		step = -1
	}
	if !ok {
		i = -1
		if reverse {
			i = 0
		}
	}
	n := len(f.items)
	for range n {
		i = (i + step + n) % n
		if f.items[i].interactive() {
			return f.items[i].ID
		}
	}
	return ""
}

// Activate routes keyboard or controller confirmation through a stable ID.
func (f *Frame) Activate(id ID) (Event, bool) {
	item, ok := f.Lookup(id)
	if !ok || !item.interactive() {
		return Event{}, false
	}
	return Event{id, item.Action}, true
}
