// Post brings our Discord server up to date, see internal/discord.
//
//	go run ./scripts/post <news.json> <discord.json>   all channels. website.yml runs it. The
//	                                                   first file is from the website, and the
//	                                                   second one is what it remembers
//	go run ./scripts/post review <run>                 asks for a review of the new pull requests,
//	                                                   for this run of review.yml. It writes
//	                                                   numbers.json, and prints the name for an
//	                                                   artifact, which says where the message is
//
// The webhooks are in DISCORD_VERSIONS, DISCORD_GENERAL, DISCORD_ERRORS, DISCORD_SECURITY and
// DISCORD_GITHUB. DISCORD_NEWS and DISCORD_REVIEWERS are the ids of the roles to mention.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/discord"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/news"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./scripts/post <news.json> <discord.json>, or go run ./scripts/post review <run>")
		os.Exit(2)
	}
	run := update
	if os.Args[1] == "review" {
		run = review
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			fmt.Fprintln(os.Stderr, "::error::"+line)
		}
		os.Exit(1)
	}
}

func github() discord.GitHub {
	return discord.GitHub{API: "https://api.github.com", Repo: "ultradevx/oopsdex", Token: os.Getenv("GH_TOKEN")}
}

func webhook(name string) discord.Webhook {
	return discord.Webhook(strings.TrimSpace(os.Getenv(name)))
}

func update(newsFile, file string) error {
	data, err := os.ReadFile(newsFile)
	if err != nil {
		return err
	}
	list, err := entries()
	if err != nil {
		return err
	}
	job := discord.Job{
		News:     &news.News{},
		GitHub:   github(),
		Commit:   os.Getenv("GITHUB_SHA"),
		Entries:  list,
		Versions: webhook("DISCORD_VERSIONS"),
		General:  webhook("DISCORD_GENERAL"),
		Errors:   webhook("DISCORD_ERRORS"),
		Security: webhook("DISCORD_SECURITY"),
		Updates:  webhook("DISCORD_GITHUB"),
		Role:     os.Getenv("DISCORD_NEWS"),
		Say:      func(text string) { fmt.Println(text) },
	}
	if err := json.Unmarshal(data, job.News); err != nil {
		return err
	}
	return job.Run(file, time.Now())
}

var roleID = regexp.MustCompile(`^\d+$`)

func review(_, text string) error {
	this, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return err
	}
	role := os.Getenv("DISCORD_REVIEWERS")
	if !roleID.MatchString(role) {
		fmt.Fprintln(os.Stderr, "::notice::The variable DISCORD_REVIEWERS isn't the number of a role, so nobody is mentioned.")
		role = ""
	}
	name, numbers, err := discord.AskForReview(github(), webhook("DISCORD_GITHUB"), role, this)
	if err != nil {
		return err
	}
	if name == "" {
		fmt.Fprintln(os.Stderr, "::notice::There is no new pull request.")
		return nil
	}
	data, err := json.Marshal(numbers)
	if err != nil {
		return err
	}
	fmt.Println(name)
	return os.WriteFile("numbers.json", data, 0o644)
}

// entries are all entries of the handbook. Git knows when each one was added.
func entries() (out []discord.Entry, err error) {
	if short, err := exec.Command("git", "rev-parse", "--is-shallow-repository").Output(); err != nil || strings.TrimSpace(string(short)) != "false" {
		return nil, errors.Join(err, errors.New("to know when an entry was added, this needs all commits: git fetch --unshallow"))
	}
	log, err := exec.Command("git", "log", "--diff-filter=A", "--format=commit %ct", "--name-only", "--", "handbook").Output()
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}
	added := map[string]time.Time{}
	var when time.Time
	for _, line := range strings.Split(string(log), "\n") {
		if seconds, ok := strings.CutPrefix(line, "commit "); ok {
			n, err := strconv.ParseInt(seconds, 10, 64)
			if err != nil {
				return nil, err
			}
			when = time.Unix(n, 0).UTC()
		} else if _, ok := added[line]; !ok {
			added[line] = when
		}
	}
	add := func(path, title string) {
		out = append(out, discord.Entry{Path: path, Title: title, Added: added["handbook/"+path+".md"]})
	}
	files := os.DirFS(".")
	errs, err := handbook.LoadErrors(files)
	for _, e := range errs {
		add("errors/"+e.ID, e.Title)
	}
	checks, err2 := handbook.LoadChecks(files)
	for _, c := range checks {
		add(c.ID, c.Title)
	}
	services, err3 := handbook.LoadServices(files)
	for _, s := range services {
		add(s.ID, s.Title)
	}
	return out, errors.Join(err, err2, err3)
}
