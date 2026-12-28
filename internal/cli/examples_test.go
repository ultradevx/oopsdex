package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The files in examples/ are there to try Oopsdex out. These tests make sure that each one
// still shows what examples/README.md promises. The security examples have their own test
// in internal/check.

func TestExampleLogs(t *testing.T) {
	want := map[string][]string{
		"docker.log":     {"docker/port-already-allocated", "docker/cannot-connect-to-daemon"},
		"git.log":        {"git/push-rejected-fetch-first", "git/permission-denied-publickey"},
		"go-build.log":   {"go/declared-and-not-used", "go/missing-go-sum-entry"},
		"laravel.log":    {"php/laravel/missing-app-key", "php/laravel/sqlstate-2002-connection-refused", "php/laravel/view-not-found"},
		"node-app.log":   {"js/node/address-already-in-use", "js/node/cannot-find-module", "js/node/unhandled-rejection"},
		"postgres.log":   {"postgres/password-authentication-failed", "postgres/relation-does-not-exist"},
		"python.log":     {"python/module-not-found", "python/file-not-found", "python/key-error"},
		"rust-build.log": {"rust/borrow-of-moved-value", "rust/mismatched-types"},
	}
	files, err := os.ReadDir("../../examples/errors")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if _, ok := want[f.Name()]; !ok {
			t.Errorf("examples/errors/%s: add it to TestExampleLogs, with the entries it should find", f.Name())
		}
	}
	for name, ids := range want {
		_, out, errOut := oopsdex("", "explain", "--json", filepath.Join("../../examples/errors", name))
		var found []struct{ ID string }
		if err := json.Unmarshal([]byte(out), &found); err != nil {
			t.Fatalf("%s: %v %s", name, err, errOut)
		}
		var got []string
		for _, f := range found {
			got = append(got, f.ID)
		}
		if !slices.Equal(got, ids) {
			t.Errorf("examples/errors/%s: explain finds %v, want %v", name, got, ids)
		}
	}
}

func TestExampleRedact(t *testing.T) {
	_, out, errOut := oopsdex("", "redact", "../../examples/redact/app.log")
	for _, secret := range []string{
		"ana.lopez@gmail.com", "karwan.aziz@outlook.com", "85.12.34.56", "31.44.120.7",
		"Winter2024", "eyJhbGciOiJIUzI1NiJ9", "AKIA0123456789ABCDEF",
	} {
		if strings.Contains(out, secret) {
			t.Errorf("redact keeps %q in examples/redact/app.log:\n%s", secret, out)
		}
	}
	if !strings.Contains(errOut, "hid 3 secrets, 2 email addresses and 2 public IP addresses") {
		t.Errorf("summary: %s", errOut)
	}
}

func TestExampleAddresses(t *testing.T) {
	_, out, errOut := oopsdex("", "watch", "--json", "../../examples/addresses")
	var found []struct{ Address, Group string }
	if err := json.Unmarshal([]byte(out), &found); err != nil {
		t.Fatalf("%v %s", err, errOut)
	}
	var got []string
	for _, a := range found {
		got = append(got, a.Address+" "+a.Group)
	}
	slices.Sort(got)
	want := []string{"*.s3.amazonaws.com unknown", "api.openai.com known", "api.sendgrid.com known",
		"api.stripe.com known", "http://api.open-notify.org look"}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("watch finds %v, want %v", got, want)
	}
}

func TestExampleProject(t *testing.T) {
	code, out, errOut := doctorApp(t, "v0.6.0", "--offline", "../../examples/project")
	if code != exitProblem {
		t.Errorf("exit code %d, %s", code, errOut)
	}
	for _, want := range []string{
		"project: Laravel, PHP",
		"✗ Code       1 possible security problem: A variable is put directly into an SQL query",
		"! Logs       1 known error in storage/logs/laravel.log",
		"✓ Addresses  1 outside address",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}
