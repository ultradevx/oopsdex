package redact

import (
	"regexp"
	"strings"
)

var (
	// cardNumber is how a card number is written: in one piece, or in groups that are all
	// split by spaces or all by dashes.
	cardNumber = regexp.MustCompile(`\d{4}(?: \d{4}){2}(?: \d{1,4}){1,2}|\d{4}(?:-\d{4}){2}(?:-\d{1,4}){1,2}` +
		`|\d{4} \d{6} \d{4,5}|\d{4}-\d{6}-\d{4,5}|\d{13,19}`)
	ibanStart = regexp.MustCompile(`[A-Z]{2}\d{2}`)
)

// ibanLength is how long the IBAN of each country is.
var ibanLength = map[string]int{
	"AD": 24, "AE": 23, "AL": 28, "AT": 20, "AZ": 28, "BA": 20, "BE": 16, "BG": 22, "BH": 22, "BR": 29,
	"BY": 28, "CH": 21, "CR": 22, "CY": 28, "CZ": 24, "DE": 22, "DK": 18, "DO": 28, "EE": 20, "EG": 29,
	"ES": 24, "FI": 18, "FO": 18, "FR": 27, "GB": 22, "GE": 22, "GI": 23, "GL": 18, "GR": 27, "GT": 28,
	"HR": 21, "HU": 28, "IE": 22, "IL": 23, "IQ": 23, "IS": 26, "IT": 27, "JO": 30, "KW": 30, "KZ": 20,
	"LB": 28, "LC": 32, "LI": 21, "LT": 20, "LU": 20, "LV": 21, "LY": 25, "MC": 27, "MD": 24, "ME": 22,
	"MK": 19, "MR": 27, "MT": 31, "MU": 30, "NL": 18, "NO": 15, "PK": 24, "PL": 28, "PS": 29, "PT": 25,
	"QA": 29, "RO": 24, "RS": 22, "SA": 24, "SC": 31, "SD": 18, "SE": 24, "SI": 19, "SK": 24, "SM": 27,
	"ST": 25, "SV": 28, "TL": 23, "TN": 24, "TR": 26, "UA": 29, "VA": 22, "VG": 24, "XK": 20,
}

// card hides a card number. Logs are full of long numbers, so it must pass the check of
// card numbers (Luhn), start like one of a card network does (2 to 6, so never like a
// timestamp of today), and stand on its own, not inside a longer word or number.
func (r *Redactor) card(found, before, after string) string {
	// Behind four groups of four, the next number can be the date or the code of the card.
	if len(found) > 19 && (found[4] == ' ' || found[4] == '-') {
		if short := r.card(found[:19], before, found[19:]+after); short != found[:19] {
			return short + found[19:]
		}
	}
	digits := strings.NewReplacer(" ", "", "-", "").Replace(found)
	// The cards that start with 2 have 16 digits. A time like 20261223142922 has 14 or 17.
	if len(digits) < 13 || len(digits) > 19 || digits[0] < '2' || digits[0] > '6' || digits[0] == '2' && len(digits) != 16 ||
		strings.Count(digits, digits[:1]) == len(digits) || !luhn(digits) {
		return found
	}
	if n := len(before); n > 0 && (isWordByte(before[n-1]) || n > 1 && (before[n-1] == '.' || before[n-1] == '-') && isWordByte(before[n-2])) {
		return found
	}
	if after != "" && (isWordByte(after[0]) || len(after) > 1 && (after[0] == '.' || after[0] == '-') && isWordByte(after[1])) {
		return found
	}
	r.Counts.Cards++
	return "[card]"
}

func luhn(digits string) bool {
	sum := 0
	for i := 0; i < len(digits); i++ {
		d := int(digits[len(digits)-1-i] - '0')
		if i%2 == 1 {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return sum%10 == 0
}

// ibans hides each IBAN of the line.
func (r *Redactor) ibans(line string) string {
	var b strings.Builder
	last := 0
	for _, at := range ibanStart.FindAllStringIndex(line, -1) {
		start := at[0]
		if start < last || start > 0 && isWordByte(line[start-1]) {
			continue
		}
		if end := ibanEnd(line, start); end > 0 {
			b.WriteString(line[last:start])
			b.WriteString("[iban]")
			last = end
			r.Counts.IBANs++
		}
	}
	if last == 0 {
		return line
	}
	return b.String() + line[last:]
}

// ibanEnd returns where the IBAN that begins at start ends, or 0 if there is none. It can
// be written in one piece, or in groups of four with a space or a dash between them.
func ibanEnd(line string, start int) int {
	length := ibanLength[line[start:start+2]]
	if length == 0 {
		return 0
	}
	iban := make([]byte, 0, length)
	i := start
	for ; i < len(line) && len(iban) < length; i++ {
		switch c := line[i]; {
		case isDigit(c) || c >= 'A' && c <= 'Z':
			iban = append(iban, c)
		case (c == ' ' || c == '-') && len(iban)%4 == 0 && line[i-1] != ' ' && line[i-1] != '-':
		default:
			return 0
		}
	}
	if len(iban) < length || i < len(line) && isWordByte(line[i]) {
		return 0
	}
	// The check of IBANs: with the first four signs moved to the end and the letters
	// written as numbers, A as 10, the rest after dividing by 97 is 1.
	rest := 0
	for _, c := range append(iban[4:len(iban):len(iban)], iban[:4]...) {
		if isDigit(c) {
			rest = (rest*10 + int(c-'0')) % 97
		} else {
			rest = (rest*100 + int(c-'A') + 10) % 97
		}
	}
	if rest != 1 {
		return 0
	}
	return i
}
