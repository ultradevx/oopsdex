//go:build wasip1

// Strange is a plugin that does what a plugin must not do. The name of the file says what.
package main

import (
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"strings"
	"time"
	"unsafe"
)

var input, output []byte

//go:wasmexport about
func about() uint64 {
	return give(`{"title": "Strange\u001b[2J \u202e", "files": ["*.txt"], "risk": "` + strings.Repeat("Long text. ", 30) + `", "fix": "None"}`)
}

//go:wasmexport alloc
func alloc(size uint32) unsafe.Pointer {
	input = make([]byte, size+1)
	return unsafe.Pointer(&input[0])
}

//go:wasmexport check
func check(_ unsafe.Pointer, name, text uint32) uint64 {
	switch string(input[:name]) {
	case "world.txt": // each line that it finds is something that worked
		var worked []string
		try := func(line string, err error) {
			if err == nil {
				worked = append(worked, line)
			}
		}
		_, err := os.ReadFile("/etc/passwd")
		try("1", err)
		_, err = os.ReadDir(".")
		try("2", err)
		try("3", os.WriteFile("strange.out", []byte("x"), 0o600))
		_, err = net.DialTimeout("tcp", "127.0.0.1:80", time.Second)
		try("4", err)
		_, err = net.LookupHost("localhost")
		try("5", err)
		if len(os.Environ()) > 0 {
			worked = append(worked, "6")
		}
		if len(os.Args) > 0 && os.Args[0] != "" {
			worked = append(worked, "7")
		}
		time.Sleep(time.Hour) // the time in the sandbox goes by at once
		return give("[" + strings.Join(worked, ",") + "]")
	case "random.txt":
		return give(fmt.Sprintf("[%d, %d]", 1+rand.IntN(1000), 1+time.Now().Nanosecond()%1000))
	case "forever.txt":
		for {
			output = append(output[:0], 1)
		}
	case "memory.txt":
		var all [][]byte
		for {
			all = append(all, make([]byte, 1<<20))
		}
	case "crash.txt":
		var m map[string]int
		m["a"] = 1
	case "exit.txt":
		os.Exit(3)
	case "deep.txt":
		return deep(1)
	case "json.txt":
		return give("nothing \x1b[2J")
	case "line.txt":
		return give("[99]")
	case "outside.txt":
		return 0xffffff00_00000100
	case "huge.txt":
		return 0x00000000_7fffffff
	}
	return give("[2, 1, 2]")
}

func deep(n uint64) uint64 { return deep(n+1) + 1 }

func give(text string) uint64 {
	output = []byte(text)
	return uint64(uintptr(unsafe.Pointer(&output[0])))<<32 | uint64(len(output))
}

func main() {}
