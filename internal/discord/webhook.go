// Package discord keeps our Discord server up to date: messages that show how things are now
// and change by themselves, and new messages for the few things that people should notice.
//
// It posts with webhooks, one for each channel. A webhook can also change what it posted.
package discord

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Webhook is the secret address that lets us post in a channel.
type Webhook string

var webhookAddress = regexp.MustCompile(`^https://(discord|discordapp)\.com/api/webhooks/\d+/[\w-]+$`)

// Valid says whether it looks like the address of a webhook.
func (w Webhook) Valid() bool { return webhookAddress.MatchString(string(w)) }

// message is what Discord needs, see https://docs.discord.com/developers/resources/webhook.
type message struct {
	Name       string `json:"username,omitempty"`
	Picture    string `json:"avatar_url,omitempty"`
	Content    string `json:"content,omitempty"`
	Components []part `json:"components,omitempty"`
	Boxes      []box  `json:"embeds,omitempty"`
	Flags      int    `json:"flags"`
	Mentions   struct {
		Parse []string `json:"parse"`           // always empty: a text can't mention anybody
		Roles []string `json:"roles,omitempty"` // only these can be mentioned
	} `json:"allowed_mentions"`
}

// part is a component of a message: a box, a text, a line or a button.
type part struct {
	Type    int    `json:"type"`
	Color   int    `json:"accent_color,omitempty"`
	Parts   []part `json:"components,omitempty"`
	Content string `json:"content,omitempty"`
	Style   int    `json:"style,omitempty"`
	Label   string `json:"label,omitempty"`
	URL     string `json:"url,omitempty"`
}

// box is a text below the message, with room for twice as much. Discord calls it an embed.
type box struct {
	Color int    `json:"color,omitempty"`
	Text  string `json:"description"`
}

const (
	noPreviews = 1 << 2  // for links
	hasParts   = 1 << 15 // components instead of content
)

func text(content string) part { return part{Type: 10, Content: content} }
func line() part               { return part{Type: 14} }
func button(label, address string) part {
	return part{Type: 2, Style: 5, Label: label, URL: address}
}

// board is a message that is one box, with buttons at the end.
func board(oopsie string, color int, parts []part, buttons ...part) message {
	m := message{Flags: hasParts, Components: []part{{Type: 17, Color: color, Parts: append(parts, part{Type: 1, Parts: buttons})}}}
	return m.from(oopsie)
}

// note is a normal message. Phones show its text in the notification, unlike that of a board.
func note(oopsie, content string) message {
	return message{Flags: noPreviews, Content: content}.from(oopsie)
}

// mention lets the phones of everybody with this role ring. In our server, a message without a
// mention only makes the name of the channel bold.
func (m message) mention(role string) message {
	if role != "" {
		m.Content += "\n-# <@&" + role + ">"
		m.Mentions.Roles = []string{role}
	}
	return m
}

func (m message) from(oopsie string) message {
	m.Name = "Oopsie " + oopsie
	m.Picture = "https://raw.githubusercontent.com/ultradevx/oopsdex/main/docs/oopsie/" + strings.ToLower(oopsie) + ".png"
	m.Mentions.Parse = []string{}
	return m
}

// errGone means that somebody deleted the message.
var errGone = errors.New("the message doesn't exist any more")

// put changes the message with this id. Without one, or if it is gone, it posts a new one. It
// returns the id.
func (w Webhook) put(id string, m message) (string, error) {
	if id != "" {
		_, err := w.send(http.MethodPatch, "/messages/"+id, m)
		if err != errGone {
			return id, err
		}
	}
	return w.send(http.MethodPost, "", m)
}

// replace posts a longer version of a message, and then deletes the old one. A change of the old
// one would be silent.
func (w Webhook) replace(old string, m message, say func(string)) (string, error) {
	id, err := w.put("", m)
	if err != nil || old == "" {
		return id, err
	}
	if err := w.remove(old); err != nil {
		say("::warning::The message from before is still there: " + err.Error())
	}
	return id, nil
}

func errAddress(channel string) error {
	return errors.New("the secret for " + channel + " is not the address of a Discord webhook")
}

// change changes a message. It is fine if somebody deleted that.
func (w Webhook) change(id string, m message) error {
	_, err := w.send(http.MethodPatch, "/messages/"+id, m)
	if err == errGone {
		return nil
	}
	return err
}

// remove deletes a message. It is fine if that is gone already.
func (w Webhook) remove(id string) error {
	_, err := w.send(http.MethodDelete, "/messages/"+id, message{})
	if err == errGone {
		return nil
	}
	return err
}

var wait = time.Sleep // the tests don't wait

func (w Webhook) send(method, path string, m message) (id string, err error) {
	if method == http.MethodPatch {
		m.Name, m.Picture = "", "" // these can't change
	}
	body, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	client := http.Client{Timeout: 20 * time.Second}
	for try := 1; ; try++ {
		req, err := http.NewRequest(method, string(w)+path+"?wait=true&with_components=true", bytes.NewReader(body))
		if err != nil {
			return "", errors.New("the address of the webhook is wrong")
		}
		req.Header.Set("Content-Type", "application/json")
		var answer struct {
			ID      string  `json:"id"`
			Code    int     `json:"code"`
			Message string  `json:"message"`
			Wait    float64 `json:"retry_after"`
		}
		res, err := client.Do(req)
		if err != nil {
			// The whole error has the address in it, and that is a secret.
			if u, ok := err.(*url.Error); ok {
				err = u.Err
			}
			return "", fmt.Errorf("Discord can't be reached: %w", err)
		}
		data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		res.Body.Close()
		json.Unmarshal(data, &answer) // without an answer, the status says enough
		switch {
		case res.StatusCode < 300:
			return answer.ID, nil
		case answer.Code == 10008: // see https://docs.discord.com/developers/topics/opcodes-and-status-codes
			return "", errGone
		case (res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500) && try < 4:
			wait(time.Duration(min(answer.Wait, 30)*float64(time.Second)) + time.Second)
		default:
			return "", fmt.Errorf("Discord says: %s %s", res.Status, answer.Message)
		}
	}
}

// plain makes a text from somebody else safe for Discord: it can't format anything.
func plain(text string) string {
	var out strings.Builder
	for _, r := range strings.Join(strings.Fields(text), " ") {
		if strings.ContainsRune("\\[]*_~`|<>#", r) {
			out.WriteByte('\\')
		}
		out.WriteRune(r)
	}
	return out.String()
}

// link shows this text instead of the address. Without the < and >, a ) could end it early. Long
// texts are cut, because Discord refuses a message that is too long.
func link(text, address string) string {
	if letters := []rune(text); len(letters) > 80 {
		text = strings.TrimSpace(string(letters[:79])) + "…"
	}
	return "[" + plain(text) + "](<" + address + ">)"
}
