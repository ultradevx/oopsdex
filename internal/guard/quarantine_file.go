package guard

import (
	"bufio"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"unicode/utf8"
)

// A file in quarantine is one file: a line that says what it is, a line with everything about it, and its bytes. The
// bytes are changed with a key, so nobody can start the file by accident, and no antivirus program finds the
// malware again and takes it away. The key is in the same file, because this isn't a secret.
const keptStart = "Oopsdex quarantine 1\n"

// keptFile is what is written about a file.
type keptFile struct {
	Kept
	RawFile []byte            `json:"raw_file,omitempty"` // its path, if it isn't a normal text
	Marks   map[string][]byte `json:"marks,omitempty"`
	Final   string            `json:"final,omitempty"` // where its folder really was, see finalPath
	Key     []byte            `json:"key"`
}

var errBroken = errors.New("this file in the quarantine is damaged, so Oopsdex can't bring it back")

func (k keptFile) stream() (cipher.Stream, error) {
	block, err := aes.NewCipher(k.Key)
	if err != nil {
		return nil, errBroken
	}
	return cipher.NewCTR(block, make([]byte, aes.BlockSize)), nil // each file has its own key
}

// writeKept writes a new file with everything from r. It gives the SHA-256 of what it read.
func writeKept(ctx context.Context, file string, k keptFile, r io.Reader) (sum string, err error) {
	k.Key = make([]byte, 32)
	rand.Read(k.Key)
	if !utf8.ValidString(k.File) {
		k.RawFile = []byte(k.File)
	}
	about, err := json.Marshal(k)
	if err != nil {
		return "", err
	}
	stream, err := k.stream()
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = f.WriteString(keptStart + string(about) + "\n")
	if err == nil {
		_, err = io.Copy(cipher.StreamWriter{S: stream, W: f}, io.TeeReader(untilStopped{ctx, r}, h))
	}
	if err == nil {
		err = f.Sync()
	}
	return hex.EncodeToString(h.Sum(nil)), errors.Join(err, f.Close())
}

const (
	// mostMarks is how much can belong to a file besides its content, like its icon on macOS.
	mostMarks = 32 << 20
	// mostAbout is the most that is read about a file. As text, the marks need more.
	mostAbout = 2 * mostMarks
)

// openKept reads what is written about a file, and gives a reader for its bytes.
func openKept(file string) (k keptFile, content io.Reader, close func(), err error) {
	f, err := os.Open(file)
	if err != nil {
		return keptFile{}, nil, nil, err
	}
	r := bufio.NewReader(f)
	start := make([]byte, len(keptStart))
	about, err := []byte(nil), errBroken
	if _, wrong := io.ReadFull(r, start); wrong == nil && string(start) == keptStart {
		about, err = readLine(r, mostAbout)
	}
	if err == nil {
		err = json.Unmarshal(about, &k)
	}
	var stream cipher.Stream
	if err == nil {
		stream, err = k.stream()
	}
	if err != nil {
		f.Close()
		return keptFile{}, nil, nil, errBroken
	}
	if k.RawFile != nil {
		k.File = string(k.RawFile)
	}
	return k, cipher.StreamReader{S: stream, R: r}, func() { f.Close() }, nil
}

// readLine reads one line, but not more than most.
func readLine(r *bufio.Reader, most int) ([]byte, error) {
	var line []byte
	for {
		piece, err := r.ReadSlice('\n')
		line = append(line, piece...)
		switch {
		case err == nil:
			return bytes.TrimSuffix(line, []byte("\n")), nil
		case !errors.Is(err, bufio.ErrBufferFull) || len(line) > most:
			return nil, errBroken
		}
	}
}

// checkKept reads the whole file again, and says whether it still has the same bytes as the file that was moved.
func checkKept(ctx context.Context, file, sum string) error {
	_, content, close, err := openKept(file)
	if err != nil {
		return err
	}
	defer close()
	h := sha256.New()
	if _, err := io.Copy(h, untilStopped{ctx, content}); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != sum {
		return errBroken
	}
	return nil
}
