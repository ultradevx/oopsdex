// Universal joins programs for macOS into one "universal" program that runs on Intel and on
// Apple chips, like Apple's lipo does. The MCPB bundle for Claude Desktop needs it, because
// it can choose a program for each system, but not for each chip. See build-mcpb.sh.
//
//	go run ./scripts/universal <output> <program for one chip>...
package main

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/universal <output> <program> <program>...")
		os.Exit(2)
	}
	if err := join(os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// The format is a header, one entry per program, and the programs. Each program starts at a
// multiple of 2^align bytes, and all numbers are big-endian.
const (
	fatMagic   = 0xcafebabe
	headerSize = 8
	entrySize  = 20
)

func join(output string, programs []string) error {
	type part struct {
		cpu, sub uint32
		align    uint32
		data     []byte
	}
	var parts []part
	for _, name := range programs {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		f, err := macho.NewFile(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("%s isn't a program for macOS: %w", name, err)
		}
		align := uint32(12) // 4 KiB pages on Intel
		if f.Cpu == macho.CpuArm64 {
			align = 14 // 16 KiB pages on Apple chips
		}
		for _, p := range parts {
			if p.cpu == uint32(f.Cpu) {
				return fmt.Errorf("%s is for the same chip as another program", name)
			}
		}
		parts = append(parts, part{uint32(f.Cpu), f.SubCpu, align, data})
	}

	var out bytes.Buffer
	binary.Write(&out, binary.BigEndian, []uint32{fatMagic, uint32(len(parts))})
	offset := uint32(headerSize + entrySize*len(parts))
	offsets := make([]uint32, len(parts))
	for i, p := range parts {
		size := uint32(1) << p.align
		offset = (offset + size - 1) / size * size
		offsets[i] = offset
		binary.Write(&out, binary.BigEndian, []uint32{p.cpu, p.sub, offset, uint32(len(p.data)), p.align})
		offset += uint32(len(p.data))
	}
	for i, p := range parts {
		out.Write(make([]byte, int(offsets[i])-out.Len()))
		out.Write(p.data)
	}
	return os.WriteFile(output, out.Bytes(), 0o755)
}
