package dashboard

import (
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
)

const (
	minColumns, minRows = 36, 8 // smaller windows only get a message
	maxText             = 92    // longer lines are hard to read
)

// page is the text of a list. It can be longer than the window.
type page struct {
	lines []line
	items []lineRange // which lines belong to each item
}

type lineRange struct{ first, last int }

// shape is how the window is divided.
type shape int

const (
	smallWindow  shape = iota // the list, or the answer in place of it
	mediumWindow              // the list, and next to it the answer
	wideWindow                // also the menu on the left
)

const menuColumns = 18

func (s *Screen) shape() shape {
	switch {
	case s.columns >= 100 && s.rows >= 16 && !s.only:
		return wideWindow
	case s.columns >= 76 && s.rows >= 12:
		return mediumWindow
	}
	return smallWindow
}

// room is the space for a text: how wide it is, and how far its headings and the text below them are from the left.
type room struct{ columns, heading, text int }

func (s *Screen) wholeWindow() room { return room{min(s.columns-6, maxText), 2, 4} }

// listColumns and answerColumns are the widths of the two panes.
func (s *Screen) listColumns() int {
	switch all := s.paneColumns(); s.shape() {
	case wideWindow:
		return max(32, min((all-3)*2/5, 46))
	case mediumWindow:
		return max(28, min((all-3)*2/5, 44))
	}
	return s.columns
}

func (s *Screen) answerColumns() int { return s.paneColumns() - s.listColumns() - 3 }

// paneColumns is the width of both panes as one.
func (s *Screen) paneColumns() int {
	if s.shape() == wideWindow {
		return s.columns - menuColumns - 5
	}
	return s.columns - 2
}

// Draw returns the rows of the window from top to bottom.
func (s *Screen) Draw() []line {
	if s.columns < minColumns || s.rows < minRows {
		out := line{{"Make the window larger to see more. q quits.", plain}}.wrap(s.columns)
		return fill(out, s.rows)
	}
	var out, body []line
	var panes []pane
	above := "─"
	rows, v := s.bodyRows(), s.tabs[s.active]
	if s.shape() == wideWindow {
		panes, above = append(panes, pane{width: menuColumns, lines: s.menuLines(rows)}), "┬"
	}
	head := s.listHead()
	list := s.list().lines
	shown := append(slices.Clip(head), list[min(v.top, len(list)):]...)
	switch {
	case s.shape() == smallWindow && v.open:
		answer := s.answer()
		body = fill(answer[min(v.openTop, len(answer)):], rows)
		panes = []pane{{width: s.columns - 2, note: placeIn(len(answer), v.openTop, rows)}}
	case s.shape() == smallWindow:
		body = fill(shown, rows)
		panes = []pane{{width: s.columns - 2, note: placeIn(len(list), v.top, s.listRows())}}
	case s.splits():
		answer := s.answer()
		panes, above = append(panes,
			pane{width: s.listColumns(), lines: shown, note: placeIn(len(list), v.top, s.listRows())},
			pane{width: s.answerColumns(), lines: answer, top: v.openTop, note: placeIn(len(answer), v.openTop, rows)}), "┬"
		body = split(rows, panes...)
	default:
		panes = append(panes, pane{width: s.paneColumns(), lines: shown, note: placeIn(len(list), v.top, s.listRows())})
		body = split(rows, panes...)
	}

	switch {
	case s.shape() == wideWindow, s.only:
		out = []line{splitRule(above, false, panes...)}
	case s.tall() && s.shape() == smallWindow:
		out = []line{s.header(), nil, s.tabTitles(), splitRule(above, false, panes...), nil}
	default:
		out = []line{s.header(), s.tabTitles(), splitRule(above, false, panes...)}
	}
	out = append(append(out, body...), splitRule("┴", true, panes...))
	keys := keyLine(s.columns, s.keys())
	if s.says != "" {
		says := line{{clean(s.says), accent}}.wrap(s.columns - 3)
		for i := range min(len(says), len(keys)) {
			keys[i] = append(line{{"  ", plain}}, says[i]...)
		}
		if n := len(keys) - 1; len(says) > len(keys) {
			keys[n] = append(keys[n], span{"…", accent})
		}
	}
	return append(out, keys...)
}

// splits says whether the list and the answer are next to each other. Without an item, the notes have the space of both.
func (s *Screen) splits() bool { return s.shape() != smallWindow && len(s.found(s.active)) > 0 }

// fill returns exactly this many rows.
func fill(lines []line, rows int) []line {
	out := make([]line, max(0, rows))
	copy(out, lines)
	return out
}

// bodyRows is how many rows are left for the list and the answer.
func (s *Screen) bodyRows() int {
	rows := s.rows - 4 - len(keyLine(s.columns, s.keys()))
	switch {
	case s.shape() == wideWindow, s.only:
		rows += 2 // the menu is on the left, and not above
	case s.shape() == smallWindow && s.tall():
		rows -= 2
	}
	return max(1, rows)
}

func (s *Screen) listRows() int   { return max(1, s.bodyRows()-len(s.listHead())) }
func (s *Screen) answerRows() int { return s.bodyRows() }

// tall reports whether there is room for empty rows around the tab titles.
func (s *Screen) tall() bool { return s.rows >= 26 }

func (s *Screen) header() line {
	left := line{{" Oopsdex  ", strong}}
	if s.data == nil {
		return left
	}
	left = append(left, span{clean(s.data.Name), plain}).cut(s.columns - 1)
	about := []string{}
	if len(s.data.Frameworks) > 0 {
		about = append(about, strings.Join(s.data.Frameworks, ", "))
	}
	if !s.data.at.IsZero() {
		about = append(about, "read at "+s.data.at.Format("15:04"))
	}
	return s.between(left, line{{strings.Join(about, " · ") + " ", faint}})
}

// between puts one text on the left and one on the right, if both fit.
func (s *Screen) between(left, right line) line {
	space := s.columns - left.width() - right.width()
	if space < 2 {
		return left
	}
	return append(append(left, span{strings.Repeat(" ", space), plain}), right...)
}

var tabNames = [...]string{errorsPage: "Errors", securityPage: "Security", requestsPage: "Requests"}

func (s *Screen) tabTitles() line {
	out := s.tabTitle(true)
	if out.width() > s.columns {
		out = s.tabTitle(false)
	}
	if s.reading && s.data != nil {
		out = append(out, span{" Reading…", accent})
	}
	return out.cut(s.columns)
}

// tabTitle is the names of all tabs. In a narrow window the others are only a number.
func (s *Screen) tabTitle(all bool) line {
	out := line{{" ", plain}}
	for i, name := range tabNames {
		title, st := fmt.Sprintf(" %d %s ", i+1, name), faint
		if n := s.count(i); n != "" {
			title = fmt.Sprintf(" %d %s (%s) ", i+1, name, n)
		}
		if i == s.active {
			st = tabOpen
		} else if !all {
			title = fmt.Sprintf(" %d ", i+1)
		}
		out = append(out, span{title, st}, span{" ", plain})
	}
	return out
}

// count is how many items a tab has, or "" if nobody knows it yet.
func (s *Screen) count(i int) string {
	tab := s.tab(i)
	if tab == nil || i == requestsPage && len(tab.items) == 0 {
		return ""
	}
	return number(len(tab.items))
}

// menuLines is the menu on the left of a wide window.
func (s *Screen) menuLines(rows int) []line {
	out := []line{{{"Oopsdex", strong}}}
	if s.data != nil {
		out = append(out, line{{clean(s.data.Name), plain}})
		if about := strings.Join(s.data.Frameworks, ", "); about != "" && rows >= 20 {
			for _, l := range (line{{about, faint}}).wrap(menuColumns) {
				out = append(out, l)
			}
		}
	}
	out = append(out, nil)
	for i, name := range tabNames {
		look, looks := plain, strong
		if s.count(i) != "0" && i != requestsPage {
			looks = strongRed
		}
		if i == s.active {
			look, looks = strong, badge
			if i == requestsPage { // not every request is a problem
				looks = tabOpen
			}
		}
		count := s.count(i)
		if count != "" {
			count = " " + count + " "
		}
		space := menuColumns - 1 - width(name) - width(count)
		out = append(out, line{{mark(i == s.active), s.bar(s.menu)}, {name, look}, {strings.Repeat(" ", max(0, space)), plain}, {count, looks}})
	}
	out = append(out, nil)
	switch {
	case s.reading:
		out = append(out, line{{" Reading…", accent}})
	case !s.data.at.IsZero():
		out = append(out, line{{" " + plural(s.data.logs, "log") + " read", faint}}, line{{" at " + s.data.at.Format("15:04"), faint}})
	}
	return out
}

// listHead is above the list and doesn't move: what the list shows, or what the user searches.
func (s *Screen) listHead() []line {
	tab, v := s.tab(s.active), s.tabs[s.active]
	if tab == nil || v.open && s.shape() == smallWindow {
		return nil
	}
	margin := ""
	if s.shape() == smallWindow {
		margin = "  "
	}
	var out line
	switch {
	case s.typing:
		found := fmt.Sprintf("  %s of %s", number(len(s.found(s.active))), number(len(tab.items)))
		space := s.listColumns() - width(margin) - 3 - width(found)
		out = line{{margin, plain}, {"/ ", accent}, {cutPath(v.search, max(1, space)), strong}, {"_", accent}, {found, faint}}
	case v.search != "":
		found := fmt.Sprintf("  %s of %s", number(len(s.found(s.active))), number(len(tab.items)))
		out = line{{margin, plain}, {"/ ", faint}, {cutPath(v.search, max(1, s.listColumns()-width(margin)-2-width(found))), strong}, {found, faint}}
	case s.live != nil && len(tab.items) > 0:
		out = line{{margin, plain}, {clean(s.live.list.Head), strong}}.cut(s.listColumns())
	case s.only && len(tab.items) > 0:
		out = line{{margin, plain}, {plural(len(tab.items), "possible problem"), strong}}
		if s.leftOut > 0 {
			out = append(out, span{fmt.Sprintf("  %d left out", s.leftOut), faint})
		}
	case s.shape() == wideWindow && len(tab.items) > 0:
		about := "the newest first"
		switch {
		case s.active == securityPage:
			about = "possible problems"
		case s.active == requestsPage:
			if n := failed(tab.items); n > 0 {
				about = number(n) + " failed"
			}
		}
		out = line{{tabNames[s.active], strong}, {"  " + about, faint}}
	default:
		return nil
	}
	if s.bodyRows() >= 16 {
		return []line{out, nil}
	}
	return []line{out}
}

// failed counts the requests with a problem.
func failed(items []item) int {
	n := 0
	for _, it := range items {
		if it.dot == red || it.dot == yellow {
			n++
		}
	}
	return n
}

// keys are the keys that work now, the most important first.
func (s *Screen) keys() []hint {
	v := s.tabs[s.active]
	it, any := s.chosen()
	small := s.shape() == smallWindow
	if s.typing {
		return []hint{{"Enter", "done"}, {"↑↓", "choose"}, {"Esc", "show all"}}
	}
	if s.menu {
		return []hint{{"↑↓", "choose"}, {"→", "to the list"}, {"q", "quit"}}
	}
	if s.live != nil && s.live.ask != nil {
		return []hint{{"y", s.live.ask.Yes}, {"n", "no, change nothing"}}
	}
	var out []hint
	switch {
	case v.open && small:
		out = []hint{{"↑↓", "scroll"}, {"Esc", "back"}}
	case v.open:
		out = []hint{{"↑↓", "scroll"}, {"←", "back"}}
	case !any:
		out = []hint{{"↑↓", "scroll"}}
	case small:
		out = []hint{{"↑↓", "choose"}, {"Enter", "open"}}
	default:
		out = []hint{{"↑↓", "choose"}, {"→", "answer"}}
	}
	if any && s.opens(it) && (v.open || !small) {
		out = append(out, hint{"Enter", "open in " + s.editor})
	}
	if any && s.copies && it.fix != "" {
		out = append(out, hint{"c", "copy the fix"})
	}
	if !v.open && v.search != "" {
		out = append(out, hint{"Esc", "show all"})
	}
	if s.only {
		if any && len(it.places) > 1 {
			out = append(out, hint{"n p", "next place"})
		}
		if any && s.live == nil {
			out = append(out, hint{"h", "leave out"})
		}
		if s.live != nil {
			if any {
				out = append(out, s.liveHints(it)...)
			}
			switch {
			case s.live.More == "":
			case s.live.all:
				out = append(out, hint{"a", s.live.Less})
			default:
				out = append(out, hint{"a", s.live.More})
			}
		}
		if any && !v.open {
			out = append(out, hint{"/", "search"})
		}
		return append(out, hint{"q", "quit"})
	}
	out = append(out, hint{"Tab", "switch"})
	if any && !v.open {
		out = append(out, hint{"/", "search"})
	}
	if s.active != requestsPage { // new requests appear without it
		out = append(out, hint{"r", "read again"})
	}
	return append(out, hint{"q", "quit"})
}

// list lays out the list of the active tab, or its notes if there is nothing in it.
func (s *Screen) list() page {
	tab, v := s.tab(s.active), s.tabs[s.active]
	look := s.wholeWindow()
	small := s.shape() == smallWindow
	if !small {
		look = room{min(s.paneColumns(), maxText), 0, 0}
	}
	if tab == nil {
		says := "Reading the project…"
		if s.live != nil {
			says = "Oopsdex is looking…"
		}
		return page{lines: []line{{{strings.Repeat(" ", look.heading) + says, plain}}}}
	}
	items := s.found(s.active)
	switch {
	case len(tab.items) == 0:
		return page{lines: s.layout(tab.notes, look)}
	case len(items) == 0:
		return page{lines: s.layout([]block{{heading, "Nothing found"}, {remark, "Esc shows the whole list again."}}, look)}
	}

	columns, margin := s.columns-1, " "
	if !small {
		columns, margin = s.listColumns(), ""
		look.columns = columns
	}
	// With enough room, an empty line between the items makes them easier to read.
	roomy := 3*len(items) <= s.listRows()
	var p page
	for i, it := range items {
		first, selected := len(p.lines), i == v.selected
		bar, text := faint, plain
		if selected {
			bar, text = s.bar(!v.open && !s.menu), strong
			it, _ = s.chosen() // at the place that the answer shows
		}
		p.lines = append(p.lines, line{{margin + mark(selected), bar}, {"● ", it.dot}, {clean(it.title), text}}.cut(columns))
		facts := append(line{{margin + mark(selected) + "  ", bar}}, s.facts(it, columns-3-len(margin), !small)...)
		p.lines = append(p.lines, facts)
		p.items = append(p.items, lineRange{first, first + 1})
		if roomy {
			p.lines = append(p.lines, nil)
		}
	}
	if v.search != "" {
		return p // the notes are about the whole list
	}
	notes := s.layout(tab.notes, look)
	if roomy && len(notes) > 0 && len(notes[0]) == 0 {
		notes = notes[1:]
	}
	p.lines = append(p.lines, notes...)
	return p
}

// answerOf is what an answer depends on.
type answerOf struct {
	shape                 shape
	columns, tab, version int
	open                  bool
	id                    string
	place                 int
}

// answer lays out everything about the selected item. The body of a request can be very long, so it stays until something
// changes.
func (s *Screen) answer() []line {
	it, ok := s.chosen()
	if !ok {
		return nil
	}
	now := answerOf{s.shape(), s.columns, s.active, s.version, s.tabs[s.active].open, it.id, s.tabs[s.active].place}
	if s.laidOut == nil || s.answerOf != now {
		s.laidOut, s.answerOf = s.layOutAnswer(it), now
	}
	return s.laidOut
}

func (s *Screen) layOutAnswer(it item) []line {
	if s.live != nil && s.live.ask != nil {
		ask := s.live.ask.Ask
		it.print = func(w io.Writer, _ int) { ask(w) }
	}
	if it.print != nil {
		if s.shape() != smallWindow {
			out := s.printed(it, min(s.answerColumns(), maxText))
			if s.tabs[s.active].open && len(out) > 0 && len(out[0]) > 0 { // the arrows work here now
				out[0] = append(line{{mark(true) + " ", accent}}, out[0][1:]...)
			}
			return out
		}
		out := s.printed(it, min(s.columns-3, maxText))
		for i, l := range out {
			if len(l) > 0 {
				out[i] = append(line{{" ", plain}}, l...)
			}
		}
		return out
	}
	if s.shape() == smallWindow {
		var out []line
		start := line{{"  ", plain}, {"● ", it.dot}}
		for _, l := range (line{{clean(it.title), strong}}).wrap(s.columns - 6) {
			out = append(out, append(slices.Clip(start), l...))
			start = line{{"    ", plain}}
		}
		out = append(out, append(line{{"    ", plain}}, s.facts(it, s.columns-5, false)...), nil)
		return append(out, s.layout(it.detail, s.wholeWindow())...)
	}

	columns := min(s.answerColumns(), maxText)
	var out []line
	if s.tabs[s.active].open {
		for _, l := range (line{{clean(it.title), strong}}).wrap(columns - 1) {
			out = append(out, append(line{{mark(true), accent}}, l...))
		}
	} else {
		out = (line{{clean(it.title), strong}}).wrap(columns)
	}
	facts := strings.Join(it.facts, " · ")
	if it.file != "" {
		file := clean(it.at.file)
		if it.at.line > 0 {
			file = fmt.Sprintf("%s:%d", file, it.at.line)
		}
		facts = clean(it.facts[0]) // the others introduce the file, like "newest"
		if both := (line{{file, code}, {"  " + facts, faint}}); both.width() <= columns {
			out, facts = append(out, both), ""
		} else {
			out = append(out, (line{{file, code}}).wrap(columns)...)
		}
	}
	if facts != "" {
		out = append(out, (line{{clean(facts), faint}}).wrap(columns)...)
	}
	return append(append(out, nil), s.layout(it.detail, room{columns, 0, 0})...)
}

// bar is how the bar in front of something selected looks. It has a color where the arrows work now.
func (s *Screen) bar(here bool) style {
	if here {
		return accent
	}
	return faint
}

// mark is the bar in front of the selected item. It isn't only a color, so it
// also works without colors.
func mark(selected bool) string {
	if selected {
		return "▌"
	}
	return " "
}

// facts is the line below a title: how often and where. In a narrow space the file name matters more than the rest. A short
// one only has the name of the file, if the whole path doesn't fit: the answer next to it has all of it.
func (s *Screen) facts(it item, columns int, short bool) line {
	facts := it.facts
	file := clean(it.file)
	if file == "" {
		for len(facts) > 1 && width(strings.Join(facts, " · ")) > columns {
			facts = facts[:len(facts)-1]
		}
		return line{{clean(strings.Join(facts, " · ")), faint}}.cut(columns)
	}
	whole := strings.Join(facts, " · ") + " · " + file
	if short && width(whole) > columns {
		file = path.Base(file)
	}
	for len(facts) > 0 && width(strings.Join(facts, " · "))+3+min(width(file), 20) > columns {
		facts = facts[:len(facts)-1]
	}
	text := ""
	if len(facts) > 0 {
		text = strings.Join(facts, " · ") + " · "
		if n := len(facts); n > 1 && n == len(it.facts) {
			text = strings.Join(facts, " · ") + ": "
		}
	}
	return line{{clean(text) + cutPath(file, columns-width(text)), faint}}
}

// headings are the headings with a color of their own, like in the results of the commands.
var headings = map[string]style{"Risk": strongRed, "Cause": strongYellow, "Fix": strongGreen}

// layout turns blocks into lines that fit.
func (s *Screen) layout(blocks []block, look room) []line {
	var out []line
	add := func(indent int, lines ...line) {
		for _, l := range lines {
			if len(l) > 0 {
				l = append(line{{strings.Repeat(" ", indent), plain}}, l...)
			}
			out = append(out, l)
		}
	}
	for i, b := range blocks {
		columns, indent := look.columns, look.text
		if i > 0 && blocks[i-1].kind == place && (b.kind == literal || b.kind == remark) {
			columns, indent = columns-2, indent+2 // it belongs to the place above
		}
		text := strings.ReplaceAll(b.text, "\n", " ")
		switch b.kind {
		case heading:
			st, ok := headings[text]
			if !ok {
				st = strong
			}
			add(look.heading, line{{clean(text), st}}.wrap(columns)...)
		case paragraphs:
			add(look.text, markdown(b.text, columns, s.color)...)
		case literal:
			add(indent, line{{clean(text), code}}.wrap(columns)...)
		case source:
			for _, text := range strings.Split(b.text, "\n") {
				text = clean(text)
				body := strings.TrimLeft(text, " ")
				hang := min(len(text)-len(body), columns/2)
				add(indent+hang, line{{body, code}}.wrap(columns-hang)...)
			}
		case place:
			add(look.text, line{{clean(text), plain}}.wrap(columns)...)
		case remark:
			for _, l := range markdown(b.text, columns, s.color) {
				for i := range l {
					if l[i].style == plain {
						l[i].style = faint
					}
				}
				add(indent, l)
			}
		case gap:
			out = append(out, nil)
		}
	}
	return out
}
