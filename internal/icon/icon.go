package icon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

func Enabled() []byte  { return render(color.RGBA{R: 240, G: 180, B: 48, A: 255}, false, false) }
func Playing() []byte  { return render(color.RGBA{R: 80, G: 210, B: 140, A: 255}, false, true) }
func Disabled() []byte { return render(color.RGBA{R: 140, G: 140, B: 145, A: 255}, true, false) }

func render(ink color.RGBA, slash, bars bool) []byte {
	const size = 32
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Note head
	fillEllipse(img, 12, 23, 7, 5, ink)
	// Stem
	fillRect(img, 18, 6, 3, 18, ink)
	// Flag
	fillRect(img, 21, 6, 6, 3, ink)
	fillRect(img, 24, 9, 3, 5, ink)

	if bars {
		bar := color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: 220}
		fillRect(img, 27, 18, 2, 8, bar)
		fillRect(img, 30, 14, 2, 12, bar)
	}

	if slash {
		red := color.RGBA{R: 220, G: 70, B: 70, A: 255}
		strokeLine(img, 6, 6, 26, 26, 3, red)
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			set(img, xx, yy, c)
		}
	}
}

func fillEllipse(img *image.RGBA, cx, cy, rx, ry int, c color.RGBA) {
	for y := cy - ry; y <= cy+ry; y++ {
		for x := cx - rx; x <= cx+rx; x++ {
			dx := float64(x-cx) / float64(rx)
			dy := float64(y-cy) / float64(ry)
			if dx*dx+dy*dy <= 1 {
				set(img, x, y, c)
			}
		}
	}
}

func strokeLine(img *image.RGBA, x0, y0, x1, y1, width int, c color.RGBA) {
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	x, y := x0, y0
	for {
		for i := -width / 2; i <= width/2; i++ {
			for j := -width / 2; j <= width/2; j++ {
				set(img, x+i, y+j, c)
			}
		}
		if x == x1 && y == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x += sx
		}
		if e2 <= dx {
			err += dx
			y += sy
		}
	}
}

func set(img *image.RGBA, x, y int, c color.RGBA) {
	if !image.Pt(x, y).In(img.Bounds()) {
		return
	}
	img.SetRGBA(x, y, c)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
