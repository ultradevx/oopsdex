package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// The picture of a page is what Discord, X or LinkedIn show when somebody shares its link. It has
// the same size and look as static/preview.png.
const (
	shareWidth  = 1200
	shareHeight = 630
	shareLeft   = 440 // where the text starts, next to Oopsie
	shareRight  = 1140
)

// letters has every letter that a picture can have, drawn once by letters/make.html. Go can't read
// our fonts without another package.
//
//go:embed letters/letters.png letters/letters.json letters/oopsie.png
var letterFiles embed.FS

// typeface is a font in one size and weight.
type typeface struct {
	Size    float64
	Up      int     // from the top of the letters to the line that they stand on
	Height  int     // of a letter in the picture, with the space around it
	Space   float64 // how wide " " is
	Letters map[string][5]float64
	tight   float64            // how much closer the letters stand, like letter-spacing in CSS
	pairs   map[string]float64 // letters that stand closer together, like "AV", in thousandths of Size
}

// artist draws the pictures of all entries.
type artist struct {
	atlas    image.Image // all letters, white on black
	oopsie   image.Image
	styles   map[string]*typeface
	palette  color.Palette
	nearest  map[color.RGBA]uint8
	template *image.Paletted // what is the same in all pictures
}

var (
	dark   = color.RGBA{0x16, 0x17, 0x1d, 255} // the same colors as in style.css
	box    = color.RGBA{0x26, 0x28, 0x31, 255}
	border = color.RGBA{0x4a, 0x4c, 0x59, 255}
	white  = color.RGBA{255, 255, 255, 255}
	yellow = color.RGBA{0xff, 0xcf, 0x33, 255}
	soft   = color.RGBA{0xc9, 0xca, 0xd1, 255}
)

func newArtist() (*artist, error) {
	a := &artist{nearest: map[color.RGBA]uint8{}}
	open := func(name string) (img image.Image, err error) {
		data, err := letterFiles.ReadFile("letters/" + name)
		if err != nil {
			return nil, err
		}
		return png.Decode(bytes.NewReader(data))
	}
	var err1, err2 error
	a.atlas, err1 = open("letters.png")
	a.oopsie, err2 = open("oopsie.png")
	data, err3 := letterFiles.ReadFile("letters/letters.json")
	if err := errors.Join(err1, err2, err3); err != nil {
		return nil, err
	}
	var file struct {
		Styles map[string]*typeface
		Pairs  map[string]float64
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	a.styles = file.Styles
	for _, name := range []string{"large", "medium", "small"} {
		a.styles[name].tight, a.styles[name].pairs = .025, file.Pairs
	}

	// With at most 256 colors, a picture is much smaller and faster to write. The text needs 16
	// steps from its background to each color, and the rest is for Oopsie.
	for _, c := range [][2]color.RGBA{{dark, white}, {box, white}, {dark, yellow}, {dark, soft}, {dark, border}, {box, border}} {
		for step := range 16 {
			a.addColor(mix(c[0], c[1], uint32(step*17)))
		}
	}
	count := map[color.RGBA]int{}
	for _, c := range pixels(a.oopsie) {
		count[c]++
	}
	often := slices.SortedFunc(keys(count), func(x, y color.RGBA) int {
		if count[x] != count[y] {
			return count[y] - count[x]
		}
		return int(x.R)<<16 + int(x.G)<<8 + int(x.B) - int(y.R)<<16 - int(y.G)<<8 - int(y.B)
	})
	for _, c := range often {
		// Nobody sees the difference between two almost equal colors.
		if len(a.palette) < 256 && distance(a.palette[a.palette.Index(c)], c) > 60 {
			a.addColor(c)
		}
	}

	a.template = image.NewPaletted(image.Rect(0, 0, shareWidth, shareHeight), a.palette)
	draw.Draw(a.template, a.template.Rect, image.NewUniform(dark), image.Point{}, draw.Src)
	size := a.oopsie.Bounds().Size()
	draw.Draw(a.template, image.Rectangle{Max: size}.Add(image.Pt(56, (shareHeight-size.Y)/2)), a.oopsie, image.Point{}, draw.Src)
	return a, nil
}

func (a *artist) addColor(c color.RGBA) {
	if _, known := a.nearest[c]; !known {
		a.nearest[c] = uint8(len(a.palette))
		a.palette = append(a.palette, c)
	}
}

func keys(m map[color.RGBA]int) func(func(color.RGBA) bool) {
	return func(yield func(color.RGBA) bool) {
		for c := range m {
			if !yield(c) {
				return
			}
		}
	}
}

func pixels(img image.Image) []color.RGBA {
	var list []color.RGBA
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			list = append(list, color.RGBAModel.Convert(img.At(x, y)).(color.RGBA))
		}
	}
	return list
}

func distance(a, b color.Color) int {
	r, g, bl, _ := a.RGBA()
	r2, g2, bl2, _ := b.RGBA()
	d := func(x, y uint32) int { n := int(x>>8) - int(y>>8); return n * n }
	return d(r, r2) + d(g, g2) + d(bl, bl2)
}

// mix gives a color between back and front. How much of front is in it goes from 0 to 255.
func mix(back, front color.RGBA, much uint32) color.RGBA {
	part := func(b, f uint8) uint8 { return uint8((uint32(b)*(255-much) + uint32(f)*much + 127) / 255) }
	return color.RGBA{part(back.R, front.R), part(back.G, front.G), part(back.B, front.B), 255}
}

// known replaces letters that aren't in the picture of all letters.
func (f *typeface) known(text string) []string {
	var out []string
	for _, r := range text {
		if _, ok := f.Letters[string(r)]; ok || r == ' ' {
			out = append(out, string(r))
		} else {
			out = append(out, "?")
		}
	}
	return out
}

func (f *typeface) width(text string) float64 {
	width := 0.0
	letters := f.known(text)
	for i, l := range letters {
		width += f.advance(letters, i, l)
	}
	return width
}

func (f *typeface) advance(letters []string, i int, l string) float64 {
	advance := f.Space
	if l != " " {
		advance = f.Letters[l][4]
	}
	if i+1 < len(letters) {
		advance += f.pairs[l+letters[i+1]] * f.Size / 1000
	}
	return advance - f.tight*f.Size
}

// lines breaks a text into lines of at most width. A longer word is cut.
func (f *typeface) lines(text string, width float64) []string {
	var out []string
	line := ""
	for _, word := range strings.Fields(text) {
		if next := strings.TrimSpace(line + " " + word); f.width(next) <= width {
			line = next
			continue
		}
		if line != "" {
			out = append(out, line)
		}
		for f.width(word) > width {
			letters := []rune(word)
			n := len(letters) - 1
			for n > 1 && f.width(string(letters[:n])) > width {
				n--
			}
			out = append(out, string(letters[:n]))
			word = string(letters[n:])
		}
		line = word
	}
	return append(out, line)
}

// write draws one line of text. y is where its letters stand.
func (a *artist) write(img *image.Paletted, style, text string, x, y int, back, front color.RGBA) {
	f := a.styles[style]
	var steps [16]uint8
	for i := range steps {
		steps[i] = a.nearest[mix(back, front, uint32(i*17))]
	}
	letters := f.known(text)
	at := float64(x)
	for i, l := range letters {
		if l != " " {
			from := f.Letters[l]
			fromX, fromY, width := int(from[0]), int(from[1]), int(from[2])
			left, top := int(math.Round(at))+int(from[3]), y-f.Up
			for dy := range f.Height {
				for dx := range width {
					r, _, _, _ := a.atlas.At(fromX+dx, fromY+dy).RGBA()
					if step := r >> 8 / 17; step > 0 {
						if p := (image.Point{X: left + dx, Y: top + dy}); p.In(img.Rect) {
							img.Pix[img.PixOffset(p.X, p.Y)] = steps[step]
						}
					}
				}
			}
		}
		at += f.advance(letters, i, l)
	}
}

// frame draws a box with round corners.
func (a *artist) frame(img *image.Paletted, r image.Rectangle) {
	const radius, line = 20, 2
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			// How far the point is from the edge, also around the corners.
			dx := float64(max(r.Min.X+radius-x, x-(r.Max.X-1-radius), 0))
			dy := float64(max(r.Min.Y+radius-y, y-(r.Max.Y-1-radius), 0))
			inside := radius - math.Hypot(dx, dy)
			if dx == 0 || dy == 0 {
				inside = float64(min(x-r.Min.X, r.Max.X-1-x, y-r.Min.Y, r.Max.Y-1-y))
			}
			c := box
			switch cover := func(d float64) uint32 { return uint32(min(max(d, 0), 1)*15) * 17 }; {
			case inside < 1:
				c = mix(dark, border, cover(inside+.5))
			case inside < line+1:
				c = mix(box, border, cover(line+.5-inside))
			}
			img.SetColorIndex(x, y, a.nearest[c])
		}
	}
}

// Picture is the address of the picture that people see when somebody shares the page.
func (p page) Picture() string {
	if p.Entry.Path == "" {
		return p.Site.URL + "preview.png"
	}
	return p.URL + "preview.png"
}

// PictureText says what is in the picture, for people who can't see it.
func (p page) PictureText() string {
	if p.Entry.Path == "" {
		return "Oopsie, a face with raised eyebrows, next to the words: Paste your error"
	}
	return "Oopsie, a face with raised eyebrows, next to the words: " + p.Entry.Title
}

// picture draws the picture of an entry: its folders, the title, and the message of the error or
// the unsafe code.
func (a *artist) picture(e entry) ([]byte, error) {
	img := image.NewPaletted(a.template.Rect, a.palette)
	copy(img.Pix, a.template.Pix)
	const width = shareRight - shareLeft

	// The largest letters that need at most three lines.
	var title []string
	style := ""
	for _, style = range []string{"large", "medium", "small"} {
		if title = a.styles[style].lines(e.Title, width); len(title) <= 3 {
			break
		}
	}
	title = title[:min(len(title), 4)]
	step := int(a.styles[style].Size * 1.04)

	const pad, codeStep = 24, 38
	example := e.Message
	if e.IsCheck() {
		example = strings.TrimSpace(strings.Split(e.Example, "\n")[0])
	}
	code := a.styles["code"].lines(example, width-2*pad)
	if len(code) > 2 {
		code = code[:2]
		last := []rune(code[1])
		code[1] = string(last[:min(len(last), 38)]) + " …"
	}

	label := strings.Join(e.Labels(), " · ")
	if e.IsCheck() {
		label = "Security · " + label
	}
	const labelHeight, brandHeight = 62, 74
	boxHeight := len(code)*codeStep + 2*pad - 8
	height := labelHeight + len(title)*step + 30 + boxHeight + brandHeight
	y := (shareHeight - height) / 2
	a.write(img, "label", label, shareLeft, y+32, dark, yellow)
	y += labelHeight
	for _, line := range title {
		y += step
		a.write(img, style, line, shareLeft-3, y-step/6, dark, white)
	}
	y += 30
	a.frame(img, image.Rect(shareLeft, y, shareRight, y+boxHeight))
	for i, line := range code {
		a.write(img, "code", line, shareLeft+pad, y+pad+23+i*codeStep, box, white)
	}
	y += boxHeight + brandHeight
	a.write(img, "label", "Oopsdex", shareLeft, y-4, dark, white)

	var out bytes.Buffer
	err := png.Encode(&out, img)
	return out.Bytes(), err
}

// addPictures draws the picture of each entry and adds it to the files of the website.
func (s *site) addPictures(files map[string][]byte) error {
	a, err := newArtist()
	if err != nil {
		return err
	}
	entries := slices.Concat(s.Errors, s.Checks)
	pictures, errs := make([][]byte, len(entries)), make([]error, len(entries))
	var group sync.WaitGroup
	turn := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, e := range entries {
		group.Go(func() {
			turn <- struct{}{}
			defer func() { <-turn }()
			pictures[i], errs[i] = a.picture(e)
		})
	}
	group.Wait()
	for i, e := range entries {
		files[e.Path+"/preview.png"] = pictures[i]
	}
	return errors.Join(errs...)
}
