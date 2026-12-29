package check

import (
	"path"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// ExampleFor returns the check that a file in examples/security/ is for, or nil. The name is
// relative to that folder. The file of security/python/eval is python/eval.py, or any file in
// the folder python/eval/, for a check that reads a special file name. A check can have
// several, like python/sql-injection.py and python/sql-injection.fastapi.py.
func ExampleFor(file string, checks []handbook.Check) *handbook.Check {
	base, _, _ := strings.Cut(path.Base(file), ".")
	for i := range checks {
		id := strings.TrimPrefix(checks[i].ID, "security/")
		if strings.HasPrefix(file, id+"/") || path.Dir(file) == path.Dir(id) && base == path.Base(id) {
			return &checks[i]
		}
	}
	return nil
}
