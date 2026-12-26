package dashboard

import (
	"slices"
	"testing"

	"github.com/ultradevx/oopsdex/internal/project"
)

func TestReadExcludeSaysSo(t *testing.T) {
	everything, err := project.ParseExclude([]string{"**"})
	if err != nil {
		t.Fatal(err)
	}
	data := Read(t.TempDir(), everything, nil, nil)
	if !slices.Contains(data.Security.notes, block{remark, "--exclude left out files and folders."}) {
		t.Errorf("notes: %v", data.Security.notes)
	}
}
