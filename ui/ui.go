package ui

import (
	"bytes"
	"fmt"
	"quartiles/tile"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type UI struct {
	tile.Tiles
	table table.Model
	input textinput.Model
	log   *bytes.Buffer
}

func (ui *UI) Init() tea.Cmd {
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
			table.DefaultStyles(),
		),
	)
	ui.input = textinput.New()
	ui.input.Focus()
	ui.log = new(bytes.Buffer)
	return textinput.Blink
}

func (ui *UI) Debugf(format string, args ...any) {
	fmt.Fprintf(ui.log, format+"\n", args...)
}

func (ui *UI) AddTile() tea.Cmd {
	ui.Tiles = append(ui.Tiles, tile.Tile(ui.input.Value()))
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
	ui.input.Reset()
	return nil
}

func (ui *UI) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case `esc`, `ctrl+c`:
			return ui, tea.Quit
		case `enter`:
			cmd := ui.AddTile()
			if len(ui.Tiles) == 20 {
				return ui, tea.Quit
			}
			return ui, cmd
		}
	}
	var cmd tea.Cmd
	ui.input, cmd = ui.input.Update(msg)
	return ui, cmd
}

func (ui *UI) View() string {
	return fmt.Sprintf(
		"Tiles\n%s\n\nEnter 20 Tiles:\n%s\n%s\n",
		ui.table.View(),
		ui.input.View(),
		ui.log.String(),
	)
}
