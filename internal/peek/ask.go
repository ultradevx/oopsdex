package peek

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const mostAnswer = 2 << 20

// Look gives the list of requests. folder is the data folder of Oopsdex.
func Look(ctx context.Context, folder string, q Question) (List, error) {
	var l List
	err := ask(ctx, folder, "/requests?"+url.Values{"failed": {strconv.FormatBool(q.Failed)}, "most": {strconv.Itoa(q.Most)}}.Encode(), &l)
	return l, err
}

// LookAt gives all of one request.
func LookAt(ctx context.Context, folder string, id int) (Request, error) {
	var r *Request
	if err := ask(ctx, folder, "/request?id="+strconv.Itoa(id), &r); err != nil {
		return Request{}, err
	}
	if r == nil {
		return Request{}, ErrGone
	}
	return *r, nil
}

// client talks to this computer only: it knows no proxy, and follows no other address.
var client = &http.Client{
	Timeout:       10 * time.Second,
	Transport:     &http.Transport{DisableKeepAlives: true, DialContext: (&net.Dialer{Timeout: 3 * time.Second}).DialContext},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func ask(ctx context.Context, folder, what string, into any) error {
	w, err := read(folder)
	if err != nil {
		return err
	}
	key, err := hex.DecodeString(w.Key)
	if err != nil {
		return ErrClosed
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+strconv.Itoa(w.Port)+what, nil)
	if err != nil {
		return err
	}
	nonce := hex.EncodeToString(random())
	req.Header.Set(nonceHeader, nonce)
	req.Header.Set(proofHeader, proof(key, "question", nonce, []byte(what)))
	resp, err := client.Do(req)
	if err != nil {
		return ErrClosed // the app crashed, and only the file is left
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, mostAnswer))
	// Without the proof, another program has the port now. Nothing that it says counts.
	if err != nil || resp.StatusCode != http.StatusOK || !same(resp.Header.Get(proofHeader), proof(key, "answer", nonce, data)) {
		return ErrClosed
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("another version of the app answered: %w", err)
	}
	return nil
}
