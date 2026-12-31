package main

import (
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

func TestSmaller(t *testing.T) {
	from := image.NewRGBA(image.Rect(0, 0, 3, 3))
	for y := range 3 {
		from.SetRGBA(0, y, color.RGBA{255, 255, 255, 255})
	}
	to := smaller(from, 2, 2)
	if got := to.RGBAAt(0, 0); got.R != 170 || got.A != 255 {
		t.Errorf("left: %v", got)
	}
	if got := to.RGBAAt(1, 1); got.R != 0 {
		t.Errorf("right: %v", got)
	}
}

func TestBMP(t *testing.T) {
	p := image.NewRGBA(image.Rect(0, 0, 3, 2))
	p.SetRGBA(0, 1, color.RGBA{1, 2, 3, 255})
	data := bmp(p)
	if len(data) != 54+2*12 || int(binary.LittleEndian.Uint32(data[2:])) != len(data) || string(data[:2]) != "BM" {
		t.Fatalf("%d bytes", len(data))
	}
	if data[54] != 3 || data[55] != 2 || data[56] != 1 { // the last line comes first, and blue too
		t.Errorf("got %v", data[54:58])
	}
}
