package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
)

func testTuiModel(streamers []string, spin bool) model {
	columns := []table.Column{
		{Title: "#", Width: 3},
		{Title: "Streamer", Width: 22},
		{Title: "Live?", Width: 8},
		{Title: "Title", Width: 37},
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(placeholderRows(streamers)),
		table.WithWidth(70),
		table.WithHeight(10),
		table.WithFocused(true),
	)

	s := spinner.New()
	s.Spinner = spinner.Dot

	return model{
		table:        t,
		keys:         keys,
		help:         help.New(),
		spinner:      s,
		spin:         spin,
		streamerlist: streamers,
	}
}

func TestPlaceholderRows(t *testing.T) {
	got := placeholderRows([]string{"foo", "bar", "baz"})
	want := []table.Row{
		{"0", "foo", "CHECKING", ""},
		{"1", "bar", "UNKNOWN", ""},
		{"2", "baz", "UNKNOWN", ""},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("placeholderRows() = %v, want %v", got, want)
	}

	if rows := placeholderRows(nil); len(rows) != 0 {
		t.Fatalf("placeholderRows(nil) = %v, want no rows", rows)
	}
}

func TestUpdateShowsResultsProgressively(t *testing.T) {
	m := testTuiModel([]string{"foo", "bar"}, true)
	m.index = 0

	updated, _ := m.Update(streamResultMsg{
		index: 0,
		row:   table.Row{"0", "foo", "LIVE", "First stream"},
	})
	m = updated.(model)

	rows := m.table.Rows()
	if len(rows) != 2 {
		t.Fatalf("table has %d rows, want 2", len(rows))
	}
	if rows[0][2] != "LIVE" || rows[0][3] != "First stream" {
		t.Fatalf("first row = %v, want the completed result", rows[0])
	}
	if rows[1][2] != "CHECKING" {
		t.Fatalf("second row status = %q, want CHECKING", rows[1][2])
	}
	if !m.spin || m.index != 1 {
		t.Fatalf("spin = %t, index = %d; want true and 1", m.spin, m.index)
	}
	if m.statusText != "Checking bar... " {
		t.Fatalf("statusText = %q, want %q", m.statusText, "Checking bar... ")
	}

	updated, _ = m.Update(streamResultMsg{
		index: 1,
		row:   table.Row{"1", "bar", "OFFLINE", ""},
	})
	m = updated.(model)

	rows = m.table.Rows()
	if rows[1][2] != "OFFLINE" {
		t.Fatalf("second row status = %q, want OFFLINE", rows[1][2])
	}
	if m.spin {
		t.Fatal("spin is still true after the last result")
	}
	if m.index != 0 {
		t.Fatalf("index = %d, want 0 after the last result", m.index)
	}
	if !strings.HasPrefix(m.statusText, "Last updated: ") {
		t.Fatalf("statusText = %q, want a last-updated message", m.statusText)
	}
}
