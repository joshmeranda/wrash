package wrash

import (
	"io"
	"testing"

	prompt "github.com/joshmeranda/go-prompt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var entries = []*Entry{
	{
		Base: "foo",
		Cmd:  "a",
	},
	{
		Base: "bar",
		Cmd:  "a",
	},
	{
		Base: "foo",
		Cmd:  "b",
	},
}

func TestHistoryAdd(t *testing.T) {
	base := "foo"

	t.Run("Unique", func(t *testing.T) {
		h := NewHistory(base, io.Discard, []*Entry{}).(*history)
		assert.Equal(t, []*Entry{
			{
				Base: base,
			},
		}, h.entries)

		h.Add("bar")
		assert.Equal(t, []*Entry{
			{
				Base: base,
				Cmd:  "bar",
			},
			{
				Base: base,
			},
		}, h.entries)

		h.Add("!!help")
		assert.Equal(t, []*Entry{
			{
				Base: base,
				Cmd:  "bar",
			},
			{
				Cmd: "!!help",
			},
			{
				Base: base,
			},
		}, h.entries)
	})

	t.Run("DuplicateSameBase", func(t *testing.T) {
		h := NewHistory(base, io.Discard, []*Entry{
			{
				Base: "foo",
				Cmd:  "a",
			},
		}).(*history)
		assert.Equal(t, []*Entry{
			{
				Base: base,
				Cmd:  "a",
			},
			{
				Base: base,
			},
		}, h.entries)

		h.Add("a")
		assert.Equal(t, []*Entry{
			{
				Base: base,
				Cmd:  "a",
			},
			{
				Base: base,
			},
		}, h.entries)
	})

	t.Run("DuplicateDifferentBase", func(t *testing.T) {
		h := NewHistory(base, io.Discard, []*Entry{
			{
				Base: "foo",
				Cmd:  "a",
			},
			{
				Base: "bar",
				Cmd:  "a",
			},
		}).(*history)
		assert.Equal(t, []*Entry{
			{
				Base: base,
				Cmd:  "a",
			},
			{
				Base: "bar",
				Cmd:  "a",
			},
			{
				Base: base,
			},
		}, h.entries)

		h.Add("a")
		assert.Equal(t, []*Entry{
			{
				Base: base,
				Cmd:  "a",
			},
			{
				Base: "bar",
				Cmd:  "a",
			},
			{
				Base: base,
			},
		}, h.entries)
	})
}

func TestHistoryOlder(t *testing.T) {
	t.Run("BaseFoo", func(t *testing.T) {
		h := NewHistory("foo", io.Discard, entries)

		buf := prompt.NewBuffer()
		buf.InsertText("", false, true)

		older, ok := h.Older(buf)
		require.True(t, ok)
		require.Equal(t, "b", older.Text())

		older, ok = h.Older(buf)
		require.True(t, ok)
		require.Equal(t, "a", older.Text())

		older, ok = h.Older(buf)
		require.False(t, ok)
		require.Equal(t, "", older.Text())
	})

	t.Run("BaseBar", func(t *testing.T) {
		h := NewHistory("bar", io.Discard, entries)

		buf := prompt.NewBuffer()
		buf.InsertText("", false, true)

		older, ok := h.Older(buf)
		require.True(t, ok)
		require.Equal(t, "a", older.Text())

		older, ok = h.Older(buf)
		require.False(t, ok)
		require.Equal(t, "", older.Text())
	})

	t.Run("BaseFooWithChanges", func(t *testing.T) {
		h := NewHistory(
			"foo", io.Discard, []*Entry{
				{
					Base:    "foo",
					Cmd:     "a",
					changes: "A",
				},
			},
		)

		buf := prompt.NewBuffer()
		buf.InsertText("", false, true)

		older, ok := h.Older(buf)
		require.True(t, ok)
		require.Equal(t, "A", older.Text())
	})
}

func TestHistoryNewer(t *testing.T) {
	t.Run("WrappedCommandFoo", func(t *testing.T) {
		h := NewHistory("foo", io.Discard, entries).(*history)
		h.current = 0

		buf := prompt.NewBuffer()
		buf.InsertText("", false, true)

		newer, ok := h.Newer(buf)
		require.True(t, ok)
		require.Equal(t, "b", newer.Text())

		newer, ok = h.Newer(buf)
		require.True(t, ok)
		require.Equal(t, "", newer.Text())

		newer, ok = h.Newer(buf)
		require.False(t, ok)
		require.Equal(t, "", newer.Text())
	})

	t.Run("WrappedCommandBar", func(t *testing.T) {
		h := NewHistory("bar", io.Discard, entries).(*history)
		h.current = 0

		buf := prompt.NewBuffer()
		buf.InsertText("", false, true)

		newer, ok := h.Newer(buf)
		require.True(t, ok)
		require.Equal(t, "a", newer.Text())

		newer, ok = h.Newer(buf)
		require.True(t, ok)
		require.Equal(t, "", newer.Text())

		newer, ok = h.Newer(buf)
		require.False(t, ok)
		require.Equal(t, "", newer.Text())
	})

	t.Run("BaseFooWithChanges", func(t *testing.T) {
		h := NewHistory(
			"foo", io.Discard, []*Entry{
				{},
				{
					Base:    "foo",
					Cmd:     "a",
					changes: "A",
				},
			},
		).(*history)
		h.current = 0

		buf := prompt.NewBuffer()
		buf.InsertText("", false, true)

		older, ok := h.Newer(buf)
		require.True(t, ok)
		require.Equal(t, "A", older.Text())
	})
}

func TestHistoryPrefix(t *testing.T) {
	h := NewHistory("git", io.Discard, []*Entry{
		{Base: "git", Cmd: "git status"},
		{Base: "git", Cmd: "git push"},
		{Base: "git", Cmd: "git pull --ff upstream main"},
		{Base: "other", Cmd: "git push origin"},
		{Cmd: "!!help"},
		{Base: "git", Cmd: "git pull"},
		{Base: "git", Cmd: "git rebase"},
	})

	buf := prompt.NewBuffer()
	buf.InsertText("git p", false, true)
	for _, want := range []string{"git pull", "git pull --ff upstream main", "git push"} {
		older, ok := h.Older(buf)
		require.True(t, ok)
		require.Equal(t, want, older.Text())
		buf = older
	}

	buf, ok := h.Older(buf)
	require.False(t, ok)
	require.Equal(t, "git push", buf.Text())

	for _, want := range []string{"git pull --ff upstream main", "git pull", "git p"} {
		newer, ok := h.Newer(buf)
		require.True(t, ok)
		require.Equal(t, want, newer.Text())
		buf = newer
	}
}

func TestHistoryPrefixAfterAdd(t *testing.T) {
	h := NewHistory("git", io.Discard, nil)
	h.Add("pull", "rebase")
	buf := prompt.NewBuffer()
	buf.InsertText("p", false, true)

	older, ok := h.Older(buf)
	require.True(t, ok)
	require.Equal(t, "pull", older.Text())
}

func TestHistoryPrefixNoMatch(t *testing.T) {
	h := NewHistory("git", io.Discard, []*Entry{
		{Cmd: "!!help"},
		{Base: "git", Cmd: "pull"},
	})
	buf := prompt.NewBuffer()
	buf.InsertText("ull", false, true)

	older, ok := h.Older(buf)
	require.False(t, ok)
	require.Equal(t, "ull", older.Text())

	// A failed search should leave us on the draft, free to try another prefix.
	buf = prompt.NewBuffer()
	buf.InsertText("!!h", false, true)
	older, ok = h.Older(buf)
	require.True(t, ok)
	require.Equal(t, "!!help", older.Text())
}

func TestHistoryFullTraverse(t *testing.T) {
	history := NewHistory("foo", io.Discard, []*Entry{
		{
			Base:    "foo",
			Cmd:     "abc a",
			changes: "abc xyz",
		},
		{
			Base: "bar",
			Cmd:  "abc a",
		},
		{
			Base: "foo",
			Cmd:  "abc b",
		},
	})

	buf := prompt.NewBuffer()
	buf.InsertText("abc", false, true)

	older, found := history.Older(buf)
	assert.True(t, found)
	assert.Equal(t, "abc b", older.Text())

	older, found = history.Older(older)
	assert.True(t, found)
	assert.Equal(t, "abc xyz", older.Text())

	older, found = history.Older(older)
	assert.False(t, found)
	assert.Equal(t, "abc xyz", older.Text())

	newer, found := history.Newer(older)
	assert.True(t, found)
	assert.Equal(t, "abc b", newer.Text())

	newer, found = history.Newer(newer)
	assert.True(t, found)
	assert.Equal(t, "abc", newer.Text())
}
