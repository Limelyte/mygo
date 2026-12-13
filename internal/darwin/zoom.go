//go:build darwin && !ios

package darwin

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/internal/platform"
)

// A window grows out of a rectangle as it shows, and shrinks into one as
// it closes, as Mail's reply does out of its Reply button. A picture of
// the window's content plays it, in a borderless window of its own over
// the real one, its layer moved by Core Animation, which runs in the
// window server: the motion keeps the display's rate however busy the app
// is, and the content is never laid out at any size but its own.

// The spring the window grows with: nearly critically damped, settling in
// about a third of a second.
const (
	zoomStiffness = 260
	zoomDamping   = 30
	// zoomOutTime is how long it takes to shrink away.
	zoomOutTime = 0.26
	// zoomMargin is the room around the picture for its shadow.
	zoomMargin = 48
)

// zoomImage is a CGImage of the pixels, owned by an autoreleased image rep.
func zoomImage(width, height int, rgba []byte) id {
	rep := send(class("NSBitmapImageRep"), "alloc")
	rep = send(rep, "initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:colorSpaceName:bytesPerRow:bitsPerPixel:",
		0, uintptr(width), uintptr(height), 8, 4, 1, 0, uintptr(nsString("NSDeviceRGBColorSpace")), uintptr(4*width), 32)
	if rep == 0 {
		return 0
	}
	autorelease(rep)
	p := send(rep, "bitmapData")
	if p == 0 || len(rgba) < 4*width*height {
		return 0
	}
	copy(unsafe.Slice(*(**byte)(unsafe.Pointer(&p)), 4*width*height), rgba)
	if srgb := send(class("NSColorSpace"), "sRGBColorSpace"); srgb != 0 {
		if tagged := send(rep, "bitmapImageRepByRetaggingWithColorSpace:", uintptr(srgb)); tagged != 0 {
			rep = tagged
		}
	}
	return send(rep, "CGImage")
}

// zoomGhost is the window the picture plays in, over frame (Mac screen
// coordinates) with room for its shadow, and the layer that moves: a
// shadow with the picture in it, at frame.
type zoomGhost struct {
	win, card id
	frame     NSRect // the picture's, on the screen
}

func (w *window) newZoomGhost(frame NSRect, img id) *zoomGhost {
	outer := NSRect{Origin: NSPoint{X: frame.Origin.X - zoomMargin, Y: frame.Origin.Y - zoomMargin},
		Size: NSSize{Width: frame.Size.Width + 2*zoomMargin, Height: frame.Size.Height + 2*zoomMargin}}
	g := &zoomGhost{frame: frame}
	g.win = msgInitWindow(send(class("NSWindow"), "alloc"), sel("initWithContentRect:styleMask:backing:defer:"),
		outer, 0, nsBackingStoreBuffered, false)
	send(g.win, "setReleasedWhenClosed:", 0)
	send(g.win, "setOpaque:", 0)
	send(g.win, "setBackgroundColor:", uintptr(send(class("NSColor"), "clearColor")))
	send(g.win, "setHasShadow:", 0)
	send(g.win, "setIgnoresMouseEvents:", 1)
	send(g.win, "setAnimationBehavior:", 2) // NSWindowAnimationBehaviorNone
	send(g.win, "setLevel:", uintptr(send(w.win, "level")))
	view := send(g.win, "contentView")
	send(view, "setWantsLayer:", 1)
	root := send(view, "layer")
	radius := w.CornerRadius()
	scale := msgFloat(w.win, sel("backingScaleFactor"))
	bounds := NSRect{Size: frame.Size}

	// The card carries the window's shadow, as a path, which Core
	// Animation draws without reading the picture's pixels each frame.
	g.card = autorelease(send(send(class("CALayer"), "alloc"), "init"))
	msgSetRect(g.card, sel("setFrame:"), NSRect{Origin: NSPoint{X: zoomMargin, Y: zoomMargin}, Size: frame.Size})
	if path := cgPathCreateWithRoundedRect(bounds, radius, radius, 0); path != 0 {
		send(g.card, "setShadowPath:", path)
		cfRelease(path)
	}
	msgSetFloat(g.card, sel("setShadowOpacity:"), 0.32)
	msgSetFloat(g.card, sel("setShadowRadius:"), 18)
	msgSetSize(g.card, sel("setShadowOffset:"), NSSize{Height: -10})

	pic := autorelease(send(send(class("CALayer"), "alloc"), "init"))
	msgSetRect(pic, sel("setFrame:"), bounds)
	send(pic, "setContents:", uintptr(img))
	send(pic, "setContentsGravity:", uintptr(nsString("resize")))
	msgSetFloat(pic, sel("setContentsScale:"), scale)
	msgSetFloat(pic, sel("setCornerRadius:"), radius)
	send(pic, "setMasksToBounds:", 1)
	send(g.card, "addSublayer:", uintptr(pic))
	send(root, "addSublayer:", uintptr(g.card))
	return g
}

// toward returns the scale and the offset of the card's center that put
// it over r (Mac screen coordinates): the scale keeps its shape, as big as
// r's larger side.
func (g *zoomGhost) toward(r NSRect) (scale, dx, dy float64) {
	scale = max(r.Size.Width/g.frame.Size.Width, r.Size.Height/g.frame.Size.Height)
	scale = min(max(scale, 0.04), 1)
	dx = (r.Origin.X + r.Size.Width/2) - (g.frame.Origin.X + g.frame.Size.Width/2)
	dy = (r.Origin.Y + r.Size.Height/2) - (g.frame.Origin.Y + g.frame.Size.Height/2)
	return
}

func (g *zoomGhost) close() {
	send(g.win, "orderOut:", 0)
	send(g.win, "close")
	release(g.win)
}

// animate adds an animation of key to the card, from from to the value
// the card holds now: a spring, or a curve of duration when it is not 0.
func (g *zoomGhost) animate(key string, from, duration float64, curve string) {
	var a id
	if duration == 0 {
		a = send(class("CASpringAnimation"), "animationWithKeyPath:", uintptr(nsString(key)))
		msgSetFloat(a, sel("setMass:"), 1)
		msgSetFloat(a, sel("setStiffness:"), zoomStiffness)
		msgSetFloat(a, sel("setDamping:"), zoomDamping)
		msgSetFloat(a, sel("setDuration:"), msgFloat(a, sel("settlingDuration")))
	} else {
		a = send(class("CABasicAnimation"), "animationWithKeyPath:", uintptr(nsString(key)))
		msgSetFloat(a, sel("setDuration:"), duration)
		send(a, "setTimingFunction:", uintptr(send(class("CAMediaTimingFunction"), "functionWithName:", uintptr(nsString(curve)))))
	}
	send(a, "setFromValue:", uintptr(msgFloatID(class("NSNumber"), sel("numberWithDouble:"), from)))
	send(g.card, "addAnimation:forKey:", uintptr(a), uintptr(nsString(key)))
}

// setNow sets key on the card at once, with no animation of its own.
func (g *zoomGhost) setNow(key string, v float64) {
	send(g.card, "setValue:forKeyPath:", uintptr(msgFloatID(class("NSNumber"), sel("numberWithDouble:"), v)), uintptr(nsString(key)))
}

// reduceMotion reports the Reduce Motion setting.
func reduceMotion() bool {
	return sendBool(send(class("NSWorkspace"), "sharedWorkspace"), "accessibilityDisplayShouldReduceMotion")
}

// ZoomIn implements platform.Zoomer.
func (w *window) ZoomIn(from platform.Rect, width, height int, rgba []byte, show func()) bool {
	if w.closed || w.win == 0 || reduceMotion() {
		return false
	}
	played := false
	withPool(func() {
		img := zoomImage(width, height, rgba)
		if img == 0 {
			return
		}
		frame := rectToMac(w.ContentBounds())
		g := w.newZoomGhost(frame, img)
		scale, dx, dy := g.toward(rectToMac(from))
		cx, cy := zoomMargin+frame.Size.Width/2, zoomMargin+frame.Size.Height/2

		// The window shows itself with no animation of AppKit's.
		send(w.win, "setAnimationBehavior:", 2) // NSWindowAnimationBehaviorNone
		send(class("CATransaction"), "begin")
		send(class("CATransaction"), "setDisableActions:", 1)
		blk := newBlock(func(_ objc.Block) {
			w.b.runOnMain(func() {
				show()
				// The window is in front now, the same as the picture,
				// which goes a moment later, once the window drew.
				w.b.runOnMain(func() { g.close() })
			})
		})
		send(class("CATransaction"), "setCompletionBlock:", uintptr(blk))
		g.animate("transform.scale", scale, 0, "")
		g.animate("position.x", cx+dx, 0, "")
		g.animate("position.y", cy+dy, 0, "")
		g.animate("opacity", 0, 0.14, "easeOut")
		send(class("CATransaction"), "commit")
		blk.Release()
		send(g.win, "orderFront:", 0)
		played = true
	})
	return played
}

// ZoomOut implements platform.Zoomer.
func (w *window) ZoomOut(to platform.Rect, width, height int, rgba []byte) func(bool) {
	if w.closed || w.win == 0 || reduceMotion() || !sendBool(w.win, "isVisible") {
		return nil
	}
	var g *zoomGhost
	withPool(func() {
		img := zoomImage(width, height, rgba)
		if img == 0 {
			return
		}
		g = w.newZoomGhost(rectToMac(w.ContentBounds()), img)
		send(g.win, "orderWindow:relativeTo:", 1, uintptr(sendInt(w.win, "windowNumber"))) // NSWindowAbove
		send(w.win, "setAnimationBehavior:", 2)                                            // closes at once, the picture over it
	})
	if g == nil {
		return nil
	}
	target := rectToMac(to)
	return func(closed bool) {
		if !closed {
			g.close()
			return
		}
		withPool(func() {
			scale, dx, dy := g.toward(target)
			cx, cy := zoomMargin+g.frame.Size.Width/2, zoomMargin+g.frame.Size.Height/2
			send(class("CATransaction"), "begin")
			send(class("CATransaction"), "setDisableActions:", 1)
			blk := newBlock(func(_ objc.Block) { w.b.runOnMain(g.close) })
			send(class("CATransaction"), "setCompletionBlock:", uintptr(blk))
			// The card holds where it ends; each animation runs from
			// where it is now.
			g.setNow("transform.scale", scale)
			g.setNow("position.x", cx+dx)
			g.setNow("position.y", cy+dy)
			g.setNow("opacity", 0)
			g.animate("transform.scale", 1, zoomOutTime, "easeIn")
			g.animate("position.x", cx, zoomOutTime, "easeIn")
			g.animate("position.y", cy, zoomOutTime, "easeIn")
			g.animate("opacity", 1, zoomOutTime, "easeIn")
			send(class("CATransaction"), "commit")
			blk.Release()
		})
	}
}
