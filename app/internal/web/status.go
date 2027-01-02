package web

import (
	"fmt"
	"strings"

	"github.com/ultradevx/oopsdex/internal/requests"
)

// short are the numbers of an answer in some words. They say what the number means, and never a guess about the app.
var short = map[int]string{
	101: "Changed to another protocol", 200: "OK", 201: "Made something new", 202: "Accepted, and does it later", 204: "OK, with no content", 206: "A part of it",
	304: "Nothing changed", 400: "Not understood", 401: "Not signed in", 402: "Needs a payment", 403: "Not allowed", 404: "Not found", 405: "Wrong method", 406: "Not in this format",
	408: "Took too long to send", 409: "Conflict", 410: "Gone", 413: "Too large", 415: "Wrong kind of content", 422: "Not valid", 429: "Too many requests",
	500: "The app has an error", 501: "Not built yet", 502: "Another server failed", 503: "Not ready", 504: "Another server was too slow",
}

// means is the answer in some words.
func means(e requests.Exchange) string {
	if notRunning(e) {
		return "No answer"
	}
	if e.Problem != "" {
		return "No complete answer"
	}
	if e.Status == 0 {
		return "Waiting"
	}
	if to := header(e.Response, "Location"); to != "" && e.Status >= 300 && e.Status < 400 {
		return "Goes to " + line(to)
	}
	if text := short[e.Status]; text != "" {
		return text
	}
	switch e.Status / 100 {
	case 2:
		return "OK"
	case 3:
		return "Goes somewhere else"
	case 4:
		return "The request has a problem"
	case 5:
		return "The app has an error"
	}
	return ""
}

func notRunning(e requests.Exchange) bool { return strings.HasSuffix(e.Problem, "Is it running?") }

func header(m requests.Message, name string) string {
	for _, h := range m.Headers {
		if n, value, _ := strings.Cut(h, ": "); strings.EqualFold(n, name) {
			return value
		}
	}
	return ""
}

// about says what a number means, and where to look. It knows only the number, so it doesn't say why it happened.
func about(e requests.Exchange, port int) (title, text string) {
	switch {
	case notRunning(e):
		return fmt.Sprintf("Nothing answers at port %d.", port), "Your app isn't running, or it has another port now. Start it again, and then load the page in your browser again. Oopsdex goes on listening."
	case e.Problem != "":
		return line(e.Problem), "So something can be missing below. If your app stopped, its terminal or its log mostly says why."
	}
	switch e.Status {
	case 400:
		return "Your app didn't understand the request.", "Compare what was sent with what your app expects, like the names of the fields."
	case 401:
		return "Your app wants that somebody signs in first.", "Look at the headers Cookie and Authorization of what was sent: was the login with it?"
	case 403:
		return "Your app understood it, but doesn't allow it.", "Look at the rights of this user. Some frameworks also answer like this if a form has no token."
	case 404:
		return "Your app has nothing at this address.", "Look for a typing mistake in the path, and at the routes of your app."
	case 405:
		title := "The address is there, but your app doesn't take " + line(e.Method) + " for it."
		if allow := header(e.Response, "Allow"); allow != "" {
			return title, "It takes: " + line(allow) + "."
		}
		return title, "Look at the method in its route."
	case 413:
		return "What was sent is too large for your app.", "Your app or the server in front of it has a limit for the size."
	case 415:
		return "Your app doesn't take this kind of content.", "Look at the header Content-Type of what was sent."
	case 422:
		return "Your app says that something in it isn't valid.", "What came back mostly says which field it is."
	case 429:
		return "Your app says that these were too many requests.", "Wait a moment, or look at the limit in your app."
	case 502, 504:
		return "Your app, or a server in front of it, got no good answer from another server.", "Look at which other server your app asks here."
	case 503:
		return "Your app says that it isn't ready right now.", "It can be starting, or somebody turned on its maintenance mode."
	}
	switch {
	case e.Status >= 500:
		return "Something broke inside of your app.", "What came back can have the reason. " + lookInLog
	case slow(e):
		return "It worked, but it took " + took(e.Duration) + ".", "Oopsdex calls an answer slow from 1 second on. A database or another server that your app asks is often the reason."
	}
	return "", ""
}

// lookInLog is for an error whose reason isn't in the answer. If the page has the lines of the log, it says that instead.
const lookInLog = "If not, it is mostly in the terminal or the log of your app."
