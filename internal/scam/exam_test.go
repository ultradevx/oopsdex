package scam

import "testing"

// These invented messages were written after the signs, to see how good they are. At the first try, it warned about 45
// of the 70 scams, and about none of the 75 others. Then the signs learned from them, so now they are normal tests. A new
// sign needs new messages to know how good it really is.
func TestExam(t *testing.T) {
	signs := load(t)
	for _, text := range tests(t).Exam.Scams {
		if r := Look(text, signs); r.Level == LevelNone {
			t.Errorf("no warning: %s", text)
		}
	}
	for _, text := range tests(t).Exam.Fine {
		if r := Look(text, signs); r.Level != LevelNone {
			t.Errorf("a false warning (%s): %s\n  %+v", r.Level, text, r.Signs)
		}
	}
}
