package oopsie

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/watch"
)

// Server is our server at Cloudflare, see bot/chat.js. Nothing goes there before somebody clicks.
type Server struct {
	Address string // without a / at the end
	About   string // the version and the system, for our support
}

// Home is the address of our server.
const Home = "https://mcp.oopsdex.com"

const (
	patience = 40 * time.Second // the AI can need 25
	largest  = 64 << 10         // bytes of an answer
)

// Answer is what the AI says.
type Answer struct {
	Text   string `json:"answer"`
	Action string `json:"do"`    // the name of an action, or ""
	Topic  string `json:"topic"` // the ID of the topic that it chose, or ""
	Mood   string `json:"mood"`  // for the face, or ""
}

// Exchange is a question with its answer.
type Exchange struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// Ask gives the answer of the AI. before is what both said before this question.
func (s Server) Ask(ctx context.Context, question string, before []Exchange) (Answer, error) {
	says := map[string]any{"question": question, "where": "app"}
	if len(before) > 0 {
		says["before"] = before
	}
	var got Answer
	status, err := s.post(ctx, "/ask", says, &got)
	switch {
	case err != nil:
		return Answer{}, &watch.Problem{Says: "I can't reach our server. Are you offline? Everything else works without the internet."}
	case status == http.StatusTooManyRequests:
		return Answer{}, &watch.Problem{Says: "Those were a lot of questions for the AI. Try it again in a minute, or tomorrow."}
	case status != http.StatusOK || strings.TrimSpace(got.Text) == "":
		return Answer{}, &watch.Problem{Says: "The AI can't answer right now. It has a limit for each day, so try it again tomorrow, or write to our support."}
	}
	got.Text = short(got.Text, 2000)
	return got, nil
}

// Mail sends a message to our support.
func (s Server) Mail(ctx context.Context, email, text string) error {
	status, err := s.post(ctx, "/mail", map[string]any{"email": email, "text": text, "about": s.About}, nil)
	switch {
	case err != nil:
		return &watch.Problem{Says: "I can't reach our server. Are you offline? You can also write to support@oopsdex.com yourself."}
	case status == http.StatusTooManyRequests:
		return &watch.Problem{Says: "You sent us some messages already. Try it again in a minute, or tomorrow."}
	case status == http.StatusBadRequest:
		return &watch.Problem{Says: "Our server didn't take this message. Look at your email address, or write to support@oopsdex.com yourself."}
	case status != http.StatusOK:
		return &watch.Problem{Says: "Our server can't send it right now. Please write to support@oopsdex.com yourself."}
	}
	return nil
}

func (s Server) post(ctx context.Context, path string, says map[string]any, got any) (status int, err error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	body, err := json.Marshal(says)
	if err != nil {
		return 0, err
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, s.Address+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("User-Agent", "Oopsdex") // nothing about the computer
	answer, err := http.DefaultClient.Do(r)
	if err != nil {
		return 0, err
	}
	defer answer.Body.Close()
	if got != nil && answer.StatusCode == http.StatusOK {
		err = json.NewDecoder(io.LimitReader(answer.Body, largest)).Decode(got)
	}
	return answer.StatusCode, err
}
