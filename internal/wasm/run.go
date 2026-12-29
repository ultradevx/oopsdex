package wasm

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"
)

// Limits says how much a program may use, and what it gets from outside.
type Limits struct {
	Memory int // bytes, at most 4 GB
	Steps  int // instructions for each call from outside. Copying a lot counts as more than one
	Import func(module, name string) Function
}

// Function is something that a program can call outside of its sandbox.
type Function struct {
	Params, Results int
	// Call gets the parameters, and writes its results to the start of values.
	Call func(in *Instance, values []uint64) error
}

// Instance is a program that runs. It can only be used by one goroutine at a time.
type Instance struct {
	Memory  []byte
	module  *Module
	limits  Limits
	imports []Function
	globals []uint64
	tables  [][]uint64
	stack   []uint64
	steps   int
	depth   int

	noData, noElements []bool // the parts that the program doesn't need anymore
}

const (
	maxDepth = 5000    // of functions that call each other
	maxStack = 1 << 20 // values
	// A crossed limit of the time or memory isn't a mistake in the file.
	tooLong = trap("it ran for too long")
	tooDeep = trap("its functions call each other too often, maybe without an end")
)

// trap is why a program stopped. The interpreter panics with it, and Call returns it.
type trap string

func (t trap) Error() string { return string(t) }

// Start gives a program its memory and runs its start function.
func (m *Module) Start(limits Limits) (in *Instance, err error) {
	in = &Instance{module: m, limits: limits, steps: limits.Steps, stack: make([]uint64, 1<<10)}
	defer in.recover(&err)
	for _, wanted := range m.imports {
		f := limits.Import(wanted.module, wanted.name)
		if f.Call == nil {
			return nil, fmt.Errorf("it wants the function %s.%s from outside, but Oopsdex doesn't have that", short(wanted.module), short(wanted.name))
		}
		if wanted.signature != (signature{f.Params, f.Results}) {
			return nil, fmt.Errorf("it wants the function %s.%s with other parameters", short(wanted.module), short(wanted.name))
		}
		in.imports = append(in.imports, f)
	}
	if m.memory != nil {
		size := int(m.memory.min) * pageSize
		if size > limits.Memory {
			return nil, fmt.Errorf("it needs %d MB of memory, but a plugin can only have %d", size>>20, limits.Memory>>20)
		}
		in.Memory = make([]byte, size)
	}
	for _, g := range m.globals {
		in.globals = append(in.globals, in.value(g.value))
	}
	entries := 0
	for _, t := range m.tables {
		if entries += int(t.min); entries > maxTable {
			return nil, errors.New("its tables are too large")
		}
		in.tables = append(in.tables, make([]uint64, t.min))
	}
	in.noData = make([]bool, len(m.data))
	in.noElements = make([]bool, len(m.elements))
	for i, s := range m.elements {
		in.noElements[i] = s.mode == declared
		if s.mode == active {
			in.fillTable(s.table, uint32(in.value(s.offset)), i, 0, uint32(len(s.refs)))
		}
	}
	for _, s := range m.data {
		if s.mode == active {
			at := uint32(in.value(s.offset))
			copy(in.part(at, uint32(len(s.bytes))), s.bytes)
		}
	}
	if m.start >= 0 {
		in.call(m.start, 0)
	}
	return in, nil
}

// recover turns the panic of a trap into an error.
func (in *Instance) recover(err *error) {
	switch problem := recover().(type) {
	case nil:
	case trap:
		*err = problem
	case error: // from a function outside
		if stop, ok := problem.(stopped); ok {
			*err = stop.error
			return
		}
		panic(problem)
	default:
		panic(problem)
	}
}

type stopped struct{ error }

func (in *Instance) value(e expression) uint64 {
	switch {
	case e.global >= 0:
		return in.globals[e.global]
	case e.function >= 0:
		return uint64(e.function) + 1
	}
	return e.value
}

// Call runs an exported function. After an error, the program can't be used anymore, because its
// memory can have anything in it.
func (in *Instance) Call(name string, params ...uint64) (result uint64, err error) {
	e, ok := in.module.exports[name]
	if !ok || e.kind != kindFunction {
		return 0, fmt.Errorf("it has no function %q", name)
	}
	s := in.module.function(e.index)
	if s.params != len(params) {
		return 0, fmt.Errorf("its function %q needs %d parameters, not %d", name, s.params, len(params))
	}
	defer in.recover(&err)
	in.steps, in.depth = in.limits.Steps, 0
	in.grow(max(s.params, s.results) + 1)
	copy(in.stack, params)
	in.call(e.index, 0)
	if s.results > 0 {
		result = in.stack[0]
	}
	return result, nil
}

// Used says how many steps the last call needed.
func (in *Instance) Used() int { return in.limits.Steps - in.steps }

// Read gives a part of the memory, or false if it isn't there.
func (in *Instance) Read(at, size uint32) ([]byte, bool) {
	if uint64(at)+uint64(size) > uint64(len(in.Memory)) {
		return nil, false
	}
	return in.Memory[at : at+size : at+size], true
}

func (in *Instance) part(at, size uint32) []byte {
	b, ok := in.Read(at, size)
	if !ok {
		panic(outside)
	}
	return b
}

const outside = trap("it used memory that it doesn't have")

// charge counts work that is more than one step.
func (in *Instance) charge(steps int) {
	if in.steps -= steps; in.steps < 0 {
		panic(tooLong)
	}
}

func (in *Instance) grow(size int) {
	if size <= len(in.stack) {
		return
	}
	if size > maxStack {
		panic(tooDeep)
	}
	in.stack = append(in.stack, make([]uint64, max(size, min(2*len(in.stack), maxStack))-len(in.stack))...)
}

// call runs a function whose parameters start at base in the stack. Its results are there after it.
func (in *Instance) call(n, base int) {
	if n < len(in.imports) {
		f := in.imports[n]
		in.grow(base + max(f.Params, f.Results))
		if err := f.Call(in, in.stack[base:base+max(f.Params, f.Results)]); err != nil {
			panic(stopped{err})
		}
		in.charge(1)
		return
	}
	if in.depth++; in.depth > maxDepth {
		panic(tooDeep)
	}
	f := in.module.functions[n-len(in.imports)]
	in.charge(1 + f.locals/8)
	in.grow(base + f.height)
	in.run(f, base)
	in.depth--
}

func (in *Instance) callTable(table uint32, at uint32, kind uint32, base int) {
	if uint64(at) >= uint64(len(in.tables[table])) {
		panic(trap("it called a function that isn't there"))
	}
	ref := in.tables[table][at]
	if ref == 0 {
		panic(trap("it called a function that isn't there"))
	}
	// A module with wrong types can put any number here, also one that is negative as an int.
	n := ref - 1
	if n >= uint64(len(in.imports)+len(in.module.functions)) || !in.module.same(int(n), int(kind)) {
		panic(trap("it called a function in the wrong way"))
	}
	in.call(int(n), base)
}

func f32(v uint64) float32 { return math.Float32frombits(uint32(v)) }
func f64(v uint64) float64 { return math.Float64frombits(v) }
func u32(f float32) uint64 { return uint64(math.Float32bits(f)) }
func u64(f float64) uint64 { return math.Float64bits(f) }

const nan = 0x7ff8000000000000 // math.NaN() has one more bit

// least and most are like min and max, but there is only one NaN. In Go, it is different on each
// processor.
func least[F float32 | float64](a, b F) F {
	if a != a || b != b {
		return F(math.Float64frombits(nan))
	}
	return min(a, b)
}

func most[F float32 | float64](a, b F) F {
	if a != a || b != b {
		return F(math.Float64frombits(nan))
	}
	return max(a, b)
}

func bit(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

// whole turns a float into an integer from low to below high, or stops the program.
func whole(f, low, high float64) float64 {
	if f != f {
		panic(trap("it made an integer of something that isn't a number"))
	}
	if f = math.Trunc(f); f < low || f >= high {
		panic(trap("a number was too large for an integer"))
	}
	return f
}

func unsigned64(f float64) uint64 {
	if f >= 1<<63 {
		return uint64(int64(f-1<<63)) + 1<<63
	}
	return uint64(int64(f))
}

// near turns a float into the nearest integer that there is, without stopping the program.
func near(f float64, bits int, signed bool) uint64 {
	low, high := 0.0, math.Ldexp(1, bits)
	least, most := uint64(0), uint64(1)<<bits-1
	if signed {
		low, high = -high/2, high/2
		most >>= 1
		least = ^most
	}
	switch f = math.Trunc(f); {
	case f != f:
		return 0
	case f < low:
		most = least
		fallthrough
	case f >= high:
		if bits == 32 {
			return uint64(uint32(most))
		}
		return most
	case signed && bits == 32:
		return uint64(uint32(int32(f)))
	case signed:
		return uint64(int64(f))
	}
	return unsigned64(f)
}

func divide32(a, b int32) uint64 {
	if b == 0 {
		panic(byZero)
	}
	if a == math.MinInt32 && b == -1 {
		panic(trap("a number was too large for an integer"))
	}
	return uint64(uint32(a / b))
}

func divide64(a, b int64) uint64 {
	if b == 0 {
		panic(byZero)
	}
	if a == math.MinInt64 && b == -1 {
		panic(trap("a number was too large for an integer"))
	}
	return uint64(a / b)
}

const byZero = trap("it divided by zero")

func notZero(b uint64) uint64 {
	if b == 0 {
		panic(byZero)
	}
	return b
}

var little = binary.LittleEndian

// run is the interpreter. base is where the values of the function start in the stack: first its
// parameters, then its other variables, then what it calculates with.
func (in *Instance) run(f *function, base int) {
	s := in.stack[base : base+f.height]
	clear(s[f.signature.params:f.locals])
	mem := in.Memory
	code := f.code
	steps := in.steps
	sp := f.locals // the next free place in s
	pc := 0
	for {
		if steps--; steps < 0 {
			panic(tooLong)
		}
		i := &code[pc]
		pc++
		switch i.op {
		case 0x00:
			panic(trap("it stopped itself, because something went wrong in it"))
		case opJumpIfNot:
			if sp--; uint32(s[sp]) != 0 {
				continue
			}
			sp = int(i.b)
			pc = int(i.a)
		case opJumpIf:
			if sp--; uint32(s[sp]) == 0 {
				continue
			}
			if n := int(i.n); n > 0 && sp-n != int(i.b) {
				copy(s[i.b:], s[sp-n:sp])
				steps -= n / 8
			}
			sp = int(i.b) + int(i.n)
			pc = int(i.a)
		case opJump, opJumpTable:
			if i.op == opJumpTable {
				sp--
				table := f.tables[i.a]
				i = &table[min(uint64(uint32(s[sp])), uint64(len(table)-1))]
			}
			if n := int(i.n); n > 0 && sp-n != int(i.b) {
				copy(s[i.b:], s[sp-n:sp])
				steps -= n / 8
			}
			sp = int(i.b) + int(i.n)
			pc = int(i.a)
		case opReturn:
			n := f.signature.results
			if n > len(s) { // a function without variables can have more results than values
				in.grow(base + n)
				s = in.stack[base : base+n]
			}
			copy(s, s[sp-n:sp])
			in.steps = steps - n/8
			return
		case opLocalLocal:
			s[sp] = s[i.a]
			s[sp+1] = s[i.b]
			sp += 2
		case opLocalConst:
			s[sp] = s[i.a]
			s[sp+1] = i.b
			sp += 2
		case 0x10, 0x11: // call and call_indirect
			in.steps = steps
			if i.op == 0x10 {
				callee := in.module.function(int(i.a))
				sp -= callee.params
				in.call(int(i.a), base+sp)
				sp += callee.results
			} else {
				callee := in.module.types[i.a]
				sp -= callee.params + 1
				in.callTable(uint32(i.b), uint32(s[sp+callee.params]), i.a, base+sp)
				sp += callee.results
			}
			steps = in.steps
			mem = in.Memory
			s = in.stack[base : base+f.height]
		case 0x1a: // drop
			sp--
		case 0x1b: // select
			sp -= 2
			if uint32(s[sp+1]) == 0 {
				s[sp-1] = s[sp]
			}
		case 0x20: // local.get
			s[sp] = s[i.a]
			sp++
		case 0x21: // local.set
			sp--
			s[i.a] = s[sp]
		case 0x22: // local.tee
			s[i.a] = s[sp-1]
		case 0x23: // global.get
			s[sp] = in.globals[i.a]
			sp++
		case 0x24: // global.set
			sp--
			in.globals[i.a] = s[sp]
		case 0x25: // table.get
			table := in.tables[i.a]
			if uint64(uint32(s[sp-1])) >= uint64(len(table)) {
				panic(outsideTable)
			}
			s[sp-1] = table[uint32(s[sp-1])]
		case 0x26: // table.set
			sp -= 2
			table := in.tables[i.a]
			if uint64(uint32(s[sp])) >= uint64(len(table)) {
				panic(outsideTable)
			}
			table[uint32(s[sp])] = s[sp+1]
		case 0x3f: // memory.size
			s[sp] = uint64(len(mem) / pageSize)
			sp++
		case 0x40: // memory.grow
			in.steps = steps
			s[sp-1] = in.growMemory(uint32(s[sp-1]))
			steps = in.steps
			mem = in.Memory
		case 0x41: // all constants
			s[sp] = i.b
			sp++
		case 0x28, 0x2a, 0x35: // load
			at := uint64(uint32(s[sp-1])) + i.b
			if at+4 > uint64(len(mem)) {
				panic(outside)
			}
			s[sp-1] = uint64(little.Uint32(mem[at : at+4]))
		case 0x29, 0x2b: // load
			at := uint64(uint32(s[sp-1])) + i.b
			if at+8 > uint64(len(mem)) {
				panic(outside)
			}
			s[sp-1] = little.Uint64(mem[at : at+8])
		case 0x2c: // load
			at := uint64(uint32(s[sp-1])) + i.b
			if at+1 > uint64(len(mem)) {
				panic(outside)
			}
			s[sp-1] = uint64(uint32(int8(mem[at])))
		case 0x2d, 0x31: // load
			at := uint64(uint32(s[sp-1])) + i.b
			if at+1 > uint64(len(mem)) {
				panic(outside)
			}
			s[sp-1] = uint64(mem[at])
		case 0x2e: // load
			at := uint64(uint32(s[sp-1])) + i.b
			if at+2 > uint64(len(mem)) {
				panic(outside)
			}
			s[sp-1] = uint64(uint32(int16(little.Uint16(mem[at : at+2]))))
		case 0x2f, 0x33: // load
			at := uint64(uint32(s[sp-1])) + i.b
			if at+2 > uint64(len(mem)) {
				panic(outside)
			}
			s[sp-1] = uint64(little.Uint16(mem[at : at+2]))
		case 0x30: // load
			at := uint64(uint32(s[sp-1])) + i.b
			if at+1 > uint64(len(mem)) {
				panic(outside)
			}
			s[sp-1] = uint64(int8(mem[at]))
		case 0x32: // load
			at := uint64(uint32(s[sp-1])) + i.b
			if at+2 > uint64(len(mem)) {
				panic(outside)
			}
			s[sp-1] = uint64(int16(little.Uint16(mem[at : at+2])))
		case 0x34: // load
			at := uint64(uint32(s[sp-1])) + i.b
			if at+4 > uint64(len(mem)) {
				panic(outside)
			}
			s[sp-1] = uint64(int32(little.Uint32(mem[at : at+4])))
		case 0x36, 0x38, 0x3e: // store
			sp -= 2
			at := uint64(uint32(s[sp])) + i.b
			if at+4 > uint64(len(mem)) {
				panic(outside)
			}
			little.PutUint32(mem[at:at+4], uint32(s[sp+1]))
		case 0x37, 0x39: // store
			sp -= 2
			at := uint64(uint32(s[sp])) + i.b
			if at+8 > uint64(len(mem)) {
				panic(outside)
			}
			little.PutUint64(mem[at:at+8], s[sp+1])
		case 0x3a, 0x3c: // store
			sp -= 2
			at := uint64(uint32(s[sp])) + i.b
			if at+1 > uint64(len(mem)) {
				panic(outside)
			}
			mem[at] = byte(s[sp+1])
		case 0x3b, 0x3d: // store
			sp -= 2
			at := uint64(uint32(s[sp])) + i.b
			if at+2 > uint64(len(mem)) {
				panic(outside)
			}
			little.PutUint16(mem[at:at+2], uint16(s[sp+1]))
		case 0x45: // i32.eqz
			a := s[sp-1]
			s[sp-1] = bit(uint32(a) == 0)
		case 0x46: // i32.eq
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(uint32(a) == uint32(b))
		case 0x47: // i32.ne
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(uint32(a) != uint32(b))
		case 0x48: // i32.lt_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(int32(a) < int32(b))
		case 0x49: // i32.lt_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(uint32(a) < uint32(b))
		case 0x4a: // i32.gt_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(int32(a) > int32(b))
		case 0x4b: // i32.gt_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(uint32(a) > uint32(b))
		case 0x4c: // i32.le_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(int32(a) <= int32(b))
		case 0x4d: // i32.le_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(uint32(a) <= uint32(b))
		case 0x4e: // i32.ge_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(int32(a) >= int32(b))
		case 0x4f: // i32.ge_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(uint32(a) >= uint32(b))
		case 0x50: // i64.eqz
			a := s[sp-1]
			s[sp-1] = bit(a == 0)
		case 0x51: // i64.eq
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(a == b)
		case 0x52: // i64.ne
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(a != b)
		case 0x53: // i64.lt_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(int64(a) < int64(b))
		case 0x54: // i64.lt_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(a < b)
		case 0x55: // i64.gt_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(int64(a) > int64(b))
		case 0x56: // i64.gt_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(a > b)
		case 0x57: // i64.le_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(int64(a) <= int64(b))
		case 0x58: // i64.le_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(a <= b)
		case 0x59: // i64.ge_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(int64(a) >= int64(b))
		case 0x5a: // i64.ge_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(a >= b)
		case 0x5b: // f32.eq
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f32(a) == f32(b))
		case 0x5c: // f32.ne
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f32(a) != f32(b))
		case 0x5d: // f32.lt
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f32(a) < f32(b))
		case 0x5e: // f32.gt
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f32(a) > f32(b))
		case 0x5f: // f32.le
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f32(a) <= f32(b))
		case 0x60: // f32.ge
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f32(a) >= f32(b))
		case 0x61: // f64.eq
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f64(a) == f64(b))
		case 0x62: // f64.ne
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f64(a) != f64(b))
		case 0x63: // f64.lt
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f64(a) < f64(b))
		case 0x64: // f64.gt
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f64(a) > f64(b))
		case 0x65: // f64.le
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f64(a) <= f64(b))
		case 0x66: // f64.ge
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bit(f64(a) >= f64(b))
		case 0x67: // i32.clz
			a := s[sp-1]
			s[sp-1] = uint64(bits.LeadingZeros32(uint32(a)))
		case 0x68: // i32.ctz
			a := s[sp-1]
			s[sp-1] = uint64(bits.TrailingZeros32(uint32(a)))
		case 0x69: // i32.popcnt
			a := s[sp-1]
			s[sp-1] = uint64(bits.OnesCount32(uint32(a)))
		case 0x6a: // i32.add
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(uint32(a) + uint32(b))
		case 0x6b: // i32.sub
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(uint32(a) - uint32(b))
		case 0x6c: // i32.mul
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(uint32(a) * uint32(b))
		case 0x6d: // i32.div_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = divide32(int32(a), int32(b))
		case 0x6e: // i32.div_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(uint32(a) / uint32(notZero(b)))
		case 0x6f: // i32.rem_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(uint32(int64(int32(a)) % int64(int32(notZero(b)))))
		case 0x70: // i32.rem_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(uint32(a) % uint32(notZero(b)))
		case 0x71: // i32.and
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a & b
		case 0x72: // i32.or
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a | b
		case 0x73: // i32.xor
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a ^ b
		case 0x74: // i32.shl
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(uint32(a) << (b & 31))
		case 0x75: // i32.shr_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(uint32(int32(a) >> (b & 31)))
		case 0x76: // i32.shr_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(uint32(a) >> (b & 31))
		case 0x77: // i32.rotl
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(bits.RotateLeft32(uint32(a), int(b&31)))
		case 0x78: // i32.rotr
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(bits.RotateLeft32(uint32(a), -int(b&31)))
		case 0x79: // i64.clz
			a := s[sp-1]
			s[sp-1] = uint64(bits.LeadingZeros64(a))
		case 0x7a: // i64.ctz
			a := s[sp-1]
			s[sp-1] = uint64(bits.TrailingZeros64(a))
		case 0x7b: // i64.popcnt
			a := s[sp-1]
			s[sp-1] = uint64(bits.OnesCount64(a))
		case 0x7c: // i64.add
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a + b
		case 0x7d: // i64.sub
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a - b
		case 0x7e: // i64.mul
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a * b
		case 0x7f: // i64.div_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = divide64(int64(a), int64(b))
		case 0x80: // i64.div_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a / notZero(b)
		case 0x81: // i64.rem_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = rest(int64(a), int64(b))
		case 0x82: // i64.rem_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a % notZero(b)
		case 0x83: // i64.and
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a & b
		case 0x84: // i64.or
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a | b
		case 0x85: // i64.xor
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a ^ b
		case 0x86: // i64.shl
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a << (b & 63)
		case 0x87: // i64.shr_s
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = uint64(int64(a) >> (b & 63))
		case 0x88: // i64.shr_u
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a >> (b & 63)
		case 0x89: // i64.rotl
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bits.RotateLeft64(a, int(b&63))
		case 0x8a: // i64.rotr
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = bits.RotateLeft64(a, -int(b&63))
		case 0x8b: // f32.abs
			a := s[sp-1]
			s[sp-1] = a &^ (1 << 31)
		case 0x8c: // f32.neg
			a := s[sp-1]
			s[sp-1] = a ^ 1<<31
		case 0x8d: // f32.ceil
			a := s[sp-1]
			s[sp-1] = u32(float32(math.Ceil(float64(f32(a)))))
		case 0x8e: // f32.floor
			a := s[sp-1]
			s[sp-1] = u32(float32(math.Floor(float64(f32(a)))))
		case 0x8f: // f32.trunc
			a := s[sp-1]
			s[sp-1] = u32(float32(math.Trunc(float64(f32(a)))))
		case 0x90: // f32.nearest
			a := s[sp-1]
			s[sp-1] = u32(float32(math.RoundToEven(float64(f32(a)))))
		case 0x91: // f32.sqrt
			a := s[sp-1]
			s[sp-1] = u32(float32(math.Sqrt(float64(f32(a)))))
		case 0x92: // f32.add
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u32(f32(a) + f32(b))
		case 0x93: // f32.sub
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u32(f32(a) - f32(b))
		case 0x94: // f32.mul
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u32(f32(a) * f32(b))
		case 0x95: // f32.div
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u32(f32(a) / f32(b))
		case 0x96: // f32.min
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u32(least(f32(a), f32(b)))
		case 0x97: // f32.max
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u32(most(f32(a), f32(b)))
		case 0x98: // f32.copysign
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a&^(1<<31) | b&(1<<31)
		case 0x99: // f64.abs
			a := s[sp-1]
			s[sp-1] = a &^ (1 << 63)
		case 0x9a: // f64.neg
			a := s[sp-1]
			s[sp-1] = a ^ 1<<63
		case 0x9b: // f64.ceil
			a := s[sp-1]
			s[sp-1] = u64(math.Ceil(f64(a)))
		case 0x9c: // f64.floor
			a := s[sp-1]
			s[sp-1] = u64(math.Floor(f64(a)))
		case 0x9d: // f64.trunc
			a := s[sp-1]
			s[sp-1] = u64(math.Trunc(f64(a)))
		case 0x9e: // f64.nearest
			a := s[sp-1]
			s[sp-1] = u64(math.RoundToEven(f64(a)))
		case 0x9f: // f64.sqrt
			a := s[sp-1]
			s[sp-1] = u64(math.Sqrt(f64(a)))
		case 0xa0: // f64.add
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u64(f64(a) + f64(b))
		case 0xa1: // f64.sub
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u64(f64(a) - f64(b))
		case 0xa2: // f64.mul
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u64(f64(a) * f64(b))
		case 0xa3: // f64.div
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u64(f64(a) / f64(b))
		case 0xa4: // f64.min
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u64(least(f64(a), f64(b)))
		case 0xa5: // f64.max
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = u64(most(f64(a), f64(b)))
		case 0xa6: // f64.copysign
			sp--
			a, b := s[sp-1], s[sp]
			s[sp-1] = a&^(1<<63) | b&(1<<63)
		case 0xa7: // i32.wrap_i64
			a := s[sp-1]
			s[sp-1] = uint64(uint32(a))
		case 0xa8: // i32.trunc_f32_s
			a := s[sp-1]
			s[sp-1] = uint64(uint32(int32(whole(float64(f32(a)), -1<<31, 1<<31))))
		case 0xa9: // i32.trunc_f32_u
			a := s[sp-1]
			s[sp-1] = uint64(whole(float64(f32(a)), 0, 1<<32))
		case 0xaa: // i32.trunc_f64_s
			a := s[sp-1]
			s[sp-1] = uint64(uint32(int32(whole(f64(a), -1<<31, 1<<31))))
		case 0xab: // i32.trunc_f64_u
			a := s[sp-1]
			s[sp-1] = uint64(whole(f64(a), 0, 1<<32))
		case 0xac: // i64.extend_i32_s
			a := s[sp-1]
			s[sp-1] = uint64(int32(a))
		case 0xad: // i64.extend_i32_u
			a := s[sp-1]
			s[sp-1] = uint64(uint32(a))
		case 0xae: // i64.trunc_f32_s
			a := s[sp-1]
			s[sp-1] = uint64(int64(whole(float64(f32(a)), -1<<63, 1<<63)))
		case 0xaf: // i64.trunc_f32_u
			a := s[sp-1]
			s[sp-1] = unsigned64(whole(float64(f32(a)), 0, 1<<64))
		case 0xb0: // i64.trunc_f64_s
			a := s[sp-1]
			s[sp-1] = uint64(int64(whole(f64(a), -1<<63, 1<<63)))
		case 0xb1: // i64.trunc_f64_u
			a := s[sp-1]
			s[sp-1] = unsigned64(whole(f64(a), 0, 1<<64))
		case 0xb2: // f32.convert_i32_s
			a := s[sp-1]
			s[sp-1] = u32(float32(int32(a)))
		case 0xb3: // f32.convert_i32_u
			a := s[sp-1]
			s[sp-1] = u32(float32(uint32(a)))
		case 0xb4: // f32.convert_i64_s
			a := s[sp-1]
			s[sp-1] = u32(float32(int64(a)))
		case 0xb5: // f32.convert_i64_u
			a := s[sp-1]
			s[sp-1] = u32(float32(a))
		case 0xb6: // f32.demote_f64
			a := s[sp-1]
			s[sp-1] = u32(float32(f64(a)))
		case 0xb7: // f64.convert_i32_s
			a := s[sp-1]
			s[sp-1] = u64(float64(int32(a)))
		case 0xb8: // f64.convert_i32_u
			a := s[sp-1]
			s[sp-1] = u64(float64(uint32(a)))
		case 0xb9: // f64.convert_i64_s
			a := s[sp-1]
			s[sp-1] = u64(float64(int64(a)))
		case 0xba: // f64.convert_i64_u
			a := s[sp-1]
			s[sp-1] = u64(float64(a))
		case 0xbb: // f64.promote_f32
			a := s[sp-1]
			s[sp-1] = u64(float64(f32(a)))
		case 0xc0: // i32.extend8_s
			a := s[sp-1]
			s[sp-1] = uint64(uint32(int8(a)))
		case 0xc1: // i32.extend16_s
			a := s[sp-1]
			s[sp-1] = uint64(uint32(int16(a)))
		case 0xc2: // i64.extend8_s
			a := s[sp-1]
			s[sp-1] = uint64(int8(a))
		case 0xc3: // i64.extend16_s
			a := s[sp-1]
			s[sp-1] = uint64(int16(a))
		case 0xc4: // i64.extend32_s
			a := s[sp-1]
			s[sp-1] = uint64(int32(a))
		case 0xbc, 0xbd, 0xbe, 0xbf: // reinterpret: a value has no type here
		case 0x200: // i32.trunc_sat_f32_s
			a := s[sp-1]
			s[sp-1] = near(float64(f32(a)), 32, true)
		case 0x201: // i32.trunc_sat_f32_u
			a := s[sp-1]
			s[sp-1] = near(float64(f32(a)), 32, false)
		case 0x202: // i32.trunc_sat_f64_s
			a := s[sp-1]
			s[sp-1] = near(f64(a), 32, true)
		case 0x203: // i32.trunc_sat_f64_u
			a := s[sp-1]
			s[sp-1] = near(f64(a), 32, false)
		case 0x204: // i64.trunc_sat_f32_s
			a := s[sp-1]
			s[sp-1] = near(float64(f32(a)), 64, true)
		case 0x205: // i64.trunc_sat_f32_u
			a := s[sp-1]
			s[sp-1] = near(float64(f32(a)), 64, false)
		case 0x206: // i64.trunc_sat_f64_s
			a := s[sp-1]
			s[sp-1] = near(f64(a), 64, true)
		case 0x207: // i64.trunc_sat_f64_u
			a := s[sp-1]
			s[sp-1] = near(f64(a), 64, false)
		default:
			in.steps = steps
			sp += in.bulk(i, s[max(sp-3, 0):], sp-max(sp-3, 0))
			steps = in.steps
		}
	}
}

func rest(a, b int64) uint64 {
	if b == 0 {
		panic(byZero)
	}
	if b == -1 {
		return 0 // also for the smallest number, where some processors stop
	}
	return uint64(a % b)
}

const outsideTable = trap("it used a place in a table that isn't there")

func (in *Instance) growMemory(pages uint32) uint64 {
	before := len(in.Memory) / pageSize
	most := min(uint64(in.module.memory.max), uint64(in.limits.Memory/pageSize))
	if uint64(before)+uint64(pages) > most {
		return math.MaxUint32
	}
	in.charge(int(pages) * pageSize / 16)
	in.Memory = append(in.Memory, make([]byte, int(pages)*pageSize)...)
	return uint64(before)
}

// bulk runs the instructions for many bytes or many places of a table. The last n values are at
// the start of v. It returns how many values there are more than before.
func (in *Instance) bulk(i *instruction, v []uint64, n int) int {
	three := func() (a, b, c uint32) {
		in.charge(int(uint32(v[n-1]) / 16))
		return uint32(v[n-3]), uint32(v[n-2]), uint32(v[n-1])
	}
	switch i.op {
	case 0x208: // memory.init
		to, from, size := three()
		if uint64(from)+uint64(size) > uint64(len(in.data(i.a))) {
			panic(outside)
		}
		copy(in.part(to, size), in.data(i.a)[from:])
	case 0x209: // data.drop
		in.noData[i.a] = true
		return 0
	case 0x20a: // memory.copy
		to, from, size := three()
		target := in.part(to, size)
		copy(target, in.part(from, size))
	case 0x20b: // memory.fill
		to, value, size := three()
		part := in.part(to, size)
		for j := range part {
			part[j] = byte(value)
		}
	case 0x20c: // table.init
		to, from, size := three()
		in.fillTable(int(i.b), to, int(i.a), from, size)
	case 0x20d: // elem.drop
		in.noElements[i.a] = true
		return 0
	case 0x20e: // table.copy
		to, from, size := three()
		target, source := in.tables[i.a], in.tables[i.b]
		if uint64(to)+uint64(size) > uint64(len(target)) || uint64(from)+uint64(size) > uint64(len(source)) {
			panic(outsideTable)
		}
		copy(target[to:], source[from:from+size])
	case 0x20f: // table.grow
		more, table := uint32(v[n-1]), in.tables[i.a]
		entries := uint64(more)
		for _, t := range in.tables {
			entries += uint64(len(t))
		}
		if entries > maxTable || uint64(len(table))+uint64(more) > uint64(in.module.tables[i.a].max) {
			v[n-2] = math.MaxUint32
			return -1
		}
		in.charge(int(more))
		value := v[n-2]
		v[n-2] = uint64(len(table))
		for range more {
			table = append(table, value)
		}
		in.tables[i.a] = table
		return -1
	case 0x210: // table.size
		v[n] = uint64(len(in.tables[i.a]))
		return 1
	case 0x211: // table.fill
		at, _, size := three()
		if table := in.tables[i.a]; uint64(at)+uint64(size) > uint64(len(table)) {
			panic(outsideTable)
		}
		for j := range size {
			in.tables[i.a][at+j] = v[n-2]
		}
	}
	return -3
}

func (in *Instance) data(n uint32) []byte {
	if in.noData[n] || in.module.data[n].mode == active {
		return nil
	}
	return in.module.data[n].bytes
}

func (in *Instance) fillTable(table int, to uint32, element int, from, size uint32) {
	refs := in.module.elements[element].refs
	if in.noElements[element] {
		refs = nil
	}
	target := in.tables[table]
	if uint64(from)+uint64(size) > uint64(len(refs)) || uint64(to)+uint64(size) > uint64(len(target)) {
		panic(outsideTable)
	}
	for j := range size {
		ref := refs[from+j]
		if ref >= inGlobal {
			ref = in.globals[ref-inGlobal]
		}
		target[to+j] = ref
	}
	if in.module.elements[element].mode != passive {
		in.noElements[element] = true
	}
}
