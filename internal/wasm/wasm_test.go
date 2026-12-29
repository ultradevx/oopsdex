package wasm

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
)

// The tests build small modules by hand. Bigger programs run in the tests of the package plugin.

func part(id byte, content ...byte) string { return string([]byte{id}) + sized(content...) }

func sized(content ...byte) string {
	n := len(content)
	return string([]byte{byte(n)&0x7f | 0x80, byte(n >> 7)}) + string(content)
}

// module has a memory, a table with two places, a variable, and one function "f" that takes and
// returns a number of the type i64. It can call "twice" outside, which is function 0, and itself.
func module(code ...byte) []byte {
	const i32, i64 = 0x7f, 0x7e
	return []byte("\x00asm\x01\x00\x00\x00" +
		part(1, 2, 0x60, 1, i64, 1, i64, 0x60, 0, 0) +
		part(2, slices.Concat([]byte{1, 3}, []byte("env"), []byte{5}, []byte("twice"), []byte{0, 0})...) +
		part(3, 1, 0) +
		part(4, 1, 0x70, 0, 2) +
		part(5, 1, 1, 1, 3) + // from one to three pages
		part(6, 1, i64, 1, 0x42, 7, 0x0b) +
		part(7, slices.Concat([]byte{2, 1}, []byte("f"), []byte{0, 1, 6}, []byte("memory"), []byte{2, 0})...) +
		part(9, 1, 0, 0x41, 0, 0x0b, 1, 1) + // the first place of the table is "f"
		part(10, append([]byte{1}, sized(append([]byte{1, 2, i64}, append(code, 0x0b)...)...)...)...) +
		part(11, slices.Concat([]byte{1, 0, 0x41, 8, 0x0b, 3}, []byte("abc"))...))
}

func fromOutside(module, name string) Function {
	if module != "env" || name != "twice" {
		return Function{}
	}
	return Function{Params: 1, Results: 1, Call: func(_ *Instance, v []uint64) error {
		if v[0] == 13 {
			return errors.New("13 is no good")
		}
		v[0] *= 2
		return nil
	}}
}

func run(code []byte, value uint64) (uint64, error) {
	m, err := Read(module(code...))
	if err != nil {
		return 0, err
	}
	in, err := m.Start(Limits{Memory: 2 * pageSize, Steps: 100_000, Import: fromOutside})
	if err != nil {
		return 0, err
	}
	return in.Call("f", value)
}

func TestRun(t *testing.T) {
	const get, set, i32, i64 = 0x20, 0x21, 0x41, 0x42
	for name, c := range map[string]struct {
		code     []byte
		in, want uint64
		wrong    string
	}{
		"give it back":   {code: []byte{get, 0}, in: 5, want: 5},
		"call outside":   {code: []byte{get, 0, 0x10, 0}, in: 21, want: 42},
		"outside fails":  {code: []byte{get, 0, 0x10, 0}, in: 13, wrong: "13 is no good"},
		"variable":       {code: []byte{0x23, 0, get, 0, 0x7c, 0x24, 0, 0x23, 0}, in: 3, want: 10},
		"data":           {code: []byte{i32, 8, 0x31, 0, 1}, want: 'b'},
		"sum from 1":     {code: []byte{0x03, 0x40, get, 0, get, 1, 0x7c, set, 1, get, 0, i64, 1, 0x7d, 0x22, 0, 0x42, 0, 0x52, 0x0d, 0, 0x0b, get, 1}, in: 100, want: 5050},
		"factorial":      {code: []byte{get, 0, 0x50, 0x04, i64 + 0x3c, i64, 1, 0x05, get, 0, get, 0, i64, 1, 0x7d, 0x10, 1, 0x7e, 0x0b}, in: 10, want: 3628800},
		"through table":  {code: []byte{get, 0, 0x50, 0x04, 0x7e, i64, 9, 0x05, i64, 0, i32, 0, 0x11, 0, 0, 0x0b}, in: 1, want: 9},
		"empty place":    {code: []byte{i64, 0, i32, 1, 0x11, 0, 0}, wrong: "it called a function that isn't there"},
		"no place":       {code: []byte{i64, 0, i32, 5, 0x11, 0, 0}, wrong: "it called a function that isn't there"},
		"wrong type":     {code: []byte{i32, 0, 0x11, 1, 0, i64, 0}, wrong: "it called a function in the wrong way"},
		"negative place": {code: []byte{i32, 0, i64, 0x7b, 0x26, 0, i64, 0, i32, 0, 0x11, 0, 0}, wrong: "it called a function in the wrong way"},
		"forever":        {code: []byte{0x03, 0x40, 0x0c, 0, 0x0b, i64, 0}, wrong: "it ran for too long"},
		"deep":           {code: []byte{get, 0, 0x10, 1}, wrong: "call each other too often"},
		"stop":           {code: []byte{0x00}, wrong: "it stopped itself"},
		"by zero":        {code: []byte{i64, 1, get, 0, 0x7f}, wrong: "it divided by zero"},
		"too large":      {code: []byte{get, 0, i64, 0x7f, 0x7f}, in: 1 << 63, wrong: "too large for an integer"},
		"rest":           {code: []byte{get, 0, i64, 0x7f, 0x81}, in: 1 << 63, want: 0},
		"last byte":      {code: []byte{i32, 0xff, 0xff, 3, 0x31, 0, 0}, want: 0},
		"after the end":  {code: []byte{i32, 0xff, 0xff, 3, 0x31, 0, 1}, wrong: "memory that it doesn't have"},
		"far away":       {code: []byte{i32, 0x7f, 0x29, 0, 0xff, 0xff, 0xff, 0xff, 0x0f}, wrong: "memory that it doesn't have"},
		"write outside":  {code: []byte{i32, 0x7f, get, 0, 0x37, 0, 0, i64, 0}, wrong: "memory that it doesn't have"},
		"copy outside":   {code: []byte{i32, 0, i32, 1, i32, 0x80, 0x80, 4, 0xfc, 10, 0, 0, i64, 0}, wrong: "memory that it doesn't have"},
		"fill":           {code: []byte{i32, 0, i32, 0xff, 1, i32, 20, 0xfc, 11, 0, i32, 4, 0x29, 0, 0}, want: math.MaxUint64},
		"copying a lot":  {code: []byte{0x03, 0x40, i32, 0, i32, 0, i32, 0x80, 0x80, 4, 0xfc, 10, 0, 0, 0x0c, 0, 0x0b, i64, 0}, wrong: "it ran for too long"},
		"more memory":    {code: []byte{i32, 1, 0x40, 0, 0xac}, want: 1},
		"too much":       {code: []byte{i32, 2, 0x40, 0, 0xac}, want: math.MaxUint64}, // the module allows it, but Limits doesn't
		"jump table":     {code: []byte{0x02, 0x40, 0x02, 0x40, get, 0, 0xa7, 0x0e, 1, 0, 1, 0x0b, i64, 5, 0x0f, 0x0b, i64, 6}, in: 0, want: 5},
		"its last place": {code: []byte{0x02, 0x40, 0x02, 0x40, get, 0, 0xa7, 0x0e, 1, 0, 1, 0x0b, i64, 5, 0x0f, 0x0b, i64, 6}, in: 77, want: 6},
		"-0 is smaller":  {code: append([]byte{0x44, 0, 0, 0, 0, 0, 0, 0, 0x80, 0x44, 0, 0, 0, 0, 0, 0, 0, 0}, 0xa4, 0xbd), want: 1 << 63},
		"one NaN":        {code: []byte{get, 0, 0xbf, get, 0, 0xbf, 0xa5, 0xbd}, in: 0xfff8000000000123, want: 0x7ff8000000000000},
		"not a number":   {code: []byte{get, 0, 0xbf, 0xb0}, in: 0x7ff8000000000000, wrong: "isn't a number"},
		"near":           {code: []byte{get, 0, 0xbf, 0xfc, 6}, in: math.Float64bits(1e300), want: math.MaxInt64},

		"no value":         {code: []byte{0x7c}, wrong: "needs more values than there are"},
		"no result":        {code: []byte{}, wrong: "needs more values than there are"},
		"too many results": {code: []byte{i64, 1, i64, 1}, wrong: "more values at its end"},
		"no variable":      {code: []byte{get, 9}, wrong: "a variable of a function is missing"},
		"no function":      {code: []byte{i64, 0, 0x10, 9}, wrong: "the function 9 is missing"},
		"no such block":    {code: []byte{0x0c, 9}, wrong: "a jump goes out of the function"},
		"SIMD":             {code: []byte{0xfd, 12}, wrong: "SIMD"},
		"threads":          {code: []byte{0xfe, 0}, wrong: "threads"},
		"unknown":          {code: []byte{0xff}, wrong: "the instruction 0xff is unknown"},
		"open block":       {code: []byte{0x02, 0x40, i64, 0}, wrong: "at its end"},
	} {
		got, err := run(c.code, c.in)
		switch {
		case c.wrong != "" && (err == nil || !strings.Contains(err.Error(), c.wrong)):
			t.Errorf("%s: %v (%v), not the error %q", name, got, err, c.wrong)
		case c.wrong == "" && (err != nil || got != c.want):
			t.Errorf("%s: %d (%v), not %d", name, got, err, c.want)
		}
	}
}

func TestStart(t *testing.T) {
	m, err := Read(module(0x20, 0))
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Imports(); !slices.Equal(got, []string{"env.twice"}) {
		t.Errorf("it needs %v", got)
	}
	if !m.Has("f", 1, 1) || m.Has("f", 0, 1) || m.Has("memory", 0, 0) || !m.HasMemory("memory") || m.HasMemory("f") {
		t.Error("wrong exports")
	}
	nothing := func(_, _ string) Function { return Function{} }
	if _, err := m.Start(Limits{Memory: 1 << 20, Steps: 100, Import: nothing}); err == nil || !strings.Contains(err.Error(), "env.twice") {
		t.Errorf("without the function from outside: %v", err)
	}
	if _, err := m.Start(Limits{Memory: 1000, Steps: 100, Import: fromOutside}); err == nil || !strings.Contains(err.Error(), "needs 0 MB") {
		t.Errorf("with too little memory: %v", err)
	}
	in, err := m.Start(Limits{Memory: 1 << 20, Steps: 100, Import: fromOutside})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.Call("g"); err == nil {
		t.Error("a missing function ran")
	}
	if _, err := in.Call("f"); err == nil {
		t.Error("a function ran without its parameter")
	}
	if _, ok := in.Read(math.MaxUint32, math.MaxUint32); ok {
		t.Error("there is no memory at the end")
	}
}

// TestManyBlocks makes sure that a small file with a lot of blocks doesn't need a lot of memory.
func TestManyBlocks(t *testing.T) {
	for _, c := range []struct {
		blocks int
		wrong  string
	}{{99_999, ""}, {100_000, "too many blocks"}} {
		m := &Module{types: []signature{{}}, typeCodes: []string{"\x00\x00"}}
		code := "\x00" + strings.Repeat("\x02\x40", c.blocks) + strings.Repeat("\x0b", c.blocks+1)
		err := func() (err error) {
			defer func() {
				if b, ok := recover().(broken); ok {
					err = b.error
				}
			}()
			m.compile(&function{}, []byte(code))
			return nil
		}()
		if c.wrong == "" && err != nil || c.wrong != "" && (err == nil || !strings.Contains(err.Error(), c.wrong)) {
			t.Errorf("%d blocks: %v", c.blocks, err)
		}
	}
}

// FuzzRead makes sure that no file can crash Oopsdex itself, or run longer than its limit.
func FuzzRead(f *testing.F) {
	f.Add(module(0x20, 0))
	f.Add(module(0x03, 0x40, 0x20, 0, 0x20, 1, 0x7c, 0x21, 1, 0x20, 0, 0x42, 1, 0x7d, 0x22, 0, 0x42, 0, 0x52, 0x0d, 0, 0x0b, 0x20, 1))
	f.Add(module(0x02, 0x40, 0x02, 0x40, 0x20, 0, 0xa7, 0x0e, 1, 0, 1, 0x0b, 0x42, 5, 0x0f, 0x0b, 0x42, 6))
	f.Add(module(0x41, 0, 0x41, 1, 0x41, 9, 0xfc, 10, 0, 0, 0x41, 0, 0x41, 1, 0x41, 9, 0xfc, 11, 0, 0x41, 1, 0x40, 0, 0xac))
	f.Add(module(0xd0, 0x70, 0x41, 3, 0xfc, 15, 0, 0x1a, 0x41, 0, 0xd2, 1, 0x26, 0, 0x41, 0, 0x25, 0, 0xd1, 0xac))
	f.Add(module(0x41, 0, 0x42, 1, 0x26, 0, 0x42, 0, 0x41, 0, 0x11, 0, 0))
	f.Fuzz(tryFile)
}

func tryFile(t *testing.T, data []byte) {
	m, err := Read(data)
	if err != nil {
		return
	}
	in, err := m.Start(Limits{Memory: 4 * pageSize, Steps: 20_000, Import: fromOutside})
	if err != nil {
		return
	}
	for name, e := range m.exports {
		if e.kind != kindFunction {
			continue
		}
		if _, err := in.Call(name, make([]uint64, m.function(e.index).params)...); err != nil {
			return
		}
	}
}

// TestEveryMistake changes each byte of a module, and cuts it off at each place.
func TestEveryMistake(t *testing.T) {
	good := module(0x02, 0x40, 0x02, 0x40, 0x20, 0, 0xa7, 0x0e, 1, 0, 1, 0x0b, 0x42, 5, 0x0f, 0x0b, 0x42, 0, 0x41, 0, 0x11, 0, 0, 0x20, 0, 0x10, 0, 0x7c)
	if _, err := Read(good); err != nil {
		t.Fatal(err)
	}
	for i := range good {
		if _, err := Read(good[:i]); i > 8 && err != nil && strings.Contains(err.Error(), "index out of range") {
			t.Errorf("cut at %d: %v", i, err)
		}
		for value := range 256 {
			bad := slices.Clone(good)
			bad[i] = byte(value)
			tryFile(t, bad)
		}
	}
}
