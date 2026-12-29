// Package wasm runs WebAssembly, for the plugins with security checks. It is a small interpreter
// without a compiler for the processor, and without any other package.
//
// A module can only calculate and change its own memory. It can't open files, use the network, or
// see the time, because it gets nothing from outside except the functions in Limits.Imports. Each
// access to its memory is checked, and Limits says how much memory and how many steps it may use.
//
// It knows WebAssembly 2.0 without SIMD (the instructions with 128 bits). It doesn't check the
// types of the values, like browsers do. That isn't needed for the sandbox: a module with wrong
// types only calculates nonsense.
package wasm

import (
	"errors"
	"fmt"
	"math"
	"unicode/utf8"
)

// Module is a program that was read, but doesn't run yet.
type Module struct {
	types     []signature
	typeCodes []string // the exact types of the parameters and results in types
	imports   []imported
	functions []*function // without the imported ones
	tables    []limits
	memory    *limits
	globals   []global
	exports   map[string]export
	start     int // the number of a function, or -1
	elements  []segment
	data      []segment
	dataCount int // -1 if the module doesn't say it
}

type signature struct{ params, results int }

type imported struct {
	module, name string
	signature    signature
	kind         int // the number of its type
}

type limits struct{ min, max uint32 }

type global struct {
	value   expression
	mutable bool
}

type export struct {
	kind  byte
	index int
}

const (
	kindFunction = 0
	kindTable    = 1
	kindMemory   = 2
	kindGlobal   = 3
)

// segment is data for the memory, or functions for a table.
type segment struct {
	mode   byte // active, passive or declared
	table  int
	offset expression
	bytes  []byte
	refs   []uint64 // 0, the number of a function + 1, or inGlobal + the number of a global
}

const (
	active = iota
	passive
	declared
)

// expression is a value that is known before the program starts.
type expression struct {
	value    uint64
	global   int // the number of a global that has the value, or -1
	function int // the number of a function, for a reference to it, or -1
}

// MaxModule is the largest file. A plugin in Go with a parser for JSON has about 5 MB.
const MaxModule = 8 << 20

// ErrLarge is the error for a larger file.
var ErrLarge = errors.New("the file is larger than 8 MB")

// These are far more than any plugin needs. They keep a small file from asking for a lot of memory.
const (
	maxList     = 1 << 20
	maxLocals   = 50_000
	maxBlocks   = 100_000 // inside of each other
	maxTable    = 1 << 20
	pageSize    = 1 << 16
	maxPages    = 1 << 16 // 4 GB, the most that WebAssembly knows
	maxArity    = 1000
	inGlobal    = 1 << 40
	magicNumber = "\x00asm\x01\x00\x00\x00"
)

// broken is a mistake in a module. The reader panics with it, and Read returns it.
type broken struct{ error }

func fail(format string, args ...any) { panic(broken{fmt.Errorf(format, args...)}) }

// reader reads the parts of a module, one after the other.
type reader struct {
	data []byte
	at   int
}

func (r *reader) byte() byte {
	if r.at >= len(r.data) {
		fail("the file ends too early")
	}
	r.at++
	return r.data[r.at-1]
}

func (r *reader) bytes(n int) []byte {
	if n < 0 || n > len(r.data)-r.at {
		fail("the file ends too early")
	}
	r.at += n
	return r.data[r.at-n : r.at : r.at]
}

// unsigned reads a number of at most this many bits, in the form LEB128.
func (r *reader) unsigned(bits int) uint64 {
	var n uint64
	for shift := 0; ; shift += 7 {
		b := r.byte()
		if left := bits - shift; left < 7 && b>>max(left, 0) != 0 {
			fail("a number is too large")
		}
		n |= uint64(b&0x7f) << shift
		if b < 0x80 {
			return n
		}
	}
}

func (r *reader) signed(bits int) int64 {
	var n int64
	for shift := 0; ; {
		b := r.byte()
		if left := bits - shift; left < 7 {
			// The rest must only repeat the sign.
			if sign := int8(b<<1) >> max(left, 0); b >= 0x80 || sign != 0 && sign != -1 {
				fail("a number is too large")
			}
		}
		n |= int64(b&0x7f) << shift
		if shift += 7; b < 0x80 {
			if shift < 64 && b&0x40 != 0 {
				n |= -1 << shift
			}
			return n
		}
	}
}

func (r *reader) u32() uint32 { return uint32(r.unsigned(32)) }

// count reads how many things follow. Each one needs at least a byte.
func (r *reader) count() int {
	n := r.u32()
	if n > maxList || int(n) > len(r.data)-r.at {
		fail("a list is too long")
	}
	return int(n)
}

func (r *reader) name() string {
	b := r.bytes(int(r.u32()))
	if !utf8.Valid(b) {
		fail("a name isn't text")
	}
	return string(b)
}

func isType(b byte) bool {
	switch b {
	case 0x7f, 0x7e, 0x7d, 0x7c, 0x70, 0x6f: // i32, i64, f32, f64, funcref and externref
		return true
	case 0x7b:
		fail("it uses SIMD, which Oopsdex doesn't know. Build it without that")
	}
	return false
}

func (r *reader) types() int {
	n := r.count()
	if n > maxArity {
		fail("a function has too many values")
	}
	for range n {
		if !isType(r.byte()) {
			fail("a type is unknown")
		}
	}
	return n
}

func (r *reader) limits(most uint32) limits {
	flag := r.byte()
	if flag > 1 {
		fail("it uses threads or a memory with 64 bits, which Oopsdex doesn't know")
	}
	l := limits{r.u32(), most}
	if flag == 1 {
		if l.max = r.u32(); l.max < l.min {
			fail("a limit is smaller than the start")
		}
	}
	if l.min > most {
		fail("it needs too much memory")
	}
	l.max = min(l.max, most)
	return l
}

func (r *reader) table() limits {
	if kind := r.byte(); kind != 0x70 && kind != 0x6f {
		fail("a table has an unknown type")
	}
	return r.limits(math.MaxUint32)
}

func (r *reader) expression() expression {
	e := expression{global: -1, function: -1}
	switch op := r.byte(); op {
	case 0x41:
		e.value = uint64(uint32(r.signed(32)))
	case 0x42:
		e.value = uint64(r.signed(64))
	case 0x43:
		e.value = uint64(little32(r.bytes(4)))
	case 0x44:
		e.value = little64(r.bytes(8))
	case 0x23:
		e.global = int(r.u32())
	case 0xd0:
		if kind := r.byte(); kind != 0x70 && kind != 0x6f {
			fail("a type is unknown")
		}
	case 0xd2:
		e.function = int(r.u32())
	default:
		fail("a start value has the unknown instruction 0x%02x", op)
	}
	if r.byte() != 0x0b {
		fail("a start value has more than one instruction")
	}
	return e
}

// Read reads a module and prepares its functions. The error says what is wrong with the file.
func Read(data []byte) (m *Module, err error) {
	defer func() {
		switch problem := recover().(type) {
		case nil:
		case broken:
			m, err = nil, problem.error
		default:
			panic(problem)
		}
	}()
	if len(data) > MaxModule {
		return nil, ErrLarge
	}
	r := &reader{data: data}
	if len(data) < 8 || string(r.bytes(4)) != magicNumber[:4] {
		return nil, errors.New("this isn't a WebAssembly file")
	}
	if string(r.bytes(4)) != magicNumber[4:] {
		return nil, errors.New("this is another kind of WebAssembly, for example a component. Oopsdex needs a normal module")
	}
	m = &Module{exports: map[string]export{}, start: -1, dataCount: -1}
	var kinds []int // the type of each function
	var codes [][]byte
	last := 0
	order := map[byte]int{1: 1, 2: 2, 3: 3, 4: 4, 5: 5, 6: 6, 7: 7, 8: 8, 9: 9, 12: 10, 10: 11, 11: 12}
	for r.at < len(data) {
		id := r.byte()
		part := &reader{data: r.bytes(int(r.u32()))}
		if id == 0 {
			part.name() // for example the names of the functions, for debugging
			continue
		}
		if order[id] <= last {
			fail("part %d is unknown, or in the wrong place", id)
		}
		last = order[id]
		switch id {
		case 1:
			for range part.count() {
				if part.byte() != 0x60 {
					fail("it uses types for garbage collection, which Oopsdex doesn't know")
				}
				start := part.at
				m.types = append(m.types, signature{part.types(), part.types()})
				m.typeCodes = append(m.typeCodes, string(part.data[start:part.at]))
			}
		case 2:
			for range part.count() {
				in := imported{module: part.name(), name: part.name()}
				if kind := part.byte(); kind != kindFunction {
					fail("it wants a memory, a table or a variable from outside (%s.%s). A plugin must have its own", short(in.module), short(in.name))
				}
				in.kind = int(part.u32())
				in.signature = m.signature(in.kind)
				m.imports = append(m.imports, in)
			}
		case 3:
			for range part.count() {
				kinds = append(kinds, int(part.u32()))
			}
		case 4:
			for range part.count() {
				m.tables = append(m.tables, part.table())
			}
		case 5:
			for i := range part.count() {
				if i > 0 {
					fail("it has more than one memory, which Oopsdex doesn't know")
				}
				l := part.limits(maxPages)
				m.memory = &l
			}
		case 6:
			for range part.count() {
				if !isType(part.byte()) {
					fail("a type is unknown")
				}
				mutable := part.byte()
				if mutable > 1 {
					fail("a variable is neither fixed nor changeable")
				}
				m.globals = append(m.globals, global{part.expression(), mutable == 1})
			}
		case 7:
			for range part.count() {
				name := part.name()
				if _, twice := m.exports[name]; twice {
					fail("%q is there twice", short(name))
				}
				m.exports[name] = export{part.byte(), int(part.u32())}
			}
		case 8:
			m.start = int(part.u32())
		case 9:
			for range part.count() {
				m.elements = append(m.elements, part.element())
			}
		case 10:
			for range part.count() {
				codes = append(codes, part.bytes(int(part.u32())))
			}
		case 11:
			for range part.count() {
				s := segment{offset: expression{global: -1, function: -1}}
				flag := part.u32()
				if flag > 2 {
					fail("some data has an unknown form")
				}
				if flag == 1 {
					s.mode = passive
				}
				if flag == 2 && part.u32() != 0 {
					fail("it has more than one memory, which Oopsdex doesn't know")
				}
				if s.mode == active {
					s.offset = part.expression()
				}
				s.bytes = part.bytes(int(part.u32()))
				m.data = append(m.data, s)
			}
		case 12:
			m.dataCount = int(part.u32())
		}
		if part.at != len(part.data) {
			fail("part %d is longer than its content", id)
		}
	}
	if len(kinds) != len(codes) {
		fail("the number of functions and of their codes differ")
	}
	if m.dataCount >= 0 && m.dataCount != len(m.data) {
		fail("the number of data parts is wrong")
	}
	m.check()
	for _, kind := range kinds {
		m.functions = append(m.functions, &function{signature: m.signature(kind), kind: kind})
	}
	m.checkNumbers()
	for i, code := range codes {
		m.compile(m.functions[i], code)
	}
	return m, nil
}

func short(name string) string {
	if r := []rune(name); len(r) > 40 {
		return string(r[:40]) + "…"
	}
	return name
}

func (m *Module) signature(n int) signature {
	if n < 0 || n >= len(m.types) {
		fail("the type %d is missing", n)
	}
	return m.types[n]
}

func (r *reader) element() segment {
	s := segment{offset: expression{global: -1, function: -1}}
	flag := r.u32()
	if flag > 7 {
		fail("a part of a table has an unknown form")
	}
	switch {
	case flag&1 == 0:
		if flag&2 != 0 {
			s.table = int(r.u32())
		}
		s.offset = r.expression()
	case flag&2 != 0:
		s.mode = declared
	default:
		s.mode = passive
	}
	if flag&3 != 0 {
		if kind := r.byte(); flag&4 == 0 && kind != 0 || flag&4 != 0 && kind != 0x70 && kind != 0x6f {
			fail("a part of a table has an unknown type")
		}
	}
	for range r.count() {
		if flag&4 == 0 {
			s.refs = append(s.refs, uint64(r.u32())+1)
			continue
		}
		switch e := r.expression(); {
		case e.global >= 0:
			s.refs = append(s.refs, inGlobal+uint64(e.global))
		default:
			s.refs = append(s.refs, uint64(e.function+1))
		}
	}
	return s
}

// check looks at what doesn't need the functions.
func (m *Module) check() {
	if len(m.tables) > 100 {
		fail("it has too many tables")
	}
}

// checkNumbers makes sure that everything a module names is there.
func (m *Module) checkNumbers() {
	functions := len(m.imports) + len(m.functions)
	value := func(e expression, globals int) {
		if e.global >= globals {
			fail("the variable %d is missing", e.global)
		}
		if e.function >= functions {
			fail("the function %d is missing", e.function)
		}
	}
	for i, g := range m.globals {
		value(g.value, i)
	}
	for _, s := range m.elements {
		if s.mode == active && s.table >= len(m.tables) {
			fail("the table %d is missing", s.table)
		}
		value(s.offset, len(m.globals))
		for _, ref := range s.refs {
			if ref >= inGlobal {
				value(expression{global: int(ref - inGlobal), function: -1}, len(m.globals))
			} else {
				value(expression{global: -1, function: int(ref) - 1}, len(m.globals))
			}
		}
	}
	for _, s := range m.data {
		if s.mode == active && m.memory == nil {
			fail("it has data, but no memory")
		}
		value(s.offset, len(m.globals))
	}
	if m.start >= functions {
		fail("the function %d is missing", m.start)
	}
	if m.start >= 0 && m.function(m.start) != (signature{}) {
		fail("the function that starts it takes or returns values")
	}
	for name, e := range m.exports {
		there := map[byte]int{kindFunction: functions, kindTable: len(m.tables), kindGlobal: len(m.globals)}
		if m.memory != nil {
			there[kindMemory] = 1
		}
		if e.index >= there[e.kind] {
			fail("%q isn't there", short(name))
		}
	}
}

// function returns the signature of a function, also of an imported one.
func (m *Module) function(n int) signature {
	switch {
	case n < 0 || n >= len(m.imports)+len(m.functions):
		fail("the function %d is missing", n)
	case n < len(m.imports):
		return m.imports[n].signature
	}
	return m.functions[n-len(m.imports)].signature
}

// same says whether a function has this type. Two types with the same content are the same.
func (m *Module) same(n, kind int) bool {
	have := 0
	if n < len(m.imports) {
		have = m.imports[n].kind
	} else {
		have = m.functions[n-len(m.imports)].kind
	}
	return have == kind || m.typeCodes[have] == m.typeCodes[kind]
}

// Has says whether a module exports a function that takes and returns this many values.
func (m *Module) Has(name string, params, results int) bool {
	e, ok := m.exports[name]
	return ok && e.kind == kindFunction && m.function(e.index) == signature{params, results}
}

// HasMemory says whether a module lets others read its memory, under this name.
func (m *Module) HasMemory(name string) bool {
	e, ok := m.exports[name]
	return ok && e.kind == kindMemory
}

// Imports returns the functions that a module needs from outside, like "env.print".
func (m *Module) Imports() []string {
	var list []string
	for _, in := range m.imports {
		list = append(list, in.module+"."+in.name)
	}
	return list
}

func little32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

func little64(b []byte) uint64 { return uint64(little32(b)) | uint64(little32(b[4:]))<<32 }
