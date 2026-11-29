// Package render draws the closed-position PnL card sent to Telegram.
package render

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	cardWidth  = 800
	cardHeight = 450

	cardInset = 24
	leftPad   = 56
)

// Solid palette only: the card is read at phone size, so contrast beats decoration.
var (
	background = color.RGBA{13, 15, 18, 255}
	panel      = color.RGBA{22, 26, 33, 255}
	border     = color.RGBA{42, 48, 56, 255}
	primary    = color.RGBA{242, 244, 247, 255}
	secondary  = color.RGBA{138, 148, 166, 255}
	profit     = color.RGBA{46, 158, 107, 255}
	loss       = color.RGBA{192, 71, 90, 255}
)

// PnLData is everything the card shows. USD values are wallet-net marks using
// observed conversions; nil is unavailable. PnLPct is the return on SOL cost.
type PnLData struct {
	Token     string
	Mint      string
	EntryUSD  *float64
	ExitUSD   *float64
	PnLPct    *float64
	NetSOL    float64
	Hold      time.Duration
	ClosedAt  time.Time
	Simulated bool
}

type faceKey struct {
	size float64
	bold bool
	mono bool
}

// PnLCard returns a PNG encoding of the card. It uses the Go font family
// embedded in golang.org/x/image, so a deployment needs no font assets.
func PnLCard(d PnLData) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, cardWidth, cardHeight))
	r, err := newRenderer(img)
	if err != nil {
		return nil, err
	}
	accent := loss
	if d.NetSOL >= 0 {
		accent = profit
	}

	draw.Draw(img, img.Bounds(), &image.Uniform{background}, image.Point{}, draw.Src)
	panelRect := image.Rect(cardInset, cardInset, cardWidth-cardInset, cardHeight-cardInset)
	draw.Draw(img, panelRect, &image.Uniform{panel}, image.Point{}, draw.Src)
	stroke(img, panelRect, border)

	title := "NERAU"
	if d.Simulated {
		title += " | SIMULATED"
	}
	r.text(leftPad, 78, title, 20, true, false, secondary)
	r.text(leftPad, 134, "$"+d.Token, 42, true, false, primary)
	r.text(leftPad, 164, shortMint(d.Mint), 15, false, true, secondary)

	pct := "N/A"
	if d.PnLPct != nil && !math.IsNaN(*d.PnLPct) && !math.IsInf(*d.PnLPct, 0) {
		pct = fmt.Sprintf("%+.2f%%", *d.PnLPct)
	}
	r.text(leftPad, 252, pct, 72, true, false, accent)

	columns := []struct {
		x     float64
		label string
		value string
		color color.RGBA
	}{
		{leftPad, "NET ENTRY USD", price(d.EntryUSD), primary},
		{246, "NET EXIT USD", price(d.ExitUSD), primary},
		{436, "NET SOL", fmt.Sprintf("%+.4f SOL", d.NetSOL), accent},
		{626, "HOLD", d.Hold.Truncate(time.Second).String(), primary},
	}
	for _, c := range columns {
		r.text(c.x, 306, c.label, 13, false, true, secondary)
		r.text(c.x, 336, c.value, 20, true, true, c.color)
	}

	stroke(img, image.Rect(leftPad, 360, cardWidth-leftPad, 361), border)
	r.text(leftPad, 398, "Return on SOL cost", 14, false, false, secondary)
	stamp := d.ClosedAt.UTC().Format("2006-01-02 15:04 MST")
	r.textRight(cardWidth-leftPad, 398, stamp, 14, false, true, secondary)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode pnl card: %w", err)
	}
	return buf.Bytes(), nil
}

func stroke(img *image.RGBA, rect image.Rectangle, c color.Color) {
	draw.Draw(img, image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+1), &image.Uniform{c}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(rect.Min.X, rect.Max.Y-1, rect.Max.X, rect.Max.Y), &image.Uniform{c}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(rect.Min.X, rect.Min.Y, rect.Min.X+1, rect.Max.Y), &image.Uniform{c}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(rect.Max.X-1, rect.Min.Y, rect.Max.X, rect.Max.Y), &image.Uniform{c}, image.Point{}, draw.Src)
}

type renderer struct {
	img   *image.RGBA
	faces map[faceKey]font.Face
}

func newRenderer(img *image.RGBA) (*renderer, error) {
	sources := map[faceKey][]byte{
		{bold: true, mono: false}:  gobold.TTF,
		{bold: false, mono: false}: goregular.TTF,
		{bold: true, mono: true}:   gomonobold.TTF,
		{bold: false, mono: true}:  gomono.TTF,
	}
	needed := []faceKey{
		{size: 13, mono: true},
		{size: 14},
		{size: 14, mono: true},
		{size: 15, mono: true},
		{size: 20, bold: true},
		{size: 20, bold: true, mono: true},
		{size: 42, bold: true},
		{size: 72, bold: true},
	}
	parsed := make(map[faceKey]*opentype.Font, len(sources))
	for key, data := range sources {
		f, err := opentype.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("parse embedded font: %w", err)
		}
		parsed[faceKey{bold: key.bold, mono: key.mono}] = f
	}
	r := &renderer{img: img, faces: make(map[faceKey]font.Face, len(needed))}
	for _, key := range needed {
		face, err := opentype.NewFace(parsed[faceKey{bold: key.bold, mono: key.mono}], &opentype.FaceOptions{
			Size: key.size, DPI: 72, Hinting: font.HintingFull,
		})
		if err != nil {
			return nil, fmt.Errorf("build font face: %w", err)
		}
		r.faces[key] = face
	}
	return r, nil
}

func (r *renderer) text(x, y float64, s string, size float64, bold, mono bool, c color.Color) {
	d := &font.Drawer{
		Dst:  r.img,
		Src:  image.NewUniform(c),
		Face: r.faces[faceKey{size: size, bold: bold, mono: mono}],
		Dot:  fixed.Point26_6{X: fixed.I(int(x)), Y: fixed.I(int(y))},
	}
	d.DrawString(s)
}

func (r *renderer) textRight(right, y float64, s string, size float64, bold, mono bool, c color.Color) {
	w := font.MeasureString(r.faces[faceKey{size: size, bold: bold, mono: mono}], s)
	r.text(right-float64(w.Ceil()), y, s, size, bold, mono, c)
}

func price(v *float64) string {
	if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) {
		return "N/A"
	}
	if *v != 0 && math.Abs(*v) < 0.001 {
		return fmt.Sprintf("$%.8f", *v)
	}
	return fmt.Sprintf("$%.6f", *v)
}

func shortMint(mint string) string {
	if len(mint) <= 16 {
		return mint
	}
	return mint[:6] + "..." + mint[len(mint)-6:]
}
