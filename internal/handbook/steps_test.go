package handbook

import (
	"slices"
	"testing"
)

func TestSteps(t *testing.T) {
	fix := "First, stop the app.\n\n1. Update it:\n   ```sh\n   if true; then\n     npm update\n   fi\n   ```\n2. Or do this:\n\n   - one\n   - two\n\nThe last way is slow."
	want := []Step{
		{1, "Update it:\n```sh\nif true; then\n  npm update\nfi\n```"},
		{2, "Or do this:\n\n- one\n- two"},
	}
	if got := Steps(fix); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got := Steps("Only a sentence."); len(got) != 0 {
		t.Errorf("a fix without numbers has no steps, but got %+v", got)
	}
}
