package ui

import (
	"bytes"
	"fmt"
	"quartiles/tile"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Focus bool

const (
	FocusInput Focus = false
	FocusTable Focus = true
)

type UI struct {
	tile.Tiles
	table table.Model
	input textinput.Model
	log   *bytes.Buffer
	Focus Focus
}

func (ui *UI) Init() tea.Cmd {
	styles := table.DefaultStyles()
	ui.table = table.New(
		table.WithColumns([]table.Column{
			{
				Title: ``,
				Width: 4,
			},
			{
				Title: ``,
				Width: 4,
			},
			{
				Title: ``,
				Width: 4,
			},
			{
				Title: ``,
				Width: 4,
			},
		}),
		table.WithStyles(
			styles,
		),
		table.WithHeight(5),
	)
	ui.input = textinput.New()
	ui.input.Focus()
	ui.table.Blur()
	ui.log = new(bytes.Buffer)
	return tea.Batch(tea.ClearScreen, textinput.Blink)
}

func (ui *UI) Debugf(format string, args ...any) {
	fmt.Fprintf(ui.log, format+"\n", args...)
}

func (ui *UI) setRows() tea.Cmd {
	var rows []table.Row
	var row table.Row
	for i, tile := range ui.Tiles {
		col := i % 4
		if col == 0 {
			row = make(table.Row, 4)
		}
		row[col] = string(tile)
		if col == 3 {
			rows = append(rows, row)
		}
	}
	if len(ui.Tiles)%4 != 0 {
		rows = append(rows, row)
	}
	ui.table.SetRows(rows)
	ui.table.GotoBottom()
	ui.input.Reset()
	return nil
}

func (ui *UI) AddTile() tea.Cmd {
	ui.Tiles = append(ui.Tiles, tile.Tile(strings.TrimSpace(ui.input.Value())))
	return ui.setRows()
}

func (ui *UI) RemoveRow() tea.Cmd {
	ui.Tiles = ui.Tiles[:ui.table.Cursor()*4]

	return ui.setRows()
}

func (ui *UI) helpText() string {
	switch ui.Focus {
	case FocusInput:
		if len(ui.Tiles) == 20 {
			return "Press Tab to switch focus, Enter to see possible answers"
		}
		return "Press Enter to add a tile, Tab to switch focus, Esc to quit"
	case FocusTable:
		return "Use the arrow keys to navigate, Enter to remove a row, Tab to switch focus, Esc to quit"
	}
	return ""
}

func (ui *UI) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case `esc`, `ctrl+c`:
			return ui, tea.Quit
		case `enter`:
			switch ui.Focus {
			case FocusInput:
				if len(ui.Tiles) == 20 {
					return ui, tea.Quit
				}
				cmd := ui.AddTile()
				return ui, cmd
			case FocusTable:
				ui.Focus = !ui.Focus
				return ui, ui.RemoveRow()
			}
		case `tab`:
			ui.Focus = !ui.Focus
			switch ui.Focus {
			case FocusInput:
				ui.table.Blur()
				ui.input.Focus()
			case FocusTable:
				ui.input.Blur()
				ui.table.Focus()
			}
		}

	}
	var cmd tea.Cmd
	switch ui.Focus {
	case FocusInput:
		ui.input, cmd = ui.input.Update(msg)
	case FocusTable:
		ui.table, cmd = ui.table.Update(msg)
	}
	return ui, cmd
}

var helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF00FF"))

func (ui *UI) View() string {
	return fmt.Sprintf(
		"Tiles\n%s\n\nEnter 20 Tiles:\n%s\n%s\n%s\n",
		ui.table.View(),
		ui.input.View(),
		ui.log.String(),
		helpStyle.Render(ui.helpText()),
	)
}
