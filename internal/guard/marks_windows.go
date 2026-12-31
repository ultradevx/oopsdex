package guard

import (
	"fmt"
	"io"
	"os"
)

// zoneMark is the stream where Windows keeps where a file came from.
const zoneMark = "Zone.Identifier"

func readMarks(file string) map[string][]byte {
	f, err := os.Open(file + ":" + zoneMark)
	if err != nil {
		return nil
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 64<<10))
	if err != nil {
		return nil
	}
	return map[string][]byte{zoneMark: data}
}

// writeMarks writes them again. Without them, Windows wouldn't warn about the file any more.
func writeMarks(file string, marks map[string][]byte) error {
	data, ok := marks[zoneMark]
	if !ok {
		return nil
	}
	if err := os.WriteFile(file+":"+zoneMark, data, 0o600); err != nil {
		return fmt.Errorf("the mark that says where the file came from: %w", err)
	}
	return nil
}
