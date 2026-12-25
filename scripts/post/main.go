// Post brings our Discord server up to date, see internal/discord. website.yml runs it:
//
//	go run ./scripts/post <news.json> <discord.json>
//
// The first file is from the website, and the second one is what it remembers. The webhooks are
// in DISCORD_VERSIONS and DISCORD_GENERAL. DISCORD_NEWS is the id of the role to mention.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/discord"
	"github.com/ultradevx/oopsdex/internal/news"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./scripts/post <news.json> <discord.json>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			fmt.Println("::error::" + line)
		}
		os.Exit(1)
	}
}

func run(newsFile, file string) error {
	data, err := os.ReadFile(newsFile)
	if err != nil {
		return err
	}
	job := discord.Job{
		News:     &news.News{},
		GitHub:   discord.GitHub{API: "https://api.github.com", Repo: "ultradevx/oopsdex", Token: os.Getenv("GH_TOKEN")},
		Commit:   os.Getenv("GITHUB_SHA"),
		Versions: secret("DISCORD_VERSIONS"),
		General:  secret("DISCORD_GENERAL"),
		Role:     os.Getenv("DISCORD_NEWS"),
		Say:      func(text string) { fmt.Println(text) },
	}
	if err := json.Unmarshal(data, job.News); err != nil {
		return err
	}
	return job.Run(file, time.Now())
}

func secret(name string) discord.Webhook {
	return discord.Webhook(strings.TrimSpace(os.Getenv(name)))
}
