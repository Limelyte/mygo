package ui

import (
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// TextWarmup is text WarmText readies ahead of the windows that show it.
type TextWarmup struct {
	// Font is the font the text is drawn in: Family "" is the system's
	// user interface font, as a theme's Font "" is.
	Font Font
	// LetterSpacing is the text's letter spacing in DIPs, as
	// style.LetterSpacing sets it: Core Text shapes spaced text in a font
	// of its own.
	LetterSpacing float32
	// Colors are the colors it is drawn in, as they show (a theme's
	// colors, not palette roles): on macOS, Core Text's font smoothing
	// draws light text bolder than dark, so each takes glyphs of its own.
	// None readies it for dark text.
	Colors []style.Color
	// Texts are strings windows show in the font: their labels as they
	// are, and samples of what their documents hold. Each is shaped as
	// one line, which teaches the font's shaping what the windows' labels
	// shape alike, and the glyphs of its characters are readied.
	Texts []string
	// Pairs are sets of characters the documents' text puts side by side
	// in the font, as the capitals, digits and marks of names and
	// numbers: every pair of characters of a set is shaped (n² for n
	// characters), so that a short line of them needs no shaping of its
	// own. Their glyphs come from Texts.
	Pairs []string
}

// WarmText readies text that windows are about to show, on the caller's
// goroutine, as an app opening a document readies the text of the window
// that shows it while it reads the document: then the window's first
// frame neither finds the fonts nor rasterizes the glyphs of that text,
// which on a cold text system can hold the main thread for most of the
// frame. For each TextWarmup, it finds its font, shapes its texts and
// rasterizes their glyphs, at scale pixels per DIP (that of the screen
// the windows show on, mygo's Display.ScaleFactor; 0 for 1), for each of
// its colors, at every position within a pixel glyphs are drawn at. The
// glyphs look the same as those the frame would have rasterized, by the
// same calls; they wait outside the glyph atlases until a frame draws
// them, as the atlases change on the main thread alone.
//
// It readies the text system the app's windows share, not a Tester's own
// (TesterOptions.SharedText draws a Tester in the shared one). Windows
// drawing meanwhile wait for one font, text or glyph at most. It returns
// how many glyphs it readied, once all is ready, or once stop, if not nil,
// reports true. Glyphs no frame drew a few seconds of frames after go.
//
//	go ui.WarmText([]ui.TextWarmup{{Font: ui.Font{Size: 13}, Colors: []style.Color{theme.Text}, Texts: labels}}, 2, nil)
func WarmText(texts []TextWarmup, scale float32, stop func() bool) int {
	return text.Shared().Warm(warmings(texts), scale, stop)
}

// warmings returns what the text system readies for texts.
func warmings(texts []TextWarmup) []text.Warming {
	out := make([]text.Warming, 0, len(texts))
	for _, t := range texts {
		w := text.Warming{Style: t.Font.style(), Texts: t.Texts, Pairs: t.Pairs}
		w.Style.LetterSpacing = t.LetterSpacing
		switch {
		case t.Font.Thicken:
			w.Shades = []text.Shade{text.Thick}
		case t.Font.Antialiased:
			w.Shades = []text.Shade{text.Flat}
		default:
			for _, c := range t.Colors {
				w.Shades = append(w.Shades, text.ShadeOf(c.R, c.G, c.B))
			}
		}
		out = append(out, w)
	}
	return out
}
