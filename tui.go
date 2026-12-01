package main

import (
	"os/exec"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Resutls of checking each streamer
type streamResultMsg struct {
	index int
	row   table.Row
}

type model struct {
	table        table.Model
	keys         keyMap
	help         help.Model
	statusText   string
	spinner      spinner.Model
	spin         bool
	index        int
	streamerlist []string
}

func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.ClearScreen, m.spinner.Tick}
	if len(m.streamerlist) > 0 {
		cmds = append(cmds, refreshStreamer(m.streamerlist[0], 0))
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// let it like that for now seems fine
		hMin := findMin(msg.Height-7, len(m.streamerlist)+2)
		if hMin <= 0 {
			hMin = 10
		}
		m.table.SetWidth(msg.Width - 4)
		m.table.SetHeight(hMin)
		m.table.SetColumns(
			[]table.Column{
				{Title: "#", Width: 3},
				{Title: "Streamer", Width: 22},
				{Title: "Live?", Width: 8},
				{Title: "Title", Width: msg.Width - 45}, // all the other fields + borders + padding = 45
			},
		)
		statusStyle = statusStyle.Width(msg.Width - 4)
		cmds = append(cmds, tea.ClearScreen)
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "k", "u", "d", tea.KeyUp.String(), tea.KeyDown.String():
			m.table, cmd = m.table.Update(msg)
			cmds = append(cmds, cmd)
		case "ctrl+f":
			err := exec.Command("xdg-open", "https://www.twitch.tv/directory/following/live").Start()
			if err != nil {
				cmds = append(cmds, tea.Println(err))
			}
		case "f5": // refresh the table
			if !m.spin && len(m.streamerlist) > 0 {
				m.spin = true
				m.index = 0
				rows := m.table.Rows()
				if len(rows) > 0 {
					rows[0][2] = "CHECKING"
					m.table.SetRows(rows)
				}
				m.statusText = "Checking " + m.streamerlist[0] + "... "
				cmds = append(cmds, refreshStreamer(m.streamerlist[0], 0), m.spinner.Tick)
			}
		case "q", "ctrl+c", "ctrl+d": // quit
			return m, tea.Quit
		case "enter": // select and open to default browser
			row := m.table.SelectedRow()
			if row == nil {
				break // no results yet
			}
			m.statusText = "You selected " + row[1]
			err := exec.Command("xdg-open", url+row[1]).Start()
			if err != nil {
				cmds = append(cmds, tea.Println(err))
			}
		}
	case streamResultMsg:
		rows := m.table.Rows()
		if msg.index >= 0 && msg.index < len(rows) {
			rows[msg.index] = msg.row
		}

		if m.index >= len(m.streamerlist)-1 {
			m.spin = false
			m.index = 0
			m.statusText = "Last updated: " + time.Now().Format("15:04:05")
		} else {
			m.index++
			if m.index < len(rows) {
				rows[m.index][2] = "CHECKING"
			}
			m.statusText = "Checking " + m.streamerlist[m.index] + "... "
			cmds = append(cmds, refreshStreamer(m.streamerlist[m.index], m.index))
		}
		m.table.SetRows(rows)
	case spinner.TickMsg:
		if m.spin {
			m.spinner, cmd = m.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	tbl := baseStyle.Render(m.table.View())
	hlp := helpStyle.Render(m.help.View(m.keys))
	status := statusStyle.Render(m.statusText)
	if m.spin {
		status = statusStyle.Render(m.spinner.View() + m.statusText)
	}

	return tbl + "\n" + status + "\n" + hlp + "\n"
}

func InitialModel() model {
	columns := []table.Column{
		{Title: "#", Width: 3},
		{Title: "Streamer", Width: 22},
		{Title: "Live?", Width: 8},
		{Title: "Title", Width: 37}, // so it kinda fits in 80 columns
	}

	// It helps to add the streamerlist at the start to be able to show progress
	// updates but also if you add a streamer while the TUI is open you have to
	// restart.
	streamerlist := initStreamerList()
	// Temp change so it will always show 15 rows until I decide what to do with it
	tHeight := 15

	// Init the table style
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		Foreground(lipgloss.Color("6")).
		BorderForeground(lipgloss.Color("3")).
		BorderBottom(true).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("4")).
		Bold(true)

	// Create the initial table
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(placeholderRows(streamerlist)),
		table.WithFocused(true),
		table.WithHeight(tHeight),
		table.WithStyles(s),
	)

	// Init the help
	h := help.New()

	u := "Last update: " + time.Now().Format("15:04:05")

	spin := spinner.New()
	spin.Spinner = spinner.Dot
	spin.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	spinning := false
	if len(streamerlist) > 0 {
		spinning = true
	}

	// Init the actual model
	m := model{
		table:        t,
		keys:         keys,
		help:         h,
		statusText:   u,
		spinner:      spin,
		spin:         spinning,
		index:        0,
		streamerlist: streamerlist,
	}

	return m
}

// This is where it starts
func startTUI() error {
	m := InitialModel()
	if _, err := tea.NewProgram(m).Run(); err != nil {
		return err
	}

	return nil
}
