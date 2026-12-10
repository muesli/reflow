package truncate

import (
	"bytes"
	"io"

	"github.com/mattn/go-runewidth"

	"github.com/muesli/reflow/ansi"
)

type Writer struct {
	width uint
	tail  string

	curWidth      uint
	lineTruncated bool
	ansiClosed    bool

	ansiWriter *ansi.Writer
	buf        bytes.Buffer
	ansi       bool
}

func NewWriter(width uint, tail string) *Writer {
	w := &Writer{
		width: width,
		tail:  tail,
	}
	w.ansiWriter = &ansi.Writer{
		Forward: &w.buf,
	}
	return w
}

func NewWriterPipe(forward io.Writer, width uint, tail string) *Writer {
	return &Writer{
		width: width,
		tail:  tail,
		ansiWriter: &ansi.Writer{
			Forward: forward,
		},
	}
}

// Bytes is shorthand for declaring a new default truncate-writer instance,
// used to immediately truncate a byte slice.
func Bytes(b []byte, width uint) []byte {
	return BytesWithTail(b, width, []byte(""))
}

// Bytes is shorthand for declaring a new default truncate-writer instance,
// used to immediately truncate a byte slice. A tail is then added to the
// end of the byte slice.
func BytesWithTail(b []byte, width uint, tail []byte) []byte {
	f := NewWriter(width, string(tail))
	_, _ = f.Write(b)

	return f.Bytes()
}

// String is shorthand for declaring a new default truncate-writer instance,
// used to immediately truncate a string.
func String(s string, width uint) string {
	return StringWithTail(s, width, "")
}

// StringWithTail is shorthand for declaring a new default truncate-writer instance,
// used to immediately truncate a string. A tail is then added to the end of the
// string.
func StringWithTail(s string, width uint, tail string) string {
	return string(BytesWithTail([]byte(s), width, []byte(tail)))
}

// Write truncates content at the given printable cell width, leaving any
// ansi sequences intact.
func (w *Writer) Write(b []byte) (int, error) {
	tw := ansi.PrintableRuneWidth(w.tail)
	var limit uint
	if w.width >= uint(tw) {
		limit = w.width - uint(tw)
	}

	for _, c := range string(b) {
		if c == '\n' {
			w.lineTruncated = false
			w.curWidth = 0
			if w.ansiWriter == nil || w.ansiWriter.LastSequence() == "" {
				w.ansiClosed = false
			}
			if err := w.writeString("\n"); err != nil {
				return 0, err
			}
			continue
		}

		if c == '\r' {
			if err := w.writeString("\r"); err != nil {
				return 0, err
			}
			continue
		}

		if w.lineTruncated {
			if c == ansi.Marker || w.ansi {
				if c == ansi.Marker {
					w.ansi = true
				} else if ansi.IsTerminator(c) {
					w.ansi = false
				}
				if w.ansiWriter != nil {
					origForward := w.ansiWriter.Forward
					w.ansiWriter.Forward = io.Discard
					_, _ = w.ansiWriter.Write([]byte(string(c)))
					w.ansiWriter.Forward = origForward
				}
			}
			continue
		}

		if c == ansi.Marker {
			// ANSI escape sequence
			if w.ansiClosed && w.ansiWriter != nil && w.ansiWriter.LastSequence() != "" {
				w.ansiWriter.RestoreAnsi()
			}
			w.ansiClosed = false
			w.ansi = true
		} else if w.ansi {
			if ansi.IsTerminator(c) {
				// ANSI sequence terminated
				w.ansi = false
			}
		} else {
			rw := uint(runewidth.RuneWidth(c))
			if w.curWidth+rw > limit {
				w.lineTruncated = true
				if len(w.tail) > 0 {
					if err := w.writeString(w.tail); err != nil {
						return 0, err
					}
				}
				if !w.ansiClosed && w.ansiWriter != nil && w.ansiWriter.LastSequence() != "" {
					w.ansiWriter.ResetAnsi()
					w.ansiClosed = true
				}
				continue
			}

			if w.ansiClosed && w.ansiWriter != nil && w.ansiWriter.LastSequence() != "" {
				w.ansiWriter.RestoreAnsi()
			}
			w.ansiClosed = false
			w.curWidth += rw
		}

		if err := w.writeString(string(c)); err != nil {
			return 0, err
		}
	}

	return len(b), nil
}

func (w *Writer) writeString(s string) error {
	if w.ansiWriter != nil {
		_, err := w.ansiWriter.Write([]byte(s))
		return err
	}
	_, err := w.buf.WriteString(s)
	return err
}

// Bytes returns the truncated result as a byte slice.
func (w *Writer) Bytes() []byte {
	return w.buf.Bytes()
}

// String returns the truncated result as a string.
func (w *Writer) String() string {
	return w.buf.String()
}
