package plugin

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"github.com/ultradevx/oopsdex/internal/wasm"
)

// Go and some other languages always ask for functions of WASI, the system calls of WebAssembly.
// A plugin gets them, but none of them does anything outside of the sandbox: there are no files,
// no network, no arguments and no environment. The clock and the random numbers are the same in
// each run, so a plugin always finds the same.
const wasi = "wasi_snapshot_preview1"

// These are the answers of WASI.
const (
	fine         = 0
	badFile      = 8  // there is no such open file
	badMemory    = 21 // an address outside of the memory
	notSupported = 52
)

// system is what a plugin sees of the world.
type system struct {
	printed []byte // the start of what it printed. When it crashes, the reason is often in there
	clock   uint64 // nanoseconds
	dice    uint64
}

// first is the first line that isn't empty, like "panic: runtime error: index out of range".
func (s *system) first() string {
	for line := range strings.Lines(string(s.printed)) {
		if line = strings.TrimSpace(line); line != "" {
			return short(clean(line, false))
		}
	}
	return ""
}

// imports gives a plugin the functions that it asks for.
func (s *system) imports(module, name string) wasm.Function {
	if module == "env" && name == "abort" { // AssemblyScript calls it before it stops
		return wasm.Function{Params: 4, Call: func(*wasm.Instance, []uint64) error {
			return errors.New("it stopped itself, because something went wrong in it")
		}}
	}
	if module != wasi {
		return wasm.Function{}
	}
	// answer makes a function that returns one of the answers above.
	answer := func(params int, call func(in *wasm.Instance, v []uint64) uint64) wasm.Function {
		return wasm.Function{Params: params, Results: 1, Call: func(in *wasm.Instance, v []uint64) error {
			v[0] = call(in, v)
			return nil
		}}
	}
	// put writes numbers of 32 bits to the addresses in v.
	put := func(in *wasm.Instance, v []uint64, numbers ...uint32) uint64 {
		for i, n := range numbers {
			b, ok := in.Read(uint32(v[i]), 4)
			if !ok {
				return badMemory
			}
			binary.LittleEndian.PutUint32(b, n)
		}
		return fine
	}
	nothing := func(*wasm.Instance, []uint64) uint64 { return fine }
	none := func(in *wasm.Instance, v []uint64) uint64 { return put(in, v, 0, 0) } // zero texts with zero bytes
	switch name {
	case "args_sizes_get", "environ_sizes_get":
		return answer(2, none)
	case "args_get", "environ_get":
		return answer(2, nothing)
	case "sched_yield":
		return answer(0, nothing)
	case "clock_time_get":
		return answer(3, func(in *wasm.Instance, v []uint64) uint64 {
			b, ok := in.Read(uint32(v[2]), 8)
			if !ok {
				return badMemory
			}
			s.clock += 1000 // a clock that stands still would confuse Go
			binary.LittleEndian.PutUint64(b, s.clock)
			return fine
		})
	case "random_get":
		return answer(2, func(in *wasm.Instance, v []uint64) uint64 {
			b, ok := in.Read(uint32(v[0]), min(uint32(v[1]), 1<<16))
			if !ok || uint32(v[1]) > 1<<16 {
				return badMemory
			}
			for i := range b {
				s.dice = s.dice*6364136223846793005 + 1442695040888963407
				b[i] = byte(s.dice >> 56)
			}
			return fine
		})
	case "fd_write":
		return answer(4, func(in *wasm.Instance, v []uint64) uint64 {
			if file := uint32(v[0]); file != 1 && file != 2 {
				return badFile
			}
			total := uint32(0)
			for i := range min(uint32(v[2]), 1024) {
				about, ok := in.Read(uint32(v[1])+8*i, 8)
				if !ok {
					return badMemory
				}
				b, ok := in.Read(binary.LittleEndian.Uint32(about), binary.LittleEndian.Uint32(about[4:]))
				if !ok {
					return badMemory
				}
				s.printed = append(s.printed, b[:min(len(b), 4<<10-len(s.printed))]...)
				total += uint32(len(b))
			}
			return put(in, v[3:], total)
		})
	case "poll_oneoff": // to sleep, or to wait for a file
		return answer(4, func(in *wasm.Instance, v []uint64) uint64 {
			woken := uint32(0)
			for i := range min(uint32(v[2]), 1024) {
				what, ok := in.Read(uint32(v[0])+48*i, 48)
				event, ok2 := in.Read(uint32(v[1])+32*woken, 32)
				if !ok || !ok2 {
					return badMemory
				}
				if what[8] != 0 {
					continue // a file
				}
				if t := binary.LittleEndian.Uint64(what[24:]); what[40]&1 != 0 {
					s.clock = max(s.clock, t)
				} else {
					s.clock += t // the time goes by at once
				}
				id := binary.LittleEndian.Uint64(what)
				clear(event)
				binary.LittleEndian.PutUint64(event, id)
				woken++
			}
			if woken == 0 {
				return notSupported
			}
			return put(in, v[3:], woken)
		})
	case "proc_exit":
		return wasm.Function{Params: 1, Call: func(in *wasm.Instance, v []uint64) error {
			return fmt.Errorf("it ended itself with the code %d", uint32(v[0]))
		}}
	}
	// Everything else is about files, the network or other programs, and isn't there. How many
	// parameters each has is in the standard.
	params, known := map[string]int{
		"clock_res_get": 2, "fd_advise": 4, "fd_allocate": 3, "fd_close": 1, "fd_datasync": 1, "fd_fdstat_get": 2,
		"fd_fdstat_set_flags": 2, "fd_fdstat_set_rights": 3, "fd_filestat_get": 2, "fd_filestat_set_size": 2,
		"fd_filestat_set_times": 4, "fd_pread": 5, "fd_prestat_get": 2, "fd_prestat_dir_name": 3, "fd_pwrite": 5,
		"fd_read": 4, "fd_readdir": 5, "fd_renumber": 2, "fd_seek": 4, "fd_sync": 1, "fd_tell": 2,
		"path_create_directory": 3, "path_filestat_get": 5, "path_filestat_set_times": 7, "path_link": 7, "path_open": 9,
		"path_readlink": 6, "path_remove_directory": 3, "path_rename": 6, "path_symlink": 5, "path_unlink_file": 3,
		"proc_raise": 1, "sock_accept": 3, "sock_recv": 6, "sock_send": 5, "sock_shutdown": 2,
	}[name]
	if !known {
		return wasm.Function{}
	}
	no := uint64(notSupported)
	if strings.HasPrefix(name, "fd_") {
		no = badFile
	}
	return answer(params, func(*wasm.Instance, []uint64) uint64 { return no })
}
