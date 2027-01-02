package qr

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

// TestQR compares our QR codes with those of another program, the package qrcode for Python.
func TestQR(t *testing.T) {
	for text, want := range map[string]string{
		"A": "1d4143e96ac06624",
		"bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq": "75033021a3969441",
		strings.Repeat("x", 62):                      "93b8f2cce9ff066b",
	} {
		code, err := Path(text)
		if err != nil {
			t.Fatal(err)
		}
		var rows [qrSize]uint64
		for _, part := range strings.Split(strings.TrimSuffix(code, "z"), "z") {
			var column, row, length int
			if _, err := fmt.Sscanf(part, "M%d %dh%d", &column, &row, &length); err != nil {
				t.Fatal(part, err)
			}
			for i := range length {
				rows[row] |= 1 << (qrSize - 1 - column - i)
			}
		}
		var all []string
		for _, row := range rows {
			all = append(all, fmt.Sprintf("%09x", row))
		}
		sum := sha256.Sum256([]byte(strings.Join(all, ",")))
		if got := hex.EncodeToString(sum[:8]); got != want {
			t.Errorf("the QR code of %q is another one: %s, not %s", text, got, want)
		}
	}
	for _, text := range []string{"", strings.Repeat("x", 63)} {
		if _, err := Path(text); err == nil {
			t.Errorf("a QR code can't have %d letters", len(text))
		}
	}
}
