package control

import (
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/watch"
)

// Oopsdex blocks a website in the hosts file of Windows. Each program asks this file first where a name leads, so the
// website is gone in every browser, for everybody who uses this computer. The file knows no "everything below
// youtube.com", so each name needs lines of its own. Ours look like this, and Oopsdex never touches another one:
//
//	0.0.0.0 www.youtube.com # Oopsdex blocks youtube.com
//	:: www.youtube.com # Oopsdex blocks youtube.com

const mostSites = 50 // at once

// nowhere are the addresses of nobody, for both kinds of the internet. With only one of them, a browser could take the other.
var nowhere = []string{"0.0.0.0", "::"}

// more are the other names of large websites. The rest gets www. and m. See namesOf.
var more = map[string][]string{
	"discord.com":   {"ptb.discord.com", "canary.discord.com", "gateway.discord.gg", "discord.gg", "discordapp.com", "www.discordapp.com"},
	"facebook.com":  {"web.facebook.com", "mbasic.facebook.com", "touch.facebook.com", "fb.com", "www.fb.com", "fb.watch"},
	"instagram.com": {"i.instagram.com", "graph.instagram.com", "instagr.am"},
	"netflix.com":   {"api-global.netflix.com"},
	"reddit.com":    {"old.reddit.com", "new.reddit.com", "sh.reddit.com", "np.reddit.com", "i.reddit.com", "redd.it", "www.redd.it"},
	"roblox.com":    {"web.roblox.com", "apis.roblox.com", "auth.roblox.com", "clientsettings.roblox.com"},
	"snapchat.com":  {"web.snapchat.com", "accounts.snapchat.com"},
	"tiktok.com":    {"vm.tiktok.com", "vt.tiktok.com"},
	"twitch.tv":     {"clips.twitch.tv", "player.twitch.tv", "gql.twitch.tv"},
	"twitter.com":   {"mobile.twitter.com", "x.com", "www.x.com", "mobile.x.com"},
	"x.com":         {"mobile.x.com", "twitter.com", "www.twitter.com", "mobile.twitter.com"},
	"youtube.com":   {"music.youtube.com", "kids.youtube.com", "tv.youtube.com", "studio.youtube.com", "youtu.be", "www.youtu.be", "youtube-nocookie.com", "www.youtube-nocookie.com", "youtubei.googleapis.com", "youtube.googleapis.com"},
}

// needed are the websites that Windows, its protection or Oopsdex needs, with everything below them. Without them, there are
// no updates, nobody can sign in with a Microsoft account, or Windows says that there is no internet.
var needed = []string{
	"windowsupdate.com", "update.microsoft.com", "windowsupdate.microsoft.com", "delivery.mp.microsoft.com", "definitionupdates.microsoft.com",
	"wdcp.microsoft.com", "wd.microsoft.com", "smartscreen.microsoft.com", "login.live.com", "login.microsoftonline.com", "msftconnecttest.com", "msftncsi.com",
	"oopsdex.com", "github.com", "githubusercontent.com", // Oopsdex gets its updates from there
}

// namesOf gives all names that belong to a website.
func namesOf(site string) []string {
	return append([]string{site, "www." + site, "m." + site}, more[site]...)
}

func protectedSite(site string) bool {
	return slices.ContainsFunc(namesOf(site), func(name string) bool {
		return slices.ContainsFunc(needed, func(n string) bool { return name == n || strings.HasSuffix(name, "."+n) })
	})
}

// ReadSite finds the website in what somebody types or pastes, like "https://www.youtube.com/watch?v=1".
func ReadSite(text string) (site string, ok bool) {
	text = strings.ToLower(strings.TrimSpace(text))
	if _, rest, found := strings.Cut(text, "://"); found {
		text = rest
	}
	if i := strings.IndexAny(text, `/?#\`); i >= 0 {
		text = text[:i]
	}
	text = text[strings.LastIndex(text, "@")+1:] // what is before it only looks like a website
	if name, port, found := strings.Cut(text, ":"); found && strings.Trim(port, "0123456789") == "" {
		text = name
	}
	text = strings.TrimPrefix(strings.TrimSuffix(text, "."), "www.")
	return text, validSite(text)
}

// validSite says whether this is the name of a website, and nothing that could be another line of the file.
func validSite(site string) bool {
	parts := strings.Split(site, ".")
	if len(site) > 200 || len(parts) < 2 || strings.HasPrefix(site, "www.") {
		return false
	}
	for _, part := range parts {
		if part == "" || len(part) > 63 || part[0] == '-' || part[len(part)-1] == '-' || strings.Trim(part, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
			return false
		}
	}
	if _, err := netip.ParseAddr(site); err == nil {
		return false
	}
	end := parts[len(parts)-1]
	return len(end) > 1 && strings.Trim(end, "0123456789") != "" // no address, and no part of one
}

// ---- The file ----

const ourMark = "# Oopsdex blocks "

// ourLine reads a line of Oopsdex.
func ourLine(line string) (address, name, site string, ok bool) {
	start, site, found := strings.Cut(strings.TrimSpace(line), ourMark)
	fields := strings.Fields(start)
	if !found || len(fields) != 2 || !slices.Contains(nowhere, fields[0]) || !validSite(site) {
		return "", "", "", false
	}
	return fields[0], fields[1], site, true
}

// blockedSites gives the websites with a line of Oopsdex. whole is false if some of the lines are missing, for example
// because another program took them away.
func blockedSites(hosts string) (sites []string, whole map[string]bool) {
	there := map[string]bool{}
	for line := range strings.Lines(hosts) {
		if address, name, site, ok := ourLine(line); ok {
			there[address+" "+name+" "+site] = true
			if !slices.Contains(sites, site) {
				sites = append(sites, site)
			}
		}
	}
	whole = map[string]bool{}
	for _, site := range sites {
		whole[site] = true
		for _, name := range namesOf(site) {
			for _, address := range nowhere {
				whole[site] = whole[site] && there[address+" "+name+" "+site]
			}
		}
	}
	slices.Sort(sites)
	return sites, whole
}

// withSite gives the file with a website blocked, or without it. All other lines stay exactly like they are.
func withSite(hosts, site string, block bool) string {
	var out strings.Builder
	for line := range strings.Lines(hosts) {
		if _, _, of, ok := ourLine(line); !ok || of != site {
			out.WriteString(line)
		}
	}
	if !block {
		return out.String()
	}
	if text := out.String(); text != "" && !strings.HasSuffix(text, "\n") {
		out.WriteString("\r\n")
	}
	for _, name := range namesOf(site) {
		for _, address := range nowhere {
			fmt.Fprintf(&out, "%s %s %s%s\r\n", address, name, ourMark, site)
		}
	}
	return out.String()
}

// ---- The page ----

// SiteView is a website that Oopsdex blocks.
type SiteView struct {
	Site  string   `json:"site"`
	Mark  string   `json:"mark"`
	Does  string   `json:"does"`
	Names []string `json:"names"` // everything that is blocked with it
	Says  string   `json:"says"`
	Again bool     `json:"again"` // some lines are missing
}

func (p *Panel) sites() (out []SiteView, err error) {
	hosts, err := p.o.System.Hosts()
	if err != nil {
		return []SiteView{}, err
	}
	sites, whole := blockedSites(hosts)
	out = []SiteView{}
	for _, site := range sites {
		one := SiteView{Site: site, Mark: "ok", Does: blocked, Names: namesOf(site),
			Says: "No browser on this computer finds it, whoever uses it. A browser that is open now may still know the way: close all its windows once. A VPN, a proxy or the Tor Browser can go around it, and the app of a website can use other names."}
		if !whole[site] {
			one.Mark, one.Does, one.Again = "bad", "Only a part", true
			one.Says = "Some of its lines are missing in the hosts file of Windows. Maybe another program took them away, or this version of Oopsdex knows more names of it. Block it again to fix that."
		}
		out = append(out, one)
	}
	return out, nil
}

// BlockSites blocks one or more websites. Between them is a space, a comma or a new line.
func (p *Panel) BlockSites(text string) error {
	var changes []Change
	for _, one := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(" ,;\t\r\n", r) }) {
		site, ok := ReadSite(one)
		if !ok {
			return &watch.Problem{Says: "“" + p.o.Clean.Text(short(one)) + "” isn't the name of a website. Type it like youtube.com. If it has other letters than a to z, copy it from the address bar of your browser."}
		}
		c := Change{Kind: Website, Site: site, On: true}
		if !slices.Contains(changes, c) {
			changes = append(changes, c)
		}
	}
	switch {
	case len(changes) == 0:
		return &watch.Problem{Says: "Type the name of a website first, like youtube.com."}
	case len(changes) > mostSites:
		return &watch.Problem{Says: fmt.Sprintf("Please block at most %d websites at once.", mostSites)}
	}
	says := "Saved. " + changes[0].Site + " is blocked now, for everybody on this computer. Close your browser once, so that it forgets the way."
	if n := len(changes); n > 1 {
		says = fmt.Sprintf("Saved. %d websites are blocked now, for everybody on this computer. Close your browser once, so that it forgets the way.", n)
	}
	return p.changeSites(changes, says)
}

// AllowSite takes a website out of the list again.
func (p *Panel) AllowSite(site string) error {
	if !validSite(site) {
		return &watch.Problem{Says: "This isn't in the list any more."}
	}
	return p.changeSites([]Change{{Kind: Website, Site: site}}, "Saved. "+site+" is allowed again.")
}

// changeSites says what isn't possible before Windows asks somebody.
func (p *Panel) changeSites(changes []Change, says string) error {
	facts, err := p.o.System.Facts()
	if err != nil {
		return watch.ProblemOf(texts[NotKnown], err)
	}
	for _, c := range changes {
		if c.On && protectedSite(c.Site) {
			return &watch.Problem{Says: "Windows, your protection or Oopsdex needs " + c.Site + ", so Oopsdex doesn't block it. Nothing changed."}
		}
	}
	r := Request{Changes: changes}
	if code := refuse(p.o.System, facts, r); code != Done {
		return &watch.Problem{Says: texts[code]}
	}
	return p.change(r, says)
}

func short(text string) string {
	if letters := []rune(text); len(letters) > 60 {
		return string(letters[:60]) + "…"
	}
	return text
}
