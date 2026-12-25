package news

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func at(day string) time.Time {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		panic(err)
	}
	return t.Add(12 * time.Hour)
}

func TestTell(t *testing.T) {
	problem := func(id int, product, day, severity string, r Range) Problem {
		return Problem{ID: fmt.Sprintf("CVE-2026-%d", id), Product: product, Day: day, Severity: severity, Title: fmt.Sprintf("title %d", id), Affected: []Range{r}}
	}
	fixed := Range{"8.5.0", "8.5.14", false}
	open := Range{"8.0.0", "8.12.2", true}
	n := &News{
		Told: map[string]string{"long ago": "2026-01-01"},
		Problems: []Problem{
			problem(10001, "PHP", "2026-12-17", "medium", fixed),
			problem(10002, "PHP", "2026-12-17", "critical", fixed),
			problem(10003, "PHP", "2026-12-17", "high", fixed),
			problem(10004, "PHP", "2026-12-17", "high", fixed),
			problem(10005, "PHP", "2026-12-01", "critical", fixed), // too old
			problem(10006, "Redis", "2026-12-17", "high", open),
			problem(10007, "Django", "2026-12-17", "medium", Range{To: "6.1.4"}), // not serious
		},
		Versions: map[string][]Line{
			"PHP": {
				{Name: "8.6", Started: "2026-12-16", Latest: "8.6.0"},
				{Name: "8.5", Started: "2025-11-20", Latest: "8.5.14", Ends: "2029-12-31"},
				{Name: "8.4", Started: "2024-11-21", Latest: "8.4.29", Ends: "2028-12-31"},
				{Name: "8.2", Started: "2022-12-08", Latest: "8.2.37", Ends: "2026-12-31"},
				{Name: "8.1", Started: "2021-11-25", Latest: "8.1.34", Ends: "2025-12-31"},
			},
			"Redis":  {{Name: "8.12", Started: "2026-11-01", Latest: "8.12.2"}},
			"Django": {{Name: "6.1", Started: "2026-08-05", Latest: "6.1.4"}},
		},
	}
	known := map[string]bool{}
	// check looks for the messages with these texts, and that there are no others.
	check := func(name, day string, want ...[]string) {
		t.Helper()
		got := n.tell(known, at(day))
		for _, p := range n.Problems {
			known[p.ID+" "+p.Product] = true
		}
		if len(got) != len(want) {
			t.Fatalf("%s: got %d messages, want %d:\n%s", name, len(got), len(want), strings.Join(got, "\n---\n"))
		}
		for i := range want {
			for _, text := range want[i] {
				if !strings.Contains(got[i], text) {
					t.Errorf("%s: no %q in\n%s", name, text, got[i])
				}
			}
		}
	}

	check("just published", "2026-12-17",
		[]string{"🆕 **PHP 8.6 is out**", "8.5, 8.4 and 8.2 still get fixes"},
		[]string{"Support ends soon", "• **PHP 8.2** on 31 December 2026"})
	if n.Told["long ago"] != "" {
		t.Error("old notes must go away")
	}
	check("an hour later", "2026-12-17",
		[]string{"🔴 **PHP fixes 4 security problems**\n1 is critical and 2 are high. **Update to 8.5.14.**", "title 10002](<https://www.cve.org/CVERecord?id=CVE-2026-10002>)", "… and 1 more"})
	check("nothing new", "2026-12-17")
	n.Problems = append(n.Problems, problem(10008, "PHP", "2026-12-17", "high", fixed))
	check("only one message a day", "2026-12-17")
	check("the next day", "2026-12-18",
		[]string{"🟡 **PHP fixes 1 security problem**", "The severity is high.", "title 10008"},
		[]string{"🟡 **Redis: 1 security problem, no fix yet**", "It is also in the newest version, 8.12.2."})
	check("again nothing new", "2026-12-19")
	n.Versions["Redis"][0].Latest = "8.12.3"
	check("the fix", "2026-12-20", []string{"🟢 **Redis fixes 1 security problem**", "The fix is out. Update to 8.12.3."})
	check("only once", "2026-12-21")

	// The first time, only the last days are news. More than 8 messages come later.
	n = &News{Versions: map[string][]Line{}, Problems: []Problem{problem(1, "PHP", "2026-12-01", "critical", fixed)}}
	for _, p := range Products[:10] {
		n.Versions[p.Name] = []Line{{Name: "2", Started: "2026-12-16", Latest: "2.0.0"}, {Name: "1", Started: "2026-12-01", Latest: "1.0.0"}}
	}
	if first, second, third := n.tell(known, at("2026-12-17")), n.tell(known, at("2026-12-17")), n.tell(known, at("2026-12-17")); len(first) != 8 || len(second) != 2 || len(third) != 0 {
		t.Errorf("got %d, %d and %d messages, want 8, 2 and 0", len(first), len(second), len(third))
	}
}

// TestSafeMessages checks that a title can't format the message or lead somewhere else.
func TestSafeMessages(t *testing.T) {
	g := Group{}
	g.Add(Problem{ID: "CVE-2026-10001", Product: "PHP", Severity: "critical", Title: "x](https://evil.example) **bold** <@&1> `code`"}, Advice{})
	got := securityMessage(g, false)
	if want := `[x\](https://evil.example) \*\*bold\*\* \<@&1\> \` + "`code\\`](<https://www.cve.org/CVERecord?id=CVE-2026-10001>)"; !strings.Contains(got, want) {
		t.Errorf("no %s in\n%s", want, got)
	}
	if strings.Contains(got, "****") {
		t.Errorf("an empty advice left something behind:\n%s", got)
	}
}
