//go:build wasip1

// Empty-catch is a plugin for Oopsdex. It finds errors that are caught and thrown away, also if
// that takes several lines. A pattern for one line can't do this. To try it:
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o empty-catch.wasm ./examples/plugins/empty-catch
//	oopsdex check --plugin empty-catch.wasm ../my-shop
//
// CONTRIBUTING.md says how to write your own.
package main

import (
	"strconv"
	"strings"
	"unsafe"
)

const aboutCheck = `{
	"title": "An error is caught and thrown away",
	"files": ["*.js", "*.jsx", "*.ts", "*.tsx", "*.php", "*.java", "*.cs"],
	"risk": "The catch block is empty, so nobody ever sees the error. If a check of a password, a permission or a signature fails with an error, the code after it runs as if everything was fine.",
	"fix": "Handle the error, or at least write it to your log. If it really doesn't matter, say why in a comment inside of the block.",
	"links": ["https://cwe.mitre.org/data/definitions/390.html"]
}`

// Oopsdex reads and writes the memory of the plugin. These keep Go from using it for other things.
var input, output []byte

//go:wasmexport about
func about() uint64 { return give(aboutCheck) }

//go:wasmexport alloc
func alloc(size uint32) unsafe.Pointer {
	input = make([]byte, size+1) // never empty, so that it has an address
	return unsafe.Pointer(&input[0])
}

//go:wasmexport check
func check(_ unsafe.Pointer, name, text uint32) uint64 {
	// input[:name] is the name of the file. This check doesn't need it.
	var lines []string
	for _, line := range emptyCatches(string(input[name : name+text])) {
		lines = append(lines, strconv.Itoa(line))
	}
	return give("[" + strings.Join(lines, ",") + "]")
}

// give returns the address and the size of a text in one number.
func give(text string) uint64 {
	output = []byte(text)
	return uint64(uintptr(unsafe.Pointer(&output[0])))<<32 | uint64(len(output))
}

// emptyCatches gives the line of each "catch" whose block has nothing in it, not even a comment.
func emptyCatches(code string) []int {
	var lines []int
	line := 1
	for i := 0; i < len(code); {
		if end := skip(code, i); end > i { // a text or a comment
			line += strings.Count(code[i:end], "\n")
			i = end
			continue
		}
		if strings.HasPrefix(code[i:], "catch") && !isWord(code, i-1) && !isWord(code, i+5) && isEmpty(code[i+5:]) {
			lines = append(lines, line)
		}
		if code[i] == '\n' {
			line++
		}
		i++
	}
	return lines
}

// skip gives the end of the text or comment that starts at i, or i if there is none.
func skip(code string, i int) int {
	rest := code[i:]
	until := func(end string, from int) int {
		if n := strings.Index(rest[from:], end); n >= 0 {
			return i + from + n + len(end)
		}
		return len(code)
	}
	switch {
	case strings.HasPrefix(rest, "//"):
		return until("\n", 2) - 1
	case strings.HasPrefix(rest, "/*"):
		return until("*/", 2)
	case rest[0] == '"' || rest[0] == '\'' || rest[0] == '`':
		for n := 1; n < len(rest); n++ {
			switch {
			case rest[n] == '\\':
				n++
			case rest[n] == rest[0]:
				return i + n + 1
			case rest[n] == '\n' && rest[0] != '`':
				return i + n // it wasn't a text, for example the ' in "it's"
			}
		}
		return len(code)
	}
	return i
}

// isEmpty reports whether the code after "catch" is like "(e) { }".
func isEmpty(code string) bool {
	code = strings.TrimSpace(code)
	if strings.HasPrefix(code, "(") {
		_, after, ok := strings.Cut(code, ")")
		if !ok {
			return false
		}
		code = strings.TrimSpace(after)
	}
	block, ok := strings.CutPrefix(code, "{")
	return ok && strings.HasPrefix(strings.TrimSpace(block), "}")
}

func isWord(code string, i int) bool {
	if i < 0 || i >= len(code) {
		return false
	}
	c := code[i]
	return c == '_' || c == '$' || c == '.' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

func main() {} // Go wants one, but it never runs
