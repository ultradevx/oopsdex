package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// The picture that people see when somebody shares the page of an error or a security check:
// the card with our logo, and the title written on it. Go can't read fonts by itself, so the
// letters are pictures too, made from our font by share/letters.js.
//
//go:embed share/*.png share/letters.json
var shareFiles embed.FS

// Where the words are on the card.
const (
	textLeft  = 488
	textWidth = 1200 - textLeft - 50
	textTop   = 60
	textEnd   = 530 // below this is our name
)

var (
	white  = color.RGBA{255, 255, 255, 255}
	accent = color.RGBA{255, 139, 124, 255} // --accent of the dark style
)

// letters is the font in one size.
type letters struct {
	size   int
	image  image.Image
	places map[rune]int // where each letter is in the image
	widths []int
}

func (l letters) width(text string) int {
	n := 0
	for _, r := range text {
		n += l.widths[l.place(r)]
	}
	return n
}

func (l letters) place(r rune) int {
	if i, ok := l.places[r]; ok {
		return i
	}
	return l.places['?']
}

// write draws text that starts at x and stands on the line y.
func (l letters) write(on draw.Image, x, y int, c color.Color, text string) {
	cell := (l.size*14 + 9) / 10 // as in share/letters.html
	for _, r := range text {
		i := l.place(r)
		at := image.Pt(x-l.size/8, y-l.size)
		draw.DrawMask(on, image.Rectangle{at, at.Add(image.Pt(cell, cell))}, image.NewUniform(c), image.Point{},
			l.image, image.Pt(i%16*cell, i/16*cell), draw.Over)
		x += l.widths[i]
	}
}

// lines splits text into lines that are at most textWidth wide. A word that is wider than
// that, like a long name in code, is split too.
func (l letters) lines(text string) []string {
	var out []string
	line := ""
	for _, word := range strings.Fields(text) {
		if line != "" && l.width(line+" "+word) <= textWidth {
			line += " " + word
			continue
		}
		if line != "" {
			out = append(out, line)
		}
		line = ""
		for _, r := range word {
			if l.width(line+string(r)) > textWidth {
				out = append(out, line)
				line = ""
			}
			line += string(r)
		}
	}
	return append(out, line)
}

type shareCard struct {
	background          image.Image
	big, middle, little letters
}

func loadShareCard() (shareCard, error) {
	var card shareCard
	var font struct {
		Characters string
		Widths     map[string][]int
	}
	data, err := shareFiles.ReadFile("share/letters.json")
	if err == nil {
		err = json.Unmarshal(data, &font)
	}
	if err != nil {
		return card, err
	}
	places := map[rune]int{}
	for i, r := range []rune(font.Characters) {
		places[r] = i
	}
	picture := func(name string) (image.Image, error) {
		data, err := shareFiles.ReadFile("share/" + name)
		if err != nil {
			return nil, err
		}
		return png.Decode(bytes.NewReader(data))
	}
	if card.background, err = picture("card.png"); err != nil {
		return card, err
	}
	for size, l := range map[int]*letters{64: &card.big, 48: &card.middle, 30: &card.little} {
		name := strconv.Itoa(size)
		*l = letters{size: size, places: places, widths: font.Widths[name]}
		if l.image, err = picture("letters-" + name + ".png"); err != nil {
			return card, err
		}
	}
	return card, nil
}

// draw makes the picture of one entry, as PNG.
func (c shareCard) draw(e entry) ([]byte, error) {
	out := image.NewRGBA(c.background.Bounds())
	draw.Draw(out, out.Bounds(), c.background, image.Point{}, draw.Src)

	kind := "error"
	if e.IsCheck() {
		kind = "security check"
	}
	label := strings.Join(append(e.Labels(), kind), " · ")

	// The large letters, unless the title is too long for them.
	font, lines := c.big, c.big.lines(e.Title)
	if len(lines) > 4 {
		font, lines = c.middle, c.middle.lines(e.Title)
	}
	height := font.size * 6 / 5
	if most := (textEnd - textTop - 60) / height; len(lines) > most {
		lines = lines[:most]
		last := []rune(lines[most-1])
		for font.width(string(last)+"…") > textWidth {
			last = last[:len(last)-1]
		}
		lines[most-1] = string(last) + "…"
	}

	// The label and the title stand together in the middle.
	y := textTop + (textEnd-textTop-60-len(lines)*height)/2
	c.little.write(out, textLeft, y+30, accent, label)
	for i, line := range lines {
		font.write(out, textLeft, y+60+i*height+font.size, white, line)
	}

	var buf bytes.Buffer
	err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, out)
	return buf.Bytes(), err
}

// shareCards makes the picture of every entry, several at once, so that the website is
// built quickly. The pages ask for them as share.png next to them.
func (s *site) shareCards() (map[string][]byte, error) {
	card, err := loadShareCard()
	if err != nil {
		return nil, err
	}
	all := slices.Concat(s.Errors, s.Checks)
	pictures := make([][]byte, len(all))
	problems := make([]error, len(all))
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				pictures[i], problems[i] = card.draw(all[i])
			}
		}()
	}
	for i := range all {
		next <- i
	}
	close(next)
	wg.Wait()
	files := map[string][]byte{}
	for i, e := range all {
		if problems[i] != nil {
			return nil, problems[i]
		}
		files[e.Path+"/share.png"] = pictures[i]
	}
	return files, nil
}
