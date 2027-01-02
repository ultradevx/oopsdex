package gifts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// If a network has more new blocks than this, for example after some days without a search, the
// next search goes on from there.
const (
	answers = 100             // of one network in one search, at most. Mostly, one is enough
	long    = 2 * time.Minute // for them. On a bad day, one has only some hundred blocks
	span    = 500_000         // blocks in one question, at most. The fastest network needs a day for them
)

// readPortal reads the blocks of a network with the Portal of SQD. It only gives final blocks, and
// of those only the ones that fit the question, and the last one that it looked at. next is the
// block after that one, also when a later answer is an error. So a bad day of the Portal only makes it
// slower. See https://docs.sqd.dev/en/portal/evm/quickstart.
func readPortal(ctx context.Context, r *reader, dataset string, s search, query map[string]any,
	read func(line []byte, s search) ([]Gift, error)) (out []Gift, next int64, err error) {
	next = s.next
	if next == 0 {
		var first struct {
			Number int64 `json:"block_number"`
		}
		err := r.json(ctx, fmt.Sprintf("%s/timestamps/%d/block", dataset, s.since.Unix()), &first)
		if err != nil {
			return nil, 0, err
		}
		if next = first.Number; next <= 0 {
			return nil, 0, errors.New("no block to start with")
		}
	}
	var newest struct {
		Number int64 `json:"number"`
	}
	if err := r.json(ctx, dataset+"/finalized-head", &newest); err != nil {
		return nil, next, err
	}
	if newest.Number <= 0 {
		return nil, next, errors.New("the newest block has no number")
	}
	start := time.Now()
	for range answers {
		if next > newest.Number || time.Since(start) > long {
			break
		}
		query["fromBlock"], query["toBlock"] = next, min(newest.Number, next+span-1)
		question, err := json.Marshal(query)
		if err != nil {
			return out, next, err
		}
		data, err := r.ask(ctx, dataset+"/finalized-stream", question)
		if err == errNothing {
			break
		}
		if err != nil {
			return out, next, err
		}
		found, last, err := readBlocks(data, s, next, newest.Number, read)
		if err != nil {
			return out, next, err
		}
		out, next = append(out, found...), last+1
	}
	return out, next, nil
}

// readBlocks reads an answer with one block in each line, the oldest first.
func readBlocks(data []byte, s search, first, newest int64, read func([]byte, search) ([]Gift, error)) (out []Gift, last int64, err error) {
	last = first - 1
	for line := range bytes.Lines(data) {
		if line = bytes.TrimSpace(line); len(line) == 0 {
			continue
		}
		var block struct {
			Header struct {
				Number int64 `json:"number"`
			} `json:"header"`
		}
		if err := json.Unmarshal(line, &block); err != nil {
			return nil, 0, err
		}
		if n := block.Header.Number; n <= last || n > newest {
			return nil, 0, fmt.Errorf("block %d comes after block %d, and the newest one is %d", n, last, newest)
		}
		last = block.Header.Number
		gifts, err := read(line, s)
		if err != nil {
			return nil, 0, fmt.Errorf("block %d: %w", last, err)
		}
		out = append(out, gifts...)
	}
	if last < first {
		return nil, 0, errors.New("an answer without a block")
	}
	return out, last, nil
}

func (r *reader) json(ctx context.Context, path string, answer any) error {
	data, err := r.get(ctx, path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := json.Unmarshal(data, answer); err != nil {
		return fmt.Errorf("%w: %s", err, short(data))
	}
	return nil
}

// An integer is a number that JSON has as 5 or as "5".
type integer string

func (i *integer) UnmarshalJSON(data []byte) error {
	text := string(data)
	if unquoted, err := strconv.Unquote(text); err == nil {
		text = unquoted
	}
	if _, err := number(text); err != nil {
		return err
	}
	*i = integer(text)
	return nil
}
