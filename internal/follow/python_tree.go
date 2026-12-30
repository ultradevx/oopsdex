package follow

// The code as a tree: statements, and the values in them. Only what matters for following a value
// is in it.

// pythonVariable is a name in one function, or in one file.
type pythonVariable struct {
	home    *names
	all     value // everything that it ever gets, put together
	inside  state // the worst value that another function gives it, or puts into it
	places  int   // how many places give it a value
	given   bool  // it is given to another place, which could change what is in it
	checked bool  // its function checks it, like with sort in COLUMNS
	imports int   // how many from a import * were before the last place that gives it a value
	read    bool  // all or checked was needed already, before the end of the code
	seen    bool  // the same for inside and given
}

// names are the variables of a function, a class or a file.
type names struct {
	vars    map[string]*pythonVariable
	parent  *names
	kind    namesKind
	outside map[string]bool // after global a or nonlocal a: whether it is of the file
	imports int             // how many from a import * there are
}

type namesKind byte

const (
	ofFile     namesKind = iota
	ofFunction           // its code can run at any time
	ofClass              // only the code right in it sees them
	ofList               // [a for a in b]
)

type (
	// textNode is one or more texts next to each other, like "a" f"b {c}".
	textNode struct {
		parts []textPart
		other bool // a template like t"a {b}": it isn't a text yet
		// Whether Rules.Text matches one of the parts, after the code was read once.
		about, known bool
	}
	// textPart is a value in a text, and what is before it. The last one of a text has no value.
	textPart struct {
		raw      []byte
		value    any
		line     int
		isNumber bool // {a:d}
	}
	constNode struct{} // a number, True, False or None
	nameNode  struct {
		word  string
		line  int
		alone bool // like in fill(a) or b = a, so another place gets it
	}
	// chainNode is a value with .b, [c] and (d) behind it.
	chainNode struct {
		base  any
		links []link
	}
	link struct {
		kind  linkKind
		word  string // of .b
		line  int
		value any        // of [c]
		args  []argument // of (d)
	}
	argument struct {
		name  string // of a=b. It is "*" or "**" for *b and **b
		value any
	}
	// listNode is [a, b], (a, b), {a, b} or {a: b}.
	listNode struct {
		sign  string // the bracket, or "" for a, b
		items []any
		keys  []any // of {a: b}, or nil. For **c, the key is nil
	}
	// eachNode is [a for b in c if d]. A dictionary has a key too.
	eachNode struct {
		key, value any
		loops      []eachLoop
		names      *names
	}
	eachLoop struct {
		target, in any
		conditions []any
	}
	// sumNode is a + b - c. signs has one less than values.
	sumNode struct {
		values []any
		signs  []token
	}
	// compareNode is a < b in c.
	compareNode struct {
		values []any
		signs  []string
	}
	eitherNode struct{ values []any }   // a and b or c
	notNode    struct{ value any }      // not a
	minusNode  struct{ value any }      // -a, +a or ~a
	starNode   struct{ value any }      // *a
	waitNode   struct{ value any }      // yield a. It is what the caller sends back
	chooseNode struct{ a, when, b any } // a if when else b
	// functionNode is a function, or a lambda with only a value.
	functionNode struct {
		variable   *pythonVariable
		parameters []parameter
		names      *names
		body       []any
		value      any // of a lambda
		decorators []any
	}
	parameter struct {
		word           string
		line           int
		variable       *pythonVariable
		kind, standard any  // a: kind = standard
		many           bool // *a or **a
	}
	namedNode struct { // (a := b)
		target *targetNode
		value  any
	}
	// targetNode is a variable that gets a value.
	targetNode struct {
		variable *pythonVariable
		word     string
	}
)

type linkKind byte

const (
	property linkKind = iota
	element
	call
)

// Statements. A value alone is one too.
type (
	assignNode struct {
		targets []any
		value   any
	}
	changeNode struct { // a += b
		target any
		old    any // the target as a value
		sign   token
		value  any
	}
	returnNode struct{ value any } // raise a too
	ifNode     struct {
		conditions []any // the last one is nil for else
		bodies     [][]any
	}
	// loopNode is for a in b, or while when. Then b is nil.
	loopNode struct {
		target, in, when any
		body, otherwise  []any
		changes          []string // the variables that change in the body, without the inner loops
		inner            []*loopNode
		jumps            bool // there is break or continue, so perhaps the end of the body doesn't run
	}
	tryNode struct {
		body, otherwise, finally []any
		handlers                 [][]any
	}
	withNode struct {
		items []any // values, and assignNode for with a as b
		body  []any
	}
	classNode struct {
		variable *pythonVariable
		values   []any // decorators and what it is made of
		names    *names
		body     []any
	}
	matchNode struct {
		value   any
		targets [][]*targetNode // the variables of each case that get a part of it
		bodies  [][]any
		all     bool // there is case _
	}
	checkNode struct{ value any } // assert a
)
