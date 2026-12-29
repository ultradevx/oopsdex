package dashboard

import (
	"os"
	"runtime"
	"strings"
)

// The name of Oopsdex, drawn in square pixels: every character of the terminal is two of
// them, one above the other. The two Os are the eyes of our mascot.
//
//	R = the red frame   W = the white of an eye   L = an eyelid   # = a letter
var (
	leftEye = []string{
		"..RRRRRRRR..",
		".RRRRRRRRRR.",
		"RRRLLLLLLRRR",
		"RRWWWWWLLLRR",
		"RRWWWWWWWWRR",
		"RRWWWWWWWWRR",
		"RRWWWWWWWWRR",
		"RRRWWWWWWRRR",
		".RRRRRRRRRR.",
		"..RRRRRRRR..",
	}
	rightEye = []string{
		"..........",
		"..........",
		".RRRRRRRR.",
		"RRRLLLLRRR",
		"RRLLWWWWRR",
		"RRWWWWWWRR",
		"RRWWWWWWRR",
		"RRWWWWWWRR",
		"RRRRRRRRRR",
		".RRRRRRRR.",
	}
	letters = []string{
		".......................................",
		".......................................",
		"######...######.######..#######.##...##",
		"#######.#######.#######.#######.###.###",
		"##...##.##......##...##.##.......#####.",
		"##...##.######..##...##.######....###..",
		"#######..######.##...##.######....###..",
		"######.......##.##...##.##.......#####.",
		"##......#######.#######.#######.###.###",
		"##......######..######..#######.##...##",
	}
)

// gaze is where the eyes look: from 0 (left, up) to 2 (right, down).
type gaze struct {
	x, y   int
	closed bool
}

const logoWidth = 2 + 12 + 1 + 10 + 2 + 39

// logo returns the rows of the name, ready to print.
func logo(g gaze, color bool) []string {
	if !color {
		g.x = 1 // else the pupils and the frames become one shape
	}
	left, right := eye(leftEye, 2, 3, 4, 4, g), eye(rightEye, 2, 4, 3, 3, g)
	codes := logoColors(color)
	var rows []string
	for y := 0; y < len(letters); y += 2 {
		top := ".." + left[y] + "." + right[y] + ".." + letters[y]
		bottom := ".." + left[y+1] + "." + right[y+1] + ".." + letters[y+1]
		var b strings.Builder
		for x := range top {
			b.WriteString(pixels(codes[top[x]], codes[bottom[x]], gapAbove))
		}
		rows = append(rows, strings.TrimRight(b.String(), " "))
	}
	return rows
}

// eye draws the pupil. first and top are where it can start, and it is this large.
func eye(frame []string, first, top, columns, height int, g gaze) []string {
	pixels := make([][]byte, len(frame))
	for y, row := range frame {
		pixels[y] = []byte(row)
	}
	if g.closed {
		for y, row := range pixels {
			for x, p := range row {
				if p == 'W' || p == 'L' {
					row[x] = 'L'
					if y == top+2 {
						row[x] = 'K'
					}
				}
			}
		}
	} else {
		room := len(frame[0]) - 2*first - columns // how far the pupil can move
		px, py := first+room*g.x/2, top+g.y/2
		for y := py; y < py+height; y++ {
			for x := px; x < px+columns; x++ {
				if pixels[y][x] == 'W' {
					pixels[y][x] = 'K'
				}
			}
		}
		pixels[py+1][px+columns-2] = 'W' // the light in it
	}
	out := make([]string, len(pixels))
	for y, row := range pixels {
		out[y] = string(row)
	}
	return out
}

// pixel is a color as text and as background. Without one, the pixel is empty.
type pixel struct{ text, background string }

// logoColors are the colors of the logo. This is the only place that doesn't use the 16
// basic colors of the user's theme, if the terminal knows more.
func logoColors(color bool) map[byte]pixel {
	if !color {
		on := pixel{"39", ""}
		return map[byte]pixel{'R': on, 'L': on, '#': on, 'K': on}
	}
	red := pixel{"91", "101"}
	switch {
	case os.Getenv("COLORTERM") == "truecolor" || os.Getenv("COLORTERM") == "24bit" || os.Getenv("WT_SESSION") != "":
		red = pixel{"38;2;255;74;54", "48;2;255;74;54"}
	case strings.Contains(os.Getenv("TERM"), "256color"):
		red = pixel{"38;5;203", "48;5;203"}
	}
	return map[byte]pixel{
		'R': red, 'L': red, 'W': {"97", "107"}, 'K': {"30", "40"},
		'#': {"39", ""}, // the color of the user's text, so it's readable on a light window too
	}
}

// gapAbove says where a terminal can leave a thin gap between two rows of blocks, if it
// draws them with a font: above a block on macOS, below it elsewhere.
const gapAbove = runtime.GOOS == "darwin"

// pixels draws two pixels in one character. Only the background fills the gap between two
// rows. So it has the color of the pixel at the gap, and the block is the other pixel. If the
// pixel of the block is empty, the colors are swapped (7): then the block looks like the window.
func pixels(top, bottom pixel, gapAbove bool) string {
	atGap, other, block := bottom, top, "▀"
	if gapAbove {
		atGap, other, block = top, bottom, "▄"
	}
	switch {
	case top.text == "" && bottom.text == "":
		return " "
	case top == bottom:
		return "\x1b[" + top.text + ";7m \x1b[0m"
	case atGap.text == "":
		return "\x1b[" + other.text + "m" + block + "\x1b[0m"
	case other.text == "":
		return "\x1b[" + atGap.text + ";7m" + block + "\x1b[0m"
	default:
		return "\x1b[" + other.text + ";" + atGap.background + "m" + block + "\x1b[0m"
	}
}
