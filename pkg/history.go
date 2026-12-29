package wrash

import (
	"fmt"
	"io"
	"os"
	"strings"

	prompt "github.com/joshmeranda/go-prompt"
	"gopkg.in/yaml.v3"
)

type Entry struct {
	Base string
	Cmd  string

	changes string
}

type history struct {
	entries []*Entry

	current int
	base    string

	w io.Writer
}

type WriterFunc func([]byte) (int, error)

func (f WriterFunc) Write(b []byte) (int, error) {
	return f(b)
}

func NewHistoryWriter(path string) io.Writer {
	return WriterFunc(func(b []byte) (int, error) {
		if err := os.WriteFile(path, b, 0666); err != nil {
			return 0, fmt.Errorf("could not sync history: %w", err)
		}

		return 0, nil
	})
}

func NewHistory(base string, w io.Writer, entries []*Entry) prompt.History {
	newEntries := make([]*Entry, len(entries), len(entries)+1)
	copy(newEntries, entries)
	newEntries = append(newEntries, &Entry{
		Base: base,
	})

	return &history{
		entries: newEntries,

		current: len(newEntries) - 1,
		base:    base,

		w: w,
	}
}

func (h *history) Add(inputs ...string) {
	h.entries = h.entries[:len(h.entries)-1]

	var lastEntry *Entry
	if len(h.entries) >= 1 {
		lastEntry = h.entries[len(h.entries)-1]
	}

	for _, s := range inputs {
		if s == "" || lastEntry != nil && s == lastEntry.Cmd {
			continue
		}

		base := h.base
		if isBuiltin(s) {
			base = ""
		}

		h.entries = append(h.entries, &Entry{
			Base: base,
			Cmd:  s,
		})
	}
	h.entries = append(h.entries, &Entry{
		Base: h.base,
	})
	h.current = len(h.entries) - 1
}

func (h *history) Clear() {
	h.current = len(h.entries) - 1
	for _, entry := range h.entries {
		entry.changes = ""
	}
}

func (h *history) Older(buf *prompt.Buffer) (*prompt.Buffer, bool) {
	return h.move(buf, -1)
}

func (h *history) Newer(buf *prompt.Buffer) (*prompt.Buffer, bool) {
	return h.move(buf, 1)
}

func (h *history) move(buf *prompt.Buffer, step int) (*prompt.Buffer, bool) {
	// The last entry holds the draft. Keep its prefix as we browse, even
	// when the buffer now contains a whole command from history.
	h.entries[h.current].changes = buf.Text()
	prefix := h.entries[len(h.entries)-1].changes

	for i := h.current + step; i >= 0 && i < len(h.entries); i += step {
		next := h.entries[i]
		if next.Base != h.base && !isBuiltin(next.Cmd) {
			continue
		}

		text := next.Cmd
		if next.changes != "" {
			text = next.changes
		}
		if !strings.HasPrefix(text, prefix) {
			continue
		}

		h.current = i
		result := prompt.NewBuffer()
		result.InsertText(text, false, true)
		return result, true
	}

	return buf, false
}

// todo: read the curent contents and reconcile with the new contents (will want to add some type of ordering mechanism)
func (h *history) Sync() error {
	data, err := yaml.Marshal(h.entries[:len(h.entries)-1])
	if err != nil {
		return fmt.Errorf("could not marshal history entries: %w", err)
	}

	if _, err := h.w.Write(data); err != nil {
		return fmt.Errorf("could not sync history: %w", err)
	}

	return nil
}
