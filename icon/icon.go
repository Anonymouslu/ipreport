package icon

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

// PNG returns a 32x32 network-style icon as PNG bytes.
func PNG() []byte {
	const size = 32
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Transparent background
	draw.Draw(img, img.Bounds(), &image.Uniform{color.Transparent}, image.Point{}, draw.Src)

	blue := color.RGBA{66, 133, 244, 255}
	dark := color.RGBA{30, 80, 180, 255}
	white := color.RGBA{255, 255, 255, 255}

	// Globe circle
	drawCircle(img, size/2, size/2, 13, blue)
	drawCircleOutline(img, size/2, size/2, 13, dark)

	// Horizontal lines (latitude)
	drawHLine(img, 9, 23, 11, white)
	drawHLine(img, 9, 23, 16, white)
	drawHLine(img, 9, 23, 21, white)

	// Vertical arc (longitude)
	drawVLine(img, 13, 10, 22, white)
	drawVLine(img, 19, 10, 22, white)

	// Arrow pointing up-right (IP going out)
	arrowColor := color.RGBA{255, 255, 255, 255}
	// Arrow from center-right going to top-right
	drawLine(img, 20, 20, 28, 12, arrowColor)
	drawLine(img, 22, 14, 28, 12, arrowColor) // arrowhead top
	drawLine(img, 24, 18, 28, 12, arrowColor) // arrowhead bottom

	// Small arc lines on sides
	drawArcTop(img, 10, 12, 10, white)

	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func drawCircle(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				img.Set(cx+x, cy+y, c)
			}
		}
	}
}

func drawCircleOutline(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			d2 := x*x + y*y
			if d2 <= r*r && d2 >= (r-1)*(r-1) {
				img.Set(cx+x, cy+y, c)
			}
		}
	}
}

func drawHLine(img *image.RGBA, x1, x2, y int, c color.RGBA) {
	for x := x1; x <= x2; x++ {
		img.Set(x, y, c)
	}
}

func drawVLine(img *image.RGBA, x, y1, y2 int, c color.RGBA) {
	for y := y1; y <= y2; y++ {
		img.Set(x, y, c)
	}
}

func drawLine(img *image.RGBA, x1, y1, x2, y2 int, c color.RGBA) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx, sy := 1, 1
	if x1 > x2 {
		sx = -1
	}
	if y1 > y2 {
		sy = -1
	}
	err := dx - dy
	for {
		img.Set(x1, y1, c)
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

func drawArcTop(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for x := -r; x <= r; x++ {
		y := -intSqrt(r*r - x*x)
		img.Set(cx+x, cy+y, c)
		img.Set(cx+x, cy+y+1, c)
	}
}

func intSqrt(n int) int {
	if n < 0 {
		return 0
	}
	x := n
	y := (x + 1) / 2
	for y < x {
		x = y
		y = (x + n/x) / 2
	}
	return x
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
