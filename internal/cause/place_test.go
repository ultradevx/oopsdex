package cause

import (
	"fmt"
	"testing"
)

func TestPlace(t *testing.T) {
	r := newReader(t)
	for _, tt := range []struct{ name, log, file string }{
		{"in the error itself", "src/cart.ts(14,9): error TS2339: Property 'price' does not exist\n", "src/cart.ts:14"},
		{"in the stack trace, not in a library", "TypeError: no price\n    at total (/app/node_modules/money/a.js:7:1)\n    at order (src/order.js:12:5)\n", "src/order.js:12"},
		{"with file:// in front", "Error: no price\n    at file:///app/cart.mjs:3:7\n", "/app/cart.mjs:3"},
		{"in a line above, like ESLint", "/app/cart.js\n  1:1  error  'totl' is not defined  no-undef\n\n/app/shop.js\n  8:2  error  'x' is not defined  no-undef\n", "/app/cart.js:1"},
		{"at the end of a traceback", "Traceback (most recent call last):\n  File \"/app/shop.py\", line 22, in <module>\n    total(None)\n  File \"/app/cart.py\", line 4, in total\n    return cart[\"id\"]\nTypeError: 'NoneType' object is not subscriptable\n", "/app/cart.py:4"},
		{"after the error, like pytest", ">       return {}[\"id\"]\nE       KeyError: 'id'\n\ntest_cart.py:4: KeyError\n", "test_cart.py:4"},
		{"in the folder of a CI job", "##[error]/home/runner/work/shop/shop/src/cart.go:9:2: undefined: totl\n", "src/cart.go:9"},
		{"nowhere", "Error: no price\n", ":0"},
	} {
		got := r.read(t, tt.log)
		if got.Error == nil {
			t.Errorf("%s: no error found", tt.name)
			continue
		}
		if file := fmt.Sprintf("%s:%d", got.Error.File, got.Error.FileLine); file != tt.file {
			t.Errorf("%s: %s, want %s", tt.name, file, tt.file)
		}
	}
}
