package news

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareWithNews(t *testing.T) {
	n := &News{
		Versions: map[string][]Line{
			"PHP": {{Name: "8.5", Latest: "8.5.14", Ends: "2029-12-31"}, {Name: "8.4", Latest: "8.4.29", Ends: "2028-12-31"},
				{Name: "8.1", Latest: "8.1.34", Ends: "2025-12-31"}, {Name: "8", Latest: "8.0.30", Ended: true}},
			"Rust":  {{Name: "1.101", Latest: "1.101.0"}, {Name: "1.100", Latest: "1.100.1", Ended: true}},
			"Redis": {{Name: "8.12", Latest: "8.12.2"}, {Name: "8.8", Latest: "8.8.5"}},
		},
		Problems: []Problem{
			{ID: "CVE-1", Product: "PHP", Affected: []Range{{From: "0", To: "8.4.29"}, {From: "8.5.0", To: "8.5.14"}}},
			{ID: "CVE-2", Product: "PHP", Affected: []Range{{From: "8.4.25", To: "8.4.27", Last: true}}},
			{ID: "CVE-3", Product: "PHP"}, // it doesn't say which versions
			{ID: "CVE-4", Product: "Redis", Affected: []Range{{From: "8.10"}}},
		},
	}
	for _, tt := range []struct {
		product, version string
		problems         int
		update           string
		ended            bool
		latest           string
	}{
		{"PHP", "8.4.20", 1, "8.4.29", false, "8.4.29"},
		{"PHP", "8.4.27", 2, "8.4.29", false, "8.4.29"},
		{"PHP", "8.4.29", 0, "8.4.29", false, ""},
		{"PHP", "8.4", 0, "8.4.29", false, ""}, // any 8.4
		{"PHP", "8.1.34", 1, "8.4.29", true, ""},
		{"PHP", "8.1", 0, "8.4.29", true, ""},
		{"Rust", "1.100.1", 0, "1.101.0", false, "1.101.0"},
		{"Redis", "8.12.2", 1, "", false, ""}, // no fix yet
	} {
		c, ok := n.Compare(tt.product, tt.version, "2026-12-25")
		if !ok || len(c.Problems) != tt.problems || c.Update != tt.update || c.Ended != tt.ended || c.Latest != tt.latest {
			t.Errorf("%s %s: got %+v, want %+v", tt.product, tt.version, c, tt)
		}
	}
	for _, version := range []string{"9.0.0", "80.4.1", ""} {
		if _, ok := n.Compare("PHP", version, "2026-12-25"); ok {
			t.Errorf("PHP %q must be unknown", version)
		}
	}
}

func TestLoad(t *testing.T) {
	answer := `{"versions":{"PHP":[{"name":"8.5"}]}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(answer)) }))
	defer server.Close()
	if n, err := Load(server.URL); err != nil || len(n.Versions) != 1 {
		t.Errorf("got %v, %v", n, err)
	}
	for _, answer = range []string{"{}", "<html>"} {
		if _, err := Load(server.URL); err == nil {
			t.Errorf("%s must be an error, and not a project without problems", answer)
		}
	}
}
