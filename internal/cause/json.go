package cause

import (
	"encoding/json"
	"strings"

	"github.com/ultradevx/oopsdex/internal/logs"
)

// levelNumbers are the levels of pino.
var levelNumbers = map[float64]string{60: "FATAL", 50: "ERROR", 40: "WARN", 30: "INFO", 20: "DEBUG", 10: "TRACE"}

// levelLetters are the levels of MongoDB.
var levelLetters = map[string]string{"F": "FATAL", "E": "ERROR", "W": "WARN", "I": "INFO", "D": "DEBUG"}

// jsonLine turns a line of a JSON log into its message with the level in front, and the lines of
// the stack trace in it. Docker puts each line of an app into JSON, and pino and winston write JSON.
func jsonLine(line []byte) (text []byte, trace [][]byte, ok bool) {
	var object map[string]any
	if line[0] != '{' || json.Unmarshal(line, &object) != nil {
		return nil, nil, false
	}
	get := func(object map[string]any, names ...string) string {
		for _, name := range names {
			switch v := object[name].(type) {
			case string:
				if strings.TrimSpace(v) != "" {
					return v
				}
			case float64:
				if level, ok := levelNumbers[v]; ok {
					return level
				}
			}
		}
		return ""
	}
	message := get(object, "log", "message", "msg", "MESSAGE", "event", "error", "err")
	if more := get(object, "err", "error"); more != "" && !strings.Contains(message, more) {
		message += ": " + more
	}
	level := strings.ToUpper(get(object, "level", "severity", "lvl", "levelname", "log.level", "@level"))
	if letter, ok := object["s"].(string); ok && level == "" {
		level = levelLetters[letter]
	}
	stack := get(object, "stack", "stack_trace", "stacktrace", "exception", "exc_info")
	for _, name := range []string{"err", "error", "exception", "attr"} {
		if inner, ok := object[name].(map[string]any); ok {
			if m := get(inner, "message", "msg"); m != "" && !strings.Contains(message, m) {
				message = strings.TrimPrefix(message+": "+m, ": ")
			}
			if stack == "" {
				stack = get(inner, "stack", "stack_trace", "stacktrace")
			}
		}
	}
	if message == "" {
		return nil, nil, false
	}
	first, more, _ := strings.Cut(strings.TrimSpace(message), "\n")
	if level != "" {
		first = level + " " + first
	}
	for _, l := range strings.Split(more+"\n"+stack, "\n") {
		trace = append(trace, logs.Clean([]byte(l)))
	}
	return logs.Clean([]byte(first)), trace, true
}
