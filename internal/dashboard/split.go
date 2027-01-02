package dashboard

import (
	"fmt"
	"slices"
	"strings"
)

// pane is one column of a split window, like the list on the left and the answer on the right. It has an empty column on
// both sides. Its lines must already fit its width, but there can be more of them than rows.
type pane struct {
	width int
	lines []line
	top   int    // the first visible line
	note  string // in the line below it, like "↓ more"
}

// split puts panes next to each other, with a line between them.
func split(rows int, panes ...pane) []line {
	out := make([]line, max(0, rows))
	for i := range out {
		for n, p := range panes {
			var l line
			if at := p.top + i; at < len(p.lines) {
				l = p.lines[at].cut(p.width)
			}
			if n > 0 {
				out[i] = append(out[i], span{"│", faint})
			}
			out[i] = append(append(out[i], span{" ", plain}), l...)
			out[i] = append(out[i], span{strings.Repeat(" ", p.width-l.width()+1), plain})
		}
	}
	return out
}

// splitRule is the line above or below panes. The joint is where the line between two panes meets it.
func splitRule(joint string, notes bool, panes ...pane) line {
	var out line
	for n, p := range panes {
		if n > 0 {
			out = append(out, span{joint, faint})
		}
		room := p.width + 2
		if notes && p.note != "" && width(p.note)+4 <= room {
			out = append(out, span{strings.Repeat("─", room-width(p.note)-2), faint}, span{p.note, plain}, span{"──", faint})
		} else {
			out = append(out, span{strings.Repeat("─", room), faint})
		}
	}
	return out
}

// placeIn says where somebody is in a text that is longer than its window, or nothing.
func placeIn(lines, top, rows int) string {
	switch {
	case lines <= rows:
		return ""
	case top == 0:
		return " ↓ more "
	case top+rows >= lines:
		return " end "
	}
	return fmt.Sprintf(" %d%% ", 100*(top+rows)/lines)
}

// hint is a key and what it does.
type hint struct{ key, does string }

// keyLine lists keys, on two rows if the window is narrow. The last one always stays, because it ends the program. If there
// isn't enough space, the ones before it go.
func keyLine(columns int, hints []hint) []line {
	for {
		rows := []line{nil}
		for _, h := range hints {
			if rows[len(rows)-1].width()+width(h.key+h.does)+3 > columns {
				rows = append(rows, nil)
			}
			row := &rows[len(rows)-1]
			*row = append(*row, span{"  ", plain}, span{h.key, strong}, span{" " + h.does, faint})
		}
		n := len(hints)
		if len(rows) <= 2 || n < 3 {
			return rows
		}
		hints = append(slices.Clone(hints[:n-2]), hints[n-1])
	}
}
