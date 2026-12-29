package wasm

// instruction is one step of a function. Most are the same as in the file. Jumps know where they
// go, so nothing has to be searched while a program runs.
type instruction struct {
	op uint16
	n  uint16 // for a jump: how many values it takes along
	a  uint32 // a number of something, or where a jump goes
	b  uint64 // a value, where in the memory, or how many values are left after a jump
}

// These replace the instructions for blocks, which don't do anything by themselves.
const (
	opJump       = 0x100 + iota
	opJumpIf     // if the last value isn't 0
	opJumpIfNot  // if it is 0
	opJumpTable  // a is the number of the list in function.tables
	opReturn     // also at the end of a function
	opLocalConst // a common pair: a is the local, b the number that follows
	opLocalLocal // two locals, one after the other
)

type function struct {
	signature signature
	kind      int // the number of its type
	locals    int // with the parameters
	height    int // the most values that it needs, with the locals
	code      []instruction
	tables    [][]instruction // the jumps of each opJumpTable
}

// block is a part of a function between "block", "loop" or "if" and its "end".
type block struct {
	op         byte
	signature  signature
	height     int // values before it, without its parameters
	start      int // where a loop begins
	dead       bool
	otherwise  int      // the jump of an "if" to its "else", or -1
	jumps      []int    // the jumps to its end
	tableJumps [][2]int // the same in tables
}

type compiler struct {
	*reader
	m      *Module
	f      *function
	blocks []block
	height int
	fixed  int // code before this can't be changed, because a jump goes there
}

// compile prepares the code of a function, and checks that it never uses more values than there
// are.
func (m *Module) compile(f *function, code []byte) {
	c := &compiler{reader: &reader{data: code}, m: m, f: f}
	f.locals = f.signature.params
	for range c.count() {
		n := c.u32()
		if n > maxLocals || f.locals+int(n) > maxLocals {
			fail("a function has too many variables")
		}
		if f.locals += int(n); !isType(c.byte()) {
			fail("a type is unknown")
		}
	}
	c.f.code = make([]instruction, 0, len(code)/2)
	c.blocks = []block{{op: 0x02, signature: signature{0, f.signature.results}, otherwise: -1}}
	for len(c.blocks) > 0 {
		c.instruction(c.byte())
	}
	if c.at != len(c.data) {
		fail("a function goes on after its end")
	}
	c.emit(instruction{op: opReturn})
	f.height += f.locals
}

func (c *compiler) emit(i instruction) { c.f.code = append(c.f.code, i) }

func (c *compiler) here() uint32 {
	c.fixed = len(c.f.code)
	return uint32(c.fixed)
}

func (c *compiler) top() *block { return &c.blocks[len(c.blocks)-1] }

// use takes values and gives others.
func (c *compiler) use(takes, gives int) {
	b := c.top()
	if c.height-takes < b.height {
		if !b.dead {
			fail("an instruction needs more values than there are")
		}
		c.height = b.height + takes // code that never runs can have any values
	}
	c.height += gives - takes
	c.f.height = max(c.f.height, c.height)
}

// never says that the code up to the end of the block can't be reached.
func (c *compiler) never() {
	c.height = c.top().height
	c.top().dead = true
}

func (c *compiler) blockType() signature {
	n := c.signed(33)
	switch {
	case n == -64:
		return signature{}
	case n < 0:
		if !isType(byte(n & 0x7f)) {
			fail("a type is unknown")
		}
		return signature{0, 1}
	}
	return c.m.signature(int(n))
}

// jump prepares a jump out of this many blocks.
func (c *compiler) jump(op uint16, depth uint32, inTable int) instruction {
	if uint64(depth) >= uint64(len(c.blocks)) {
		fail("a jump goes out of the function")
	}
	b := &c.blocks[len(c.blocks)-1-int(depth)]
	takes := b.signature.results
	if b.op == 0x03 {
		takes = b.signature.params
	}
	i := instruction{op: op, n: uint16(takes), a: uint32(b.start), b: uint64(c.f.locals + b.height)}
	if b.op != 0x03 {
		if inTable >= 0 {
			b.tableJumps = append(b.tableJumps, [2]int{len(c.f.tables) - 1, inTable})
		} else {
			b.jumps = append(b.jumps, len(c.f.code))
		}
	}
	return i
}

func (c *compiler) begin(op byte) {
	if op == 0x04 {
		c.use(1, 0)
	}
	s := c.blockType()
	c.use(s.params, 0)
	b := block{op: op, signature: s, height: c.height, otherwise: -1}
	switch op {
	case 0x03:
		b.start = int(c.here())
	case 0x04:
		b.otherwise = len(c.f.code)
		c.emit(instruction{op: opJumpIfNot, b: uint64(c.f.locals + c.height + s.params)})
	}
	if len(c.blocks) == maxBlocks {
		fail("a function has too many blocks inside of each other")
	}
	c.blocks = append(c.blocks, b)
	c.use(0, s.params)
}

// close checks the values at the end of a block.
func (c *compiler) close() {
	b := c.top()
	c.use(b.signature.results, b.signature.results)
	if c.height != b.height+b.signature.results {
		fail("a block has more values at its end than it says")
	}
}

func (c *compiler) instruction(op byte) {
	switch {
	case op >= 0x45 && op <= 0xc4:
		c.calculate(op)
		return
	case op >= 0x28 && op <= 0x3e:
		c.memory()
		if align := c.u32(); align > 3 {
			fail("an access to the memory has an unknown form")
		}
		if op <= 0x35 {
			c.use(1, 1)
		} else {
			c.use(2, 0)
		}
		c.emit(instruction{op: uint16(op), b: uint64(c.u32())})
		return
	}
	switch op {
	case 0x00: // unreachable
		c.emit(instruction{op: uint16(op)})
		c.never()
	case 0x01: // nop
	case 0x02, 0x03, 0x04: // block, loop and if
		c.begin(op)
	case 0x05: // else
		b := c.top()
		if b.op != 0x04 || b.otherwise < 0 {
			fail("an else has no if")
		}
		c.close()
		b.jumps = append(b.jumps, len(c.f.code))
		c.emit(instruction{op: opJump, n: uint16(b.signature.results), b: uint64(c.f.locals + b.height)})
		c.f.code[b.otherwise].a = c.here()
		b.otherwise, b.dead = -1, false
		c.height = b.height
		c.use(0, b.signature.params)
	case 0x0b: // end
		c.close()
		b := *c.top()
		if b.otherwise >= 0 {
			if b.signature.params != b.signature.results {
				fail("an if without an else must not change the number of values")
			}
			c.f.code[b.otherwise].a = c.here()
		}
		if len(b.jumps)+len(b.tableJumps) > 0 {
			end := c.here()
			for _, at := range b.jumps {
				c.f.code[at].a = end
			}
			for _, at := range b.tableJumps {
				c.f.tables[at[0]][at[1]].a = end
			}
		}
		c.blocks = c.blocks[:len(c.blocks)-1]
	case 0x0c: // br
		i := c.jump(opJump, c.u32(), -1)
		c.use(int(i.n), 0)
		c.emit(i)
		c.never()
	case 0x0d: // br_if
		c.use(1, 0)
		i := c.jump(opJumpIf, c.u32(), -1)
		c.use(int(i.n), int(i.n))
		c.emit(i)
	case 0x0e: // br_table
		c.use(1, 0)
		table := make([]instruction, c.count()+1)
		c.f.tables = append(c.f.tables, table)
		for at := range table {
			table[at] = c.jump(opJump, c.u32(), at)
			c.use(int(table[at].n), int(table[at].n))
		}
		c.emit(instruction{op: opJumpTable, a: uint32(len(c.f.tables) - 1)})
		c.never()
	case 0x0f: // return
		c.use(c.f.signature.results, 0)
		c.emit(instruction{op: opReturn})
		c.never()
	case 0x10: // call
		n := c.u32()
		s := c.m.function(int(n))
		c.use(s.params, s.results)
		c.emit(instruction{op: uint16(op), a: n})
	case 0x11: // call_indirect
		kind := c.u32()
		s := c.m.signature(int(kind))
		c.use(1+s.params, s.results)
		c.emit(instruction{op: uint16(op), a: kind, b: uint64(c.table())})
	case 0x1a: // drop
		c.use(1, 0)
		c.emit(instruction{op: uint16(op)})
	case 0x1b, 0x1c: // select, without and with its type
		if op == 0x1c && c.types() != 1 {
			fail("a choice has more than one type")
		}
		c.use(3, 1)
		c.emit(instruction{op: 0x1b})
	case 0x20, 0x21, 0x22: // local.get, local.set and local.tee
		n := c.u32()
		if uint64(n) >= uint64(c.f.locals) {
			fail("a variable of a function is missing")
		}
		c.use([]int{0, 1, 1}[op-0x20], []int{1, 0, 1}[op-0x20])
		if last := len(c.f.code) - 1; op == 0x20 && last >= c.fixed && c.f.code[last].op == 0x20 {
			c.f.code[last] = instruction{op: opLocalLocal, a: c.f.code[last].a, b: uint64(n)}
			return
		}
		c.emit(instruction{op: uint16(op), a: n})
	case 0x23, 0x24: // global.get and global.set
		n := c.u32()
		if uint64(n) >= uint64(len(c.m.globals)) {
			fail("the variable %d is missing", n)
		}
		if op == 0x24 && !c.m.globals[n].mutable {
			fail("the variable %d can't be changed", n)
		}
		c.use(int(op-0x23), int(0x24-op))
		c.emit(instruction{op: uint16(op), a: n})
	case 0x25, 0x26: // table.get and table.set
		n := c.table()
		c.use(int(op-0x24), int(0x26-op))
		c.emit(instruction{op: uint16(op), a: n})
	case 0x3f, 0x40: // memory.size and memory.grow
		c.memory()
		if c.byte() != 0 {
			fail("it has more than one memory, which Oopsdex doesn't know")
		}
		c.use(int(op-0x3f), 1)
		c.emit(instruction{op: uint16(op)})
	case 0x41:
		c.constant(uint64(uint32(c.signed(32))))
	case 0x42:
		c.constant(uint64(c.signed(64)))
	case 0x43:
		c.constant(uint64(little32(c.bytes(4))))
	case 0x44:
		c.constant(little64(c.bytes(8)))
	case 0xd0: // ref.null
		if kind := c.byte(); kind != 0x70 && kind != 0x6f {
			fail("a type is unknown")
		}
		c.constant(0)
	case 0xd1: // ref.is_null
		c.use(1, 1)
		c.emit(instruction{op: 0x50}) // the same as i64.eqz
	case 0xd2: // ref.func
		n := c.u32()
		c.m.function(int(n))
		c.constant(uint64(n) + 1)
	case 0xfc:
		c.bulk(c.u32())
	case 0xfd:
		fail("it uses SIMD, which Oopsdex doesn't know. Build it without that")
	case 0xfe:
		fail("it uses threads, which Oopsdex doesn't know. Build it without them")
	default:
		fail("the instruction 0x%02x is unknown", op)
	}
}

func (c *compiler) constant(value uint64) {
	c.use(0, 1)
	if last := len(c.f.code) - 1; last >= c.fixed && c.f.code[last].op == 0x20 {
		c.f.code[last] = instruction{op: opLocalConst, a: c.f.code[last].a, b: value}
		return
	}
	c.emit(instruction{op: 0x41, b: value})
}

func (c *compiler) memory() {
	if c.m.memory == nil {
		fail("it uses a memory, but has none")
	}
}

func (c *compiler) table() uint32 {
	n := c.u32()
	if uint64(n) >= uint64(len(c.m.tables)) {
		fail("the table %d is missing", n)
	}
	return n
}

// calculate is for instructions that only turn one or two values into another one.
func (c *compiler) calculate(op byte) {
	one := op == 0x45 || op == 0x50 || // eqz
		op >= 0x67 && op <= 0x69 || op >= 0x79 && op <= 0x7b || // clz, ctz and popcnt
		op >= 0x8b && op <= 0x91 || op >= 0x99 && op <= 0x9f || // abs, neg, ceil, floor, trunc, nearest and sqrt
		op >= 0xa7 // other types
	if one {
		c.use(1, 1)
	} else {
		c.use(2, 1)
	}
	c.emit(instruction{op: uint16(op)})
}

// bulk is for the instructions after 0xfc. In function.code, they start at 0x200.
func (c *compiler) bulk(op uint32) {
	i := instruction{op: 0x200 + uint16(min(op, 0xff))}
	data := func() uint32 {
		n := c.u32()
		if c.m.dataCount < 0 || uint64(n) >= uint64(c.m.dataCount) {
			fail("the data %d is missing", n)
		}
		return n
	}
	element := func() uint32 {
		n := c.u32()
		if uint64(n) >= uint64(len(c.m.elements)) {
			fail("the part %d of a table is missing", n)
		}
		return n
	}
	zero := func() {
		if c.memory(); c.byte() != 0 {
			fail("it has more than one memory, which Oopsdex doesn't know")
		}
	}
	switch op {
	case 0, 1, 2, 3, 4, 5, 6, 7: // from a float to an integer, without a crash
		c.use(1, 1)
	case 8: // memory.init
		i.a = data()
		zero()
		c.use(3, 0)
	case 9: // data.drop
		i.a = data()
	case 10: // memory.copy
		zero()
		zero()
		c.use(3, 0)
	case 11: // memory.fill
		zero()
		c.use(3, 0)
	case 12: // table.init
		i.a = element()
		i.b = uint64(c.table())
		c.use(3, 0)
	case 13: // elem.drop
		i.a = element()
	case 14: // table.copy
		i.a = c.table()
		i.b = uint64(c.table())
		c.use(3, 0)
	case 15: // table.grow
		i.a = c.table()
		c.use(2, 1)
	case 16: // table.size
		i.a = c.table()
		c.use(0, 1)
	case 17: // table.fill
		i.a = c.table()
		c.use(3, 0)
	default:
		fail("the instruction 0xfc 0x%02x is unknown", op)
	}
	c.emit(i)
}
