package oopsie

import (
	"strings"
	"testing"
)

func TestFence(t *testing.T) {
	if got := Fence("a ````` @ana"); !strings.HasPrefix(got, "``````text\n") || !strings.HasSuffix(got, "\n``````") {
		t.Errorf("the text can leave its block:\n%s", got)
	}
}

func TestShorten(t *testing.T) {
	if got := Shorten(strings.Repeat("ö", 500)); len([]rune(got)) != 301 {
		t.Errorf("got %d characters", len([]rune(got)))
	}
}
