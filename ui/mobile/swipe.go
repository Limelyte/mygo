package mobile

import (
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwipeAction is a button a SwipeRow reveals.
type SwipeAction struct {
	Label string
	// Icon, when set, shows above the label, as Mail's swipe actions.
	Icon *ui.SVG
	// Color is its background, the theme's Danger for one that is
	// Destructive, or else its Accent, when not set.
	Color       style.Color
	Destructive bool
	// Leaves slides the row away before OnTap runs, as Mail's Archive
	// and Trash: the face goes on past the row's edge, the action filling
	// the row, and OnTap runs as it gets there. A list with MoveAnimation
	// then closes the row's place. A row still there a moment later (its
	// action kept it, or undid itself) slides back.
	Leaves bool
	OnTap  func()
}

// SwipeOptions are the actions a SwipeRow reveals.
type SwipeOptions struct {
	Leading, Trailing []SwipeAction
	// Rounded draws each action as a rounded tile, a little apart from
	// the next and from the row's edges, as iOS 26's Mail does; else they
	// fill the row's height edge to edge.
	Rounded bool
	// Full lets a drag past most of the row run the action at its edge,
	// the first of Leading or the last of Trailing, as Mail's full swipe.
	Full bool
	// Trackpad has two fingers on a touchpad swipe the row sideways, as
	// Mail's on a Mac, and nothing else: a mouse's drag stays the list's,
	// for choosing rows and dragging them away.
	Trackpad bool
}

// SwipeState is how a SwipeRow rests, for the app to close it: its zero
// value is a closed row.
type SwipeState struct {
	rest *ui.Signal[float32] // how far toward its end: over 0, Leading shows
}

func (s *SwipeState) offset() *ui.Signal[float32] {
	if s.rest == nil {
		s.rest = ui.NewSignal[float32](0)
	}
	return s.rest
}

// Close puts the row back, hiding its actions.
func (s *SwipeState) Close() { s.offset().Set(0) }

// Open reports whether the row shows its actions.
func (s *SwipeState) Open() bool { return s.offset().Get() != 0 }

const swipeActionWidth = 80

// swipeTileInset is the room around a Rounded action's tile.
const swipeTileInset = 6

// SwipeRow shows content that a finger swipes aside to reveal actions
// behind it, as UITableView's swipe actions: Trailing as it goes left,
// Leading as it goes right, and the other way around right to left. A
// finger going down the list scrolls the list instead. s keeps how it
// rests, nil for the row's own.
//
//	mobile.SwipeRow(nil, mobile.SwipeOptions{
//		Trailing: []mobile.SwipeAction{{Label: "Delete", Destructive: true, OnTap: func() { app.remove(id) }}},
//	}, func() { ui.Text(title) })
func SwipeRow(s *SwipeState, o SwipeOptions, content func()) ui.Element {
	c := ui.Current()
	if s == nil {
		s = &SwipeState{}
	}
	rest := s.offset()
	// leaving is the side a Leaves action slid the face off toward, 0
	// for none: the action keeps the whole row while the face is gone.
	leaving := ui.NewSignal(0)
	// How far the face opens: over the actions, and over the room around
	// Rounded tiles, which keeps the first apart from the face too.
	opens := func(list []SwipeAction) float32 {
		if len(list) == 0 {
			return 0
		}
		w := float32(len(list)) * swipeActionWidth
		if o.Rounded {
			w += swipeTileInset
		}
		return w
	}
	trailing, leading := opens(o.Trailing), opens(o.Leading)
	box := ui.Box().BaseStyle(style.Width(style.Fill), style.Overflow(style.Clip))
	width := func() float32 { return ui.Untrack(box.Bounds).W }
	d := newDrag(c, style.Horizontal)
	// toward is which way the row's end is: 1 for the right, -1 for the
	// left right to left. The row sets it as it is made (below), where its
	// own direction can be told; the callbacks run elsewhere.
	way := ui.NewSignal[float32](1)
	toward := way.Get
	// x is how far the face is off its place, toward the row's end for
	// more than nothing; side is the side it uncovers, 1 the leading, -1
	// the trailing, 0 none.
	x := func() float32 { return rest.Get() + toward()*d.at.Get() }
	side := ui.NewMemo(func() int {
		switch v := x(); {
		case v > 0.5 && len(o.Leading) > 0:
			return 1
		case v < -0.5 && len(o.Trailing) > 0:
			return -1
		}
		return 0
	})
	// full says a drag went far enough that letting go runs the action
	// at the edge, which then takes the whole room.
	// A function, not a memo: the tiles' styles did not follow a memo of
	// it (TestSwipeRowFull), though a minimal memo in a style does.
	full := func() bool {
		sd := side.Get()
		if l := leaving.Get(); l != 0 {
			return sd == l
		}
		return o.Full && sd != 0 && abs(x()) > fullLine(width(), leading, trailing, sd)
	}
	ui.Watch(full, func(on, was bool) {
		if on != was && d.dragging.Peek() {
			mygo.Haptics.Light()
		}
	})
	run := func(a SwipeAction, sd int) {
		if !a.Leaves || sd == 0 {
			s.Close()
			if a.OnTap != nil {
				a.OnTap()
			}
			return
		}
		w := width()
		if w <= 0 {
			w = 400
		}
		leaving.Set(sd)
		rest.Set(float32(sd) * w)
		c.After(swipeLeave, func() {
			if a.OnTap != nil {
				a.OnTap()
			}
			c.After(swipeReturn, func() {
				leaving.Set(0)
				s.Close()
			})
		})
	}
	box.Children(func() {
		if o.Trackpad {
			// The whole row takes the fingers: the face slides out from
			// under the pointer as it goes.
			box.OnScroll(d.wheel)
		}
		// Made anew as the direction turns, as a PageView's pages.
		ui.Dynamic(func() {
			if c.Direction() == ui.RightToLeft {
				way.Set(-1)
			} else {
				way.Set(1)
			}
			// Only the side the face uncovers has its actions: the other's
			// would show past them where the row is narrower than both. At
			// rest there are none: they would sit behind the face, whose edges
			// an over-scrolling list scales, and a line of their color shows
			// through them (#2931); without them, a row at rest also spares
			// building its actions in every frame.
			actions := func(list []SwipeAction, end bool) {
				// They share the room the face uncovers, growing with the
				// drag. Closing, they leave as the face slides back over them:
				// clipped away toward the row's edge with the face's spring,
				// so they stay under it until it is back.
				edge := 0
				st := style.Of(style.Direction(style.Horizontal), style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Align(style.Stretch))
				if end {
					edge = len(list) - 1
					st = style.Of(st, style.InsetEnd(0))
				} else {
					st = style.Of(st, style.InsetStart(0))
				}
				if end == (way.Peek() > 0) { // at the right
					st = style.Of(st, style.Exit(style.ClipInset(style.Inset{Left: 100, Percent: true})))
				} else {
					st = style.Of(st, style.Exit(style.ClipInset(style.Inset{Right: 100, Percent: true})))
				}
				if o.Rounded {
					st = style.Of(st, style.Padding(swipeTileInset, swipeTileInset/2))
				}
				ui.Row().Style(st, style.Dynamic(func() style.Attr {
					return style.Of(style.Width(max(0, abs(x()))), ui.Animate(d.transition()))
				})).Children(func() {
					for i, a := range list {
						bg := a.Color
						if !bg.IsSet() {
							bg = style.Palette.Accent
							if a.Destructive {
								bg = style.Palette.Danger
							}
						}
						dir, size := style.Horizontal, float32(14)
						if a.Icon != nil {
							dir, size = style.Vertical, 12.5
						}
						shape := style.Of()
						if o.Rounded {
							shape = style.Of(style.Radius(14))
						}
						tile := ui.Row().Style(style.Direction(dir), style.Gap(4), shape, style.Align(style.Center), style.Justify(style.Center),
							style.Background(bg), style.MinWidth(0), style.Overflow(style.Clip),
							style.Dynamic(func() style.Attr {
								// The others fold away as the edge's takes the room.
								grow, m := float32(1), float32(0)
								if o.Rounded {
									m = swipeTileInset / 2
								}
								if full() && i != edge {
									grow, m = 0, 0
								}
								return style.Of(style.Width(0), style.Grow(grow), style.Margin(0, m), ui.Animate(settleTransition()))
							})).
							Role(ui.RoleButton).Label(a.Label).OnClick(func() {
							if end {
								run(a, -1)
							} else {
								run(a, 1)
							}
						})
						tile.Children(func() {
							if a.Icon != nil {
								ui.Icon(a.Icon).Style(style.Width(22), style.Height(22), style.NoShrink(true), style.TextColor(style.RGB(255, 255, 255)))
							}
							ui.Text(a.Label).Style(style.TextColor(style.RGB(255, 255, 255)), style.FontSize(size), style.FontWeight(style.Medium),
								style.TextAlign(style.Center), style.NoWrap(true), style.NoShrink(true))
						})
					}
				})
			}
			ui.Show(func() bool { return side.Get() == 1 }, func() { actions(o.Leading, false) })
			ui.Show(func() bool { return side.Get() == -1 }, func() { actions(o.Trailing, true) })
			// The content, over them.
			face := ui.Box().Style(style.Dynamic(func() style.Attr {
				return style.Of(style.Width(style.Fill), style.Background(style.Palette.Background),
					style.X(toward()*x()), style.Scale(1), ui.Animate(d.transition()))
			}))
			if !o.Trackpad {
				d.on(face).OnClick(func() {
					// A tap on the content of an open row closes it.
					if !d.moved && rest.Peek() != 0 {
						s.Close()
					}
				})
			}
			d.bounds = func() (float32, float32) {
				r := rest.Peek()
				lo, hi := -trailing, leading
				if w := width(); o.Full && w > 0 {
					// As far as the row is wide, toward a full swipe.
					if trailing > 0 {
						lo = -w
					}
					if leading > 0 {
						hi = w
					}
				}
				if way.Peek() < 0 {
					return r - hi, r - lo
				}
				return lo - r, hi - r
			}
			d.release = func(pos, velocity float32) {
				at := rest.Peek() + way.Peek()*pos
				if w := width(); o.Full && w > 0 {
					switch {
					case at > fullLine(w, leading, trailing, 1) && len(o.Leading) > 0:
						run(o.Leading[0], 1)
						return
					case at < -fullLine(w, leading, trailing, -1) && len(o.Trailing) > 0:
						run(o.Trailing[len(o.Trailing)-1], -1)
						return
					}
				}
				to := max(-trailing, min(leading, at+way.Peek()*throw(velocity)))
				points := []float32{0}
				if trailing > 0 {
					points = append(points, -trailing)
				}
				if leading > 0 {
					points = append(points, leading)
				}
				rest.Set(points[nearest(to, points)])
			}
			face.Children(func() {
				// Untrack so theme or signal reads inside content do not
				// remake the row; only its own direction does.
				ui.Untrack(func() struct{} { content(); return struct{}{} })
			})
		})
	})
	return box
}

// swipeLeave is how long a Leaves action's row takes to slide off before
// the action runs; swipeReturn how long after it a row still there waits
// to slide back.
const (
	swipeLeave  = 200 * time.Millisecond
	swipeReturn = 600 * time.Millisecond
)

// fullSwipe is how far across its row a full swipe goes before letting go
// runs the action at the edge.
const fullSwipe = 0.6

// fullLine is how far a full swipe toward side goes on a row w wide: most
// of the row, and well past where it rests open, so a row narrower than
// its actions and more opens before it runs one.
func fullLine(w, leading, trailing float32, side int) float32 {
	open := leading
	if side < 0 {
		open = trailing
	}
	if w <= 0 {
		return float32(math.Inf(1))
	}
	return min(max(w*fullSwipe, open+64), w*0.92)
}

// cover is how a SwipeRow's actions leave as its face closes over them:
// with the face's spring (settleTransition), clipped from the face's side.
var cover *ui.Transition

func coverTransition() *ui.Transition {
	if cover == nil {
		cover = &ui.Transition{Animation: ui.Snappy, ClipInset: true}
	}
	return cover
}
