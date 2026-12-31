// Side makes the picture at the left side of the installer from side.png, once for each scaling of Windows. The
// installer can only show .bmp files, and Windows would make a small one larger in an ugly way.
// Usage: go run ./build/windows/side build/windows/side.png <folder>
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"os"
	"path/filepath"
)

// Width and height at 100%, the same as in installer.nsi.
const width, height = 250, 440

// scales are in percent, the same as in installer.nsi.
var scales = []int{100, 125, 150, 175, 200, 250, 300}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "give the picture and a folder")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(picture, folder string) error {
	f, err := os.Open(picture)
	if err != nil {
		return err
	}
	defer f.Close()
	large, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	for _, scale := range scales {
		data := bmp(smaller(large, width*scale/100, height*scale/100))
		if err := os.WriteFile(filepath.Join(folder, fmt.Sprintf("side-%d.bmp", scale)), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// smaller mixes all points of the large picture that are under one point of the small one.
func smaller(from image.Image, w, h int) *image.RGBA {
	to, size := image.NewRGBA(image.Rect(0, 0, w, h)), from.Bounds()
	// mix gives the points from a to b, and how much of each is in between.
	mix := func(at, of, all int, each func(n int, part float64)) {
		a, b := float64(at)*float64(all)/float64(of), float64(at+1)*float64(all)/float64(of)
		for n := int(a); n < all && float64(n) < b; n++ {
			each(n, min(b, float64(n+1))-max(a, float64(n)))
		}
	}
	for y := range h {
		for x := range w {
			var sum [3]float64
			var parts float64
			mix(y, h, size.Dy(), func(fy int, py float64) {
				mix(x, w, size.Dx(), func(fx int, px float64) {
					r, g, b, _ := from.At(size.Min.X+fx, size.Min.Y+fy).RGBA()
					for n, c := range []uint32{r, g, b} {
						sum[n] += float64(c>>8) * px * py
					}
					parts += px * py
				})
			})
			to.SetRGBA(x, y, color.RGBA{uint8(sum[0]/parts + .5), uint8(sum[1]/parts + .5), uint8(sum[2]/parts + .5), 255})
		}
	}
	return to
}

// bmp writes a picture with 24 bits per point. Its lines go from the bottom to the top, and end at a multiple of 4.
func bmp(p *image.RGBA) []byte {
	w, h := p.Rect.Dx(), p.Rect.Dy()
	line := (w*3 + 3) / 4 * 4
	const head = 54
	var out bytes.Buffer
	out.WriteString("BM")
	for _, v := range []any{uint32(head + line*h), uint32(0), uint32(head), uint32(40), int32(w), int32(h), uint16(1), uint16(24), uint32(0), uint32(line * h), int32(2835), int32(2835), uint32(0), uint32(0)} {
		binary.Write(&out, binary.LittleEndian, v)
	}
	for y := h - 1; y >= 0; y-- {
		for x := range w {
			c := p.RGBAAt(x, y)
			out.Write([]byte{c.B, c.G, c.R})
		}
		out.Write(make([]byte, line-w*3))
	}
	return out.Bytes()
}
