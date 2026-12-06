// Package pyerr represents the Python exceptions the legacy design-system scripts
// raise, so the Go commands end with the same final traceback line and exit code.
package pyerr

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"syscall"
)

// Exception is an uncaught Python exception. Python prints a traceback whose last
// line is "Class: message" (or "Class" when the message is empty) and exits 1.
type Exception struct {
	Class string
	Msg   string
}

func (e *Exception) Error() string {
	if e.Msg == "" {
		return e.Class
	}
	return e.Class + ": " + e.Msg
}

// Exit is SystemExit: a string argument is printed to stderr and the status is 1;
// Code is used when Message is empty.
type Exit struct {
	Message string
	Code    int
}

func (e *Exit) Error() string { return e.Message }

// Raise panics with the exception; Recover turns it back into an error.
func Raise(class, msg string) { panic(&Exception{class, msg}) }

func Raisef(class, format string, args ...any) {
	panic(&Exception{class, fmt.Sprintf(format, args...)})
}

// SystemExit panics with a SystemExit carrying a message.
func SystemExit(msg string) { panic(&Exit{Message: msg, Code: 1}) }

// Recover converts a panic raised by this package into *err; other panics propagate.
func Recover(err *error) {
	if r := recover(); r != nil {
		switch v := r.(type) {
		case *Exception:
			*err = v
		case *Exit:
			*err = v
		default:
			panic(r)
		}
	}
}

var errnoNames = map[syscall.Errno]struct {
	class string
	text  string
}{
	syscall.ENOENT:    {"FileNotFoundError", "No such file or directory"},
	syscall.EISDIR:    {"IsADirectoryError", "Is a directory"},
	syscall.ENOTDIR:   {"NotADirectoryError", "Not a directory"},
	syscall.EACCES:    {"PermissionError", "Permission denied"},
	syscall.EPERM:     {"PermissionError", "Operation not permitted"},
	syscall.EEXIST:    {"FileExistsError", "File exists"},
	syscall.ENOTEMPTY: {"OSError", "Directory not empty"},
}

// OS converts an os/io error for path into the matching Python OSError subclass,
// formatted as "[Errno N] strerror: 'path'".
func OS(err error, path string) *Exception {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return &Exception{"OSError", err.Error()}
	}
	name, ok := errnoNames[errno]
	if !ok {
		name.class, name.text = "OSError", errno.Error()
	}
	return &Exception{name.class, fmt.Sprintf("[Errno %d] %s: %s", int(errno), name.text, Repr(path))}
}

// Check raises the Python form of err for path when err is not nil.
func Check(err error, path string) {
	if err != nil {
		panic(OS(err, path))
	}
}

// ReadBytes is Path.read_bytes().
func ReadBytes(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) {
			panic(OS(pe.Err, path))
		}
		panic(OS(err, path))
	}
	return data
}

// Repr is Python's repr() of a str.
func Repr(s string) string {
	quote := byte('\'')
	if strings.Contains(s, "'") && !strings.Contains(s, "\"") {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch {
		case r == rune(quote) || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x7f:
			b.WriteRune(r)
		case !printable(r):
			switch {
			case r <= 0xff:
				fmt.Fprintf(&b, `\x%02x`, r)
			case r <= 0xffff:
				fmt.Fprintf(&b, `\u%04x`, r)
			default:
				fmt.Fprintf(&b, `\U%08x`, r)
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte(quote)
	return b.String()
}

// printable approximates str.isprintable for non-ASCII runes: separators other than
// the ASCII space and the C0/C1 controls are not printable.
func printable(r rune) bool {
	if r >= 0x80 && r <= 0xa0 {
		return false
	}
	switch r {
	case 0xad, 0x2028, 0x2029, 0xfeff:
		return false
	}
	if r >= 0x2000 && r <= 0x200f {
		return false
	}
	if r >= 0xd800 && r <= 0xdfff {
		return false
	}
	return true
}
