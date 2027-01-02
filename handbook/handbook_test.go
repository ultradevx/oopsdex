package handbook

import (
	"os"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestFiles(t *testing.T) {
	repository := os.DirFS("..")
	want, err := handbook.LoadSigns(repository)
	if err != nil {
		t.Fatal(err)
	}
	signs, err := handbook.LoadSigns(Files)
	if err != nil || len(signs) == 0 || len(signs) != len(want) {
		t.Errorf("got %d signs and %v, want %d", len(signs), err, len(want))
	}
	wantChecks, err := handbook.LoadChecks(repository)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := handbook.LoadChecks(Files)
	if err != nil || len(checks) == 0 || len(checks) != len(wantChecks) {
		t.Errorf("got %d checks and %v, want %d", len(checks), err, len(wantChecks))
	}
	wantFamilies, err := handbook.LoadFamilies(repository)
	if err != nil {
		t.Fatal(err)
	}
	families, err := handbook.LoadFamilies(Files)
	if err != nil || len(families) == 0 || len(families) != len(wantFamilies) {
		t.Errorf("got %d families and %v, want %d", len(families), err, len(wantFamilies))
	}
	wantErrors, err := handbook.LoadErrors(repository)
	if err != nil {
		t.Fatal(err)
	}
	errors, err := handbook.LoadErrors(Files)
	if err != nil || len(errors) == 0 || len(errors) != len(wantErrors) {
		t.Errorf("got %d errors and %v, want %d", len(errors), err, len(wantErrors))
	}
}
