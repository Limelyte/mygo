// Package mobile holds what phones' interfaces are made of and desktops'
// aren't: sheets that come up from the bottom edge, pages and rows that a
// finger swipes, wheels that it spins, bars at the screen's edges, and the
// press of Material's ink, each looking as on its system.
//
// It is built on package ui's public API, as any app could be, and apps
// that don't import it don't pay for it. It works with a mouse too, and on
// desktops, with the look of the system that Current chooses.
package mobile

import (
	"math"
	"runtime"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Look is the design a widget follows.
type Look uint8

const (
	// Automatic chooses by the system the app runs on.
	Automatic Look = iota
	// Cupertino follows Apple's Human Interface Guidelines.
	Cupertino
	// Material follows Google's Material Design.
	Material
)

var look = Automatic

// SetLook makes the widgets follow a design whatever the system, as an app
// with one design everywhere, or to see the other system's on this one.
// Widgets made after it follow it.
func SetLook(l Look) { look = l }

// Current returns the look widgets follow: Cupertino on Apple's systems
// unless SetLook said otherwise, Material elsewhere.
func Current() Look {
	if look != Automatic {
		return look
	}
	switch runtime.GOOS {
	case "ios", "darwin":
		return Cupertino
	}
	return Material
}

// overlayRadius is the corner of what comes up from the bottom of the
// screen.
func overlayRadius() float32 {
	if Current() == Cupertino {
		return 14
	}
	return 28
}

// scrim is the color that dims what is under a sheet or a drawer.
func scrim(fraction float32) style.Color {
	return style.RGBA(0, 0, 0, 0.4*max(0, min(fraction, 1)))
}

// settle is how what a finger let go of settles where it rests.
var settle *ui.Transition

func settleTransition() *ui.Transition {
	if settle == nil {
		settle = &ui.Transition{Animation: ui.Snappy, Pose: true, Colors: true}
	}
	return settle
}

// drag follows a finger, or the pointer, along one axis of an element from
// its press to its release: at is how far it went from where the element
// rests, which the element's style adds to its Pose, and release tells
// where it went and how fast, for the element to choose where it rests.
type drag struct {
	c        *ui.Context
	axis     style.Axis
	at       *ui.Signal[float32]
	dragging *ui.Signal[bool]
	// bounds returns how far it goes each way from where it rests, past
	// which it follows less and less far.
	bounds  func() (lo, hi float32)
	release func(pos, velocity float32)
	start   float32
	lo, hi  float32
	// moved says the last press moved past a tap's slop: its release is no
	// click.
	moved   bool
	from    float32
	samples [4]sample
	n       int
	// wheelAt is how far a touchpad's scroll moved it, as wheel follows
	// it; wheelGen counts its events, for the pause that ends it;
	// coastUntil is until when the coasting after it is still its own.
	wheelAt    float32
	wheelGen   int
	coastUntil time.Time
}

// phasesTold says the platform tells when fingers touch a touchpad and
// lift (ScrollEvent.Phase), so no pause ends a swipe.
var phasesTold bool

// passedAt is when a touchpad's scroll last went on to the list rather
// than to a row: a list scrolling down keeps it, even where it turns
// sideways for a moment over another row.
var passedAt time.Time

// passedGesture says the fingers on the touchpad now went to the list
// first: where the platform tells when they touch (phasesTold), their
// scroll stays the list's until they lift.
var passedGesture bool

// wheelEnd is how long a touchpad's scroll pauses before a row takes its
// fingers as gone, where the platform does not say they lifted.
const wheelEnd = 120 * time.Millisecond

// wheel follows two fingers on a touchpad along the axis, as a finger on
// a screen, for a row that a Mac's trackpad swipes: it takes a scroll
// that starts sideways, follows it 1:1, and lets go as the fingers lift,
// at their speed. A scroll that starts down the list is the list's.
func (d *drag) wheel(ev ui.ScrollEvent) bool {
	now := d.c.Now()
	if !ev.Precise {
		return false
	}
	along, across := -ev.DX, -ev.DY
	if d.axis != style.Horizontal {
		along, across = across, along
	}
	touched := ev.Phase == ui.ScrollBegan
	lifted := ev.Phase == ui.ScrollEnded || ev.Phase == ui.ScrollCanceled
	if ev.Phase != ui.ScrollNoPhase {
		phasesTold = true
	}
	if touched {
		passedGesture = false
	}
	switch {
	case lifted:
		if d.dragging.Peek() {
			d.letGo(now)
			return true
		}
		return false
	case ev.Momentum:
		if d.dragging.Peek() {
			// The fingers lifted with a throw, unsaid: let go at their
			// speed.
			d.letGo(now)
		}
		if now.Before(d.coastUntil) {
			// The throw after a swipe is the swipe's, not the list's.
			d.coastUntil = now.Add(wheelEnd)
			return true
		}
		return false
	}
	if !d.dragging.Peek() {
		if along == 0 && across == 0 {
			return false
		}
		listing := passedGesture
		if !phasesTold {
			listing = now.Sub(passedAt) < 200*time.Millisecond
		}
		if listing || abs(along) <= abs(across)*1.5 {
			passedAt, passedGesture = now, true
			return false
		}
		d.wheelAt = d.at.Peek()
		d.start, d.from, d.moved = 0, 0, true
		d.lo, d.hi = float32(math.Inf(-1)), float32(math.Inf(1))
		if d.bounds != nil {
			d.lo, d.hi = d.bounds()
		}
		d.n = 0
		d.sample(now, d.wheelAt)
		d.dragging.Set(true)
	}
	d.wheelAt += along
	d.sample(now, d.wheelAt)
	d.at.Set(band(d.wheelAt, d.lo, d.hi))
	if !phasesTold {
		// No word of the fingers lifting comes on this platform: a pause
		// is the lift.
		d.wheelGen++
		gen := d.wheelGen
		d.c.After(wheelEnd, func() {
			if gen == d.wheelGen && d.dragging.Peek() {
				d.letGo(d.samples[0].t)
			}
		})
	}
	return true
}

// letGo ends a touchpad's swipe as fingers lift, at their speed then.
func (d *drag) letGo(now time.Time) {
	pos := d.at.Peek()
	vel := d.velocity(now)
	d.dragging.Set(false)
	d.coastUntil = d.c.Now().Add(wheelEnd)
	if d.release != nil {
		d.release(pos, vel)
	}
	d.at.Set(0)
}

type sample struct {
	t time.Time
	v float32
}

func newDrag(c *ui.Context, axis style.Axis) *drag {
	return &drag{c: c, axis: axis, at: ui.NewSignal[float32](0), dragging: ui.NewSignal(false)}
}

// on has el follow the finger.
func (d *drag) on(el ui.Element) ui.Element {
	return el.DragAxis(d.axis).OnPointer(d.pointer)
}

// transition is the element's: none while it follows the finger, which it
// does at once, and a spring to where it rests.
func (d *drag) transition() *ui.Transition {
	if d.dragging.Get() {
		return nil
	}
	return settleTransition()
}

func (d *drag) along(p ui.Point) float32 {
	if d.axis == style.Horizontal {
		return p.X
	}
	return p.Y
}

func (d *drag) pointer(ev ui.PointerEvent) {
	v := d.along(ev.Window)
	now := d.c.Now()
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		d.start = v - d.at.Peek()
		d.from, d.moved = v, false
		d.lo, d.hi = float32(math.Inf(-1)), float32(math.Inf(1))
		if d.bounds != nil {
			d.lo, d.hi = d.bounds()
		}
		d.n = 0
		d.sample(now, v)
		d.dragging.Set(true)
	case ui.PointerMove:
		if !d.dragging.Peek() {
			return
		}
		d.sample(now, v)
		if abs(v-d.from) > 8 {
			d.moved = true
		}
		d.at.Set(band(v-d.start, d.lo, d.hi))
	case ui.PointerRelease, ui.PointerCancel:
		if !d.dragging.Peek() {
			return
		}
		d.sample(now, v)
		pos := d.at.Peek()
		vel := float32(0)
		if ev.Kind == ui.PointerRelease {
			vel = d.velocity(now)
		}
		d.dragging.Set(false)
		if d.release != nil {
			d.release(pos, vel)
		}
		d.at.Set(0)
	}
}

// stop lets go of what the finger holds, where it rests: as the app closes
// it, whose element goes before the finger lifts and hears no release.
func (d *drag) stop() {
	d.dragging.Set(false)
	d.at.Set(0)
}

func (d *drag) sample(t time.Time, v float32) {
	copy(d.samples[1:], d.samples[:len(d.samples)-1])
	d.samples[0] = sample{t, v}
	d.n = min(d.n+1, len(d.samples))
}

// velocity is how fast the finger went over its last tenth of a second,
// in DIPs a second.
func (d *drag) velocity(now time.Time) float32 {
	last := d.samples[0]
	first := last
	for i := 1; i < d.n; i++ {
		if now.Sub(d.samples[i].t) > 100*time.Millisecond {
			break
		}
		first = d.samples[i]
	}
	dt := float32(last.t.Sub(first.t).Seconds())
	if dt <= 0 {
		return 0
	}
	return (last.v - first.v) / dt
}

// throw is how far a throw at velocity takes what a finger let go of,
// past where it is: as far as it goes slowing down as a scroll view's.
func throw(velocity float32) float32 { return velocity * 0.15 }

// band keeps v within lo and hi, past which it goes a third as far.
func band(v, lo, hi float32) float32 {
	switch {
	case v < lo:
		return lo + (v-lo)/3
	case v > hi:
		return hi + (v-hi)/3
	}
	return v
}

// nearest returns the index of the value of points nearest v.
func nearest(v float32, points []float32) int {
	best := 0
	for i, p := range points {
		if abs(p-v) < abs(points[best]-v) {
			best = i
		}
	}
	return best
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// pressStyle is the look of a press: Cupertino's highlight. Material's is
// its ink (Ink), and no attribute.
func pressStyle() style.Attr {
	if Current() == Material {
		return style.Attr{}
	}
	return style.Pressed(style.Background(style.Palette.SurfacePressed))
}

// insideRing is the offset of the focus ring of what reaches the edges of
// the window, or of a box that clips it: inside its own edge.
const insideRing = -2

// press gives a row or a button the look of a press of the current look.
func press(el ui.Element) ui.Element {
	if Current() == Material {
		return Ink(el)
	}
	return el
}
