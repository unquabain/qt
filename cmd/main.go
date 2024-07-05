package main

import (
	"fmt"
	"quartiles/data"
	"quartiles/ui"
	"sort"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	ui := new(ui.UI)
	if _, err := tea.NewProgram(ui).Run(); err != nil {
		panic(err)
	}
	matches := ui.Tiles.FindAllIn(data.Words)
	sort.Strings(matches)

	for _, match := range matches {
		fmt.Println(match)
	}
}
