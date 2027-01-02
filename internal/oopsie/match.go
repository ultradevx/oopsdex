// Package oopsie finds the answer to a question in handbook/oopsie/. It compares words, and never goes online. bot/match.js
// does the same for our website and our server. If you change one, change both: testdata/questions.json is for the tests of both.
package oopsie

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Most is how long a question can be, in bytes. A longer text is a log or a message.
const Most = 2000

const (
	sure      = 0.62 // from here, it is the answer
	maybe     = 0.34 // and from here, it is worth a question
	short     = 10   // words of a clear question
	mostMaybe = 3
	mostWords = 80
	close     = 0.06 // how much the small words count, like in "I have been hacked" and "am I hacked". Only the order changes with it
	unknown   = 0.45 // how much a word counts that is in no topic, compared with a rare one. People tell their whole story
)

// Matcher finds topics.
type Matcher struct {
	topics []handbook.Topic
	common map[string]bool
	same   map[string]string
	asks   []ask
	weight map[string]float64
	most   float64 // the weight of a word that only one topic has
}

type ask struct {
	topic int
	words []string
	every []string // the small words too
	not   bool     // it has a word like "not" itself
}

// Found is what fits a message.
type Found struct {
	Topic *handbook.Topic  // the answer, or nil
	Clear bool             // it is a short question with exactly this answer. Otherwise, there is more in the message
	Also  []handbook.Topic // with an answer: what else is in the message
	Maybe []handbook.Topic // without one: what somebody can mean, the best first
}

// New makes a Matcher.
func New(topics []handbook.Topic, words handbook.Words) *Matcher {
	m := &Matcher{topics: topics, common: map[string]bool{}, same: map[string]string{}, weight: map[string]float64{}}
	for _, w := range words.Common {
		m.common[w] = true
	}
	for _, group := range words.Same {
		for _, w := range group {
			m.same[stem(w)] = stem(group[0])
		}
	}
	in := map[string]int{} // how many topics have the word
	for i, t := range topics {
		has := map[string]bool{}
		for _, text := range append([]string{t.Title}, t.Asks...) {
			words, every := m.words(text)
			m.asks = append(m.asks, ask{i, words, every, slices.ContainsFunc(fields(text), func(w string) bool { return denials[w] })})
			for _, w := range words {
				has[w] = true
			}
		}
		for w := range has {
			in[w]++
		}
	}
	for w, n := range in {
		m.weight[w] = math.Log(1 + float64(len(topics))/float64(n))
	}
	m.most = math.Log(1 + float64(len(topics)))
	return m
}

// Find reads a message. People tell a story, like "Hi, a man called me. I gave him access. What now?" So it reads the whole text, and then
// each part alone. What is urgent comes first, and small talk only counts alone.
func (m *Matcher) Find(text string) Found {
	if len(text) > Most {
		return Found{}
	}
	whole, every := m.scores(text)
	best := slices.Clone(whole)
	fits := func(i int) bool { return whole[i] >= sure && every <= short } // the whole text is this question
	if parts := split(text); len(parts) > 1 {
		for _, part := range parts {
			scores, _ := m.scores(part)
			for i, s := range scores {
				best[i] = max(best[i], s)
			}
		}
	}
	var order []int
	something := slices.ContainsFunc(indexes(best), func(i int) bool { return best[i] >= maybe && !m.topics[i].Small })
	for i, s := range best {
		if s >= maybe && !(m.topics[i].Small && something && !fits(i)) {
			order = append(order, i)
		}
	}
	urgent := func(i int) int {
		switch t := m.topics[i]; {
		case best[i] < sure || !t.Urgent:
			return 0
		case t.First:
			return 2
		}
		return 1
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case urgent(a) != urgent(b) && !fits(a) && !fits(b): // in a story
			return urgent(b) - urgent(a)
		case fits(a) != fits(b):
			if fits(a) {
				return -1
			}
			return 1
		case best[a] > best[b]:
			return -1
		case best[a] < best[b]:
			return 1
		}
		return strings.Compare(m.topics[a].ID, m.topics[b].ID)
	})
	var f Found
	for n, i := range order[:min(len(order), mostMaybe)] {
		switch {
		case n == 0 && best[i] >= sure:
			f.Topic, f.Clear = &m.topics[i], fits(i)
		case f.Topic == nil:
			if !m.topics[i].Small { // nobody means "Hello" when they ask something else
				f.Maybe = append(f.Maybe, m.topics[i])
			}
		case best[i] >= sure && !f.Clear:
			f.Also = append(f.Also, m.topics[i])
		}
	}
	return f
}

func indexes(list []float64) []int {
	out := make([]int, len(list))
	for i := range out {
		out[i] = i
	}
	return out
}

// scores says how well a text fits each topic, and how many words it has.
func (m *Matcher) scores(text string) (scores []float64, count int) {
	words, every := m.words(text)
	not := denied(text, m)
	scores = make([]float64, len(m.topics))
	for _, a := range m.asks {
		s := max(m.score(words, a.words)+close*same(every, a.every), exact(every, a.every))
		if s >= sure && !a.not && slices.ContainsFunc(a.words, func(w string) bool { return not[w] }) {
			s = (sure + maybe) / 2 // "I was not hacked" is about it, but it isn't the same
		}
		scores[a.topic] = max(scores[a.topic], s)
	}
	return scores, len(every)
}

// denials are words that turn a sentence around. "can't" isn't one: "I can't open my files" is a problem.
var denials = map[string]bool{"not": true, "never": true, "didnt": true, "wasnt": true, "isnt": true, "arent": true, "havent": true, "hasnt": true}

// denied gives the words of a text that come right after such a word.
func denied(text string, m *Matcher) map[string]bool {
	out, left := map[string]bool{}, 0
	for _, w := range fields(text) {
		if denials[w] {
			left = 3
			continue
		}
		if left > 0 {
			left--
			out[m.plain(w)] = true
		}
	}
	return out
}

// split cuts a text into its sentences and their parts.
func split(text string) []string {
	var out []string
	for _, part := range cuts.Split(text, -1) {
		if strings.TrimSpace(part) != "" {
			out = append(out, part)
		}
	}
	return out
}

var cuts = regexp.MustCompile(`(?i)[.!?;,\n]+|\s(?:and|but|then|because|so)\s`)

// Worth says whether a text can be a question at all. "???" and "aaaaaaaaaaaaaa" never go to the AI.
func Worth(text string) bool {
	different, letters := map[rune]bool{}, 0
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) {
			letters++
			different[r] = true
		}
	}
	return len(different) >= 2 && (letters <= 12 || len(different) >= 5)
}

// score says how well a question fits one way to ask, from 0 to 1.
func (m *Matcher) score(question, ask []string) float64 {
	var both, all, want float64
	for _, w := range ask {
		want += m.weight[w]
	}
	for _, w := range question {
		in := slices.IndexFunc(ask, func(a string) bool { return a == w })
		if in < 0 && m.weight[w] == 0 { // a word that nobody knows can be a typo
			in = slices.IndexFunc(ask, func(a string) bool { return typo(a, w) })
		}
		switch {
		case in >= 0:
			both += m.weight[ask[in]]
			all += m.weight[ask[in]]
		case m.weight[w] > 0:
			all += m.weight[w]
		default:
			all += m.most * unknown
		}
	}
	if want == 0 || all == 0 {
		return 0
	}
	return both / (0.4*all + 0.6*want)
}

// same says how many words two texts share, from 0 to 1. It only says something if it is nearly everything.
func same(a, b []string) float64 {
	both := 0
	for _, w := range a {
		if slices.Contains(b, w) {
			both++
		}
	}
	if both == 0 {
		return 0
	}
	return float64(2*both) / float64(len(a)+len(b))
}

// exact is for a question like "What can you do?", which has only small words.
func exact(a, b []string) float64 {
	if len(a) > 0 && same(a, b) == 1 {
		return 1 + close
	}
	return 0
}

// words gives the words of a text that say something, and every word. Each one is there once.
func (m *Matcher) words(text string) (say, every []string) {
	for _, w := range fields(text) {
		common := m.common[w]
		w = m.plain(w)
		if slices.Contains(every, w) {
			continue
		}
		every = append(every, w)
		if !common {
			say = append(say, w)
		}
		if len(every) == mostWords {
			break
		}
	}
	return say, every
}

func fields(text string) []string {
	text = strings.NewReplacer("'", "", "’", "").Replace(strings.ToLower(text)) // "don't" is one word
	return strings.FieldsFunc(text, func(r rune) bool { return !unicode.In(r, unicode.L, unicode.M, unicode.N) })
}

// plain is the word that stands for all that mean the same.
func (m *Matcher) plain(w string) string {
	w = stem(w)
	if same, ok := m.same[w]; ok {
		return same
	}
	return w
}

// stem makes "scanning", "scanned" and "scans" the same word. It is only for English, and doesn't have to be a real word.
func stem(w string) string {
	if strings.ContainsFunc(w, func(r rune) bool { return r < 'a' || r > 'z' }) {
		return w
	}
	for _, end := range []string{"ing", "ed", "s"} {
		if short, ok := strings.CutSuffix(w, end); ok && len(short) >= 3 {
			w = short
			break
		}
	}
	if len(w) > 3 {
		w = strings.TrimSuffix(w, "e")
	}
	if n := len(w); n > 3 && w[n-1] == w[n-2] {
		w = w[:n-1]
	}
	return w
}

// typo says whether only one letter is wrong, missing, extra or swapped.
func typo(x, y string) bool {
	a, b := []rune(x), []rune(y)
	if min(len(a), len(b)) < 5 || len(a)-len(b) > 1 || len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	a, b = a[i:], b[i:]
	rest := func(r []rune, n int) string { return string(r[min(n, len(r)):]) }
	return rest(a, 1) == string(b) || string(a) == rest(b, 1) || rest(a, 1) == rest(b, 1) ||
		len(a) > 1 && len(b) > 1 && a[0] == b[1] && a[1] == b[0] && rest(a, 2) == rest(b, 2)
}
