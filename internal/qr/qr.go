// Package qr makes the picture of a QR code, without asking anybody.
package qr

import (
	"fmt"
	"strings"
)

// A QR code of version 4 with the error correction M has 33 × 33 squares and space for 62 letters.
// That is enough for every address, so this file only knows this one size. We make the code from
// the address itself: like this, the picture and the text can never be different.
const (
	qrSize   = 33
	qrLetter = 62
	qrData   = 32 // bytes in each of the two blocks
	qrRepair = 18 // bytes that repair each block
)

// Size is how many squares are in each row of Path.
const Size = qrSize

// Path returns the path of an SVG with the dark squares of a QR code.
func Path(text string) (string, error) {
	if text == "" || len(text) > qrLetter {
		return "", fmt.Errorf("a QR code needs 1 to %d letters, not %d", qrLetter, len(text))
	}
	var dark, fixed [qrSize][qrSize]bool // [row][column]
	set := func(row, column int, on bool) { dark[row][column], fixed[row][column] = on, true }

	// The three big squares in the corners with their white border, and the small one.
	square := func(row, column, reach int, on func(ring int) bool) {
		for r := row - reach; r <= row+reach; r++ {
			for c := column - reach; c <= column+reach; c++ {
				if r >= 0 && c >= 0 && r < qrSize && c < qrSize {
					set(r, c, on(max(r-row, row-r, c-column, column-c)))
				}
			}
		}
	}
	for _, at := range [][2]int{{3, 3}, {3, qrSize - 4}, {qrSize - 4, 3}} {
		square(at[0], at[1], 4, func(ring int) bool { return ring != 2 && ring != 4 })
	}
	square(26, 26, 2, func(ring int) bool { return ring != 1 })
	for i := 8; i < qrSize-8; i++ { // the dotted lines
		set(6, i, i%2 == 0)
		set(i, 6, i%2 == 0)
	}

	// The format says "error correction M, mask 0", twice.
	const format = 0b101010000010010
	for i := range 15 {
		on := format>>i&1 == 1
		switch { // around the square at the top left
		case i < 6:
			set(i, 8, on)
		case i < 8:
			set(i+1, 8, on)
		case i == 8:
			set(8, 7, on)
		default:
			set(8, 14-i, on)
		}
		if i < 8 { // and next to the two others
			set(8, qrSize-1-i, on)
		} else {
			set(qrSize-15+i, 8, on)
		}
	}
	set(qrSize-8, 8, true)

	// The bits go up and down in columns of two, from right to left.
	bits, next := qrBits(text), 0
	for right, up := qrSize-1, true; right > 0; right, up = right-2, !up {
		if right == 6 {
			right-- // the dotted line
		}
		for i := range qrSize {
			row := i
			if up {
				row = qrSize - 1 - i
			}
			for _, column := range []int{right, right - 1} {
				if fixed[row][column] {
					continue
				}
				on := next < len(bits)*8 && bits[next/8]>>(7-next%8)&1 == 1
				next++
				dark[row][column] = on != ((row+column)%2 == 0) // the mask
			}
		}
	}

	var out strings.Builder
	for r := range qrSize {
		for c := 0; c < qrSize; c++ {
			start := c
			for c < qrSize && dark[r][c] {
				c++
			}
			if c > start {
				fmt.Fprintf(&out, "M%d %dh%dv1h-%dz", start, r, c-start, c-start)
			}
		}
	}
	return out.String(), nil
}

// qrBits returns the text and the bytes that repair it, in the order of the code.
func qrBits(text string) []byte {
	data := []byte{0b0100<<4 | byte(len(text)>>4), byte(len(text) << 4)} // "bytes", and how many
	for i := range len(text) {
		data[len(data)-1] |= text[i] >> 4
		data = append(data, text[i]<<4)
	}
	for fill := byte(0xec); len(data) < 2*qrData; fill ^= 0xec ^ 0x11 {
		data = append(data, fill)
	}
	first, second := data[:qrData], data[qrData:]
	var out []byte
	for _, pair := range [][2][]byte{{first, second}, {repair(first), repair(second)}} {
		for i := range pair[0] {
			out = append(out, pair[0][i], pair[1][i])
		}
	}
	return out
}

// repair returns the bytes of Reed and Solomon for a block.
func repair(block []byte) []byte {
	times := func(a, b byte) (out byte) { // in the field with 256 numbers
		for ; b > 0; b >>= 1 {
			if b&1 == 1 {
				out ^= a
			}
			if a >= 0x80 {
				a = a<<1 ^ 0x1d
			} else {
				a <<= 1
			}
		}
		return out
	}
	divisor := append(make([]byte, qrRepair-1), 1)
	for root, i := byte(1), 0; i < qrRepair; i++ {
		for j := range divisor {
			divisor[j] = times(divisor[j], root)
			if j+1 < len(divisor) {
				divisor[j] ^= divisor[j+1]
			}
		}
		root = times(root, 2)
	}
	rest := make([]byte, qrRepair)
	for _, b := range block {
		factor := b ^ rest[0]
		rest = append(rest[1:], 0)
		for i := range rest {
			rest[i] ^= times(divisor[i], factor)
		}
	}
	return rest
}
