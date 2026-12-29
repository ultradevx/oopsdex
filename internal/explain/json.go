package explain

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/ultradevx/oopsdex/internal/logs"
)

// maxNested is how often a text inside JSON is opened as JSON again. Docker, for example,
// puts each line of an app into JSON, and the app often writes JSON itself.
const maxNested = 3

// jsonTexts calls fn for every line of the texts in a line that is a JSON object. Docker,
// pino and winston write logs like that. In JSON, a quote is \", a new line is \n, and more
// text follows the message, so many patterns only fit the text itself. For any other line it
// does nothing, and finds that out quickly.
func jsonTexts(line []byte, fn func(text []byte)) {
	nestedTexts(line, maxNested, fn)
}

func nestedTexts(line []byte, depth int, fn func(text []byte)) {
	line = bytes.TrimSpace(line)
	if depth == 0 || len(line) < 2 || line[0] != '{' || line[len(line)-1] != '}' || !json.Valid(line) {
		return
	}
	d := json.NewDecoder(bytes.NewReader(line))
	for {
		token, err := d.Token()
		if err != nil {
			return // the end, because the JSON is valid
		}
		text, ok := token.(string)
		if !ok || !strings.Contains(text, " ") {
			continue // a name, a level or a time, which looks the same in the line itself
		}
		for part := range strings.SplitSeq(text, "\n") {
			clean := logs.Clean([]byte(part))
			fn(clean)
			nestedTexts(clean, depth-1, fn)
		}
	}
}
