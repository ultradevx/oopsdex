// Oopsdex - early prototype of the outage check: finds the cloud services a
// project depends on and checks whether they are down. Later, Oopsdex will
// run this check when an error points at an external service (see README.md).
//
// Usage:
//
//	oopsdex                 status of every service Oopsdex knows
//	oopsdex scan [folder]   find the services a project uses, then check them
//	oopsdex serve [folder]  dashboard at http://localhost:8080
//	                        (with a folder: only that project's services)
package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"sync"
	"time"
)

// Result is what we found for one service.
type Result struct {
	Name        string
	Indicator   string // none, minor, major, critical, or error
	Description string
	Reason      string // why this service was included (scan only)
}

// statusResponse matches the JSON returned by Statuspage-style status pages.
type statusResponse struct {
	Status struct {
		Indicator   string `json:"indicator"`
		Description string `json:"description"`
	} `json:"status"`
}

var client = &http.Client{Timeout: 10 * time.Second}

func check(s Service) Result {
	resp, err := client.Get(s.Page + "/api/v2/status.json")
	if err != nil {
		return Result{Name: s.Name, Indicator: "error", Description: "could not reach status page"}
	}
	defer resp.Body.Close()

	var data statusResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil || data.Status.Indicator == "" {
		return Result{Name: s.Name, Indicator: "error", Description: "could not read status"}
	}
	return Result{Name: s.Name, Indicator: data.Status.Indicator, Description: data.Status.Description}
}

// checkAll checks every service at the same time, so it stays fast.
func checkAll(list []Detection) []Result {
	results := make([]Result, len(list))
	var wg sync.WaitGroup
	for i, d := range list {
		wg.Add(1)
		go func(i int, d Detection) {
			defer wg.Done()
			results[i] = check(d.Service)
			results[i].Reason = d.Reason
		}(i, d)
	}
	wg.Wait()
	return results
}

// allServices wraps every known service as a Detection with no reason.
func allServices() []Detection {
	list := make([]Detection, len(services))
	for i, s := range services {
		list[i] = Detection{Service: s}
	}
	return list
}

func icon(indicator string) string {
	switch indicator {
	case "none":
		return "[OK]  "
	case "minor":
		return "[WARN]"
	case "error":
		return "[??]  "
	default:
		return "[DOWN]"
	}
}

func printResults(results []Result) (anyDown bool) {
	for _, r := range results {
		fmt.Printf("%s %-20s %s\n", icon(r.Indicator), r.Name, r.Description)
		if r.Indicator == "major" || r.Indicator == "critical" {
			anyDown = true
		}
	}
	return anyDown
}

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>Oopsdex</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="refresh" content="60">
<style>
 body{font-family:system-ui,sans-serif;background:#0f1115;color:#e6e6e6;max-width:680px;margin:40px auto;padding:0 16px}
 h1{font-size:22px;margin-bottom:4px} .sub{color:#999;font-size:13px;margin-bottom:20px}
 .card{display:flex;justify-content:space-between;gap:12px;padding:14px 18px;margin:8px 0;border-radius:10px;background:#1a1d24}
 .why{display:block;color:#888;font-size:12px;font-weight:normal;margin-top:3px}
 .none{border-left:6px solid #2ecc71} .minor{border-left:6px solid #f1c40f}
 .major,.critical{border-left:6px solid #e74c3c} .error{border-left:6px solid #888}
</style></head><body>
<h1>Oopsdex</h1>
<div class="sub">{{.Title}} · refreshes every 60 seconds</div>
{{range .Results}}<div class="card {{.Indicator}}"><b>{{.Name}}{{if .Reason}}<span class="why">{{.Reason}}</span>{{end}}</b><span>{{.Description}}</span></div>
{{else}}<p>No services detected in this project.</p>{{end}}
</body></html>`))

// scanOrExit scans a folder and stops the program with a message on failure.
func scanOrExit(folder string) []Detection {
	found, err := scan(folder)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(2)
	}
	return found
}

func main() {
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	folder := "."
	if len(os.Args) > 2 {
		folder = os.Args[2]
	}

	switch cmd {
	case "":
		printResults(checkAll(allServices()))

	case "scan":
		found := scanOrExit(folder)
		if len(found) == 0 {
			fmt.Println("No known services detected in", folder)
			return
		}
		fmt.Printf("Detected %d services in %s:\n", len(found), folder)
		for _, d := range found {
			fmt.Printf("  - %-20s (%s)\n", d.Service.Name, d.Reason)
		}
		fmt.Println("\nStatus:")
		if printResults(checkAll(found)) {
			os.Exit(1) // lets scripts and CI notice a real outage
		}

	case "serve":
		title, list := "All services", allServices()
		if len(os.Args) > 2 {
			title, list = "Services used by "+folder, scanOrExit(folder)
		}
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			page.Execute(w, map[string]any{"Title": title, "Results": checkAll(list)})
		})
		fmt.Println("Dashboard running at http://localhost:8080  (Ctrl+C to stop)")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			fmt.Println("Error:", err)
		}

	default:
		fmt.Println("Usage: oopsdex [scan [folder] | serve [folder]]")
		os.Exit(2)
	}
}
