package main

import (
	"fmt"
	"os"
	tea "charm.land/bubbletea/v2"
	lipgloss "github.com/charmbracelet/lipgloss"
)


type model struct {
	options []string
	cursor int
	selected string
}

func main_tui(){
	p := tea.NewProgram(initialModel())
	_, err := p.Run();
	if(err != nil){
		fmt.Printf("ERROR: %v\n", err)
		os.Exit(1)
	}
}


func initialModel() model{
	return model{
		options: []string {"Button 1", "Option 2", "Third click"},
	}
}

func (m model) Init() tea.Cmd {
	return nil // No initial background tasks
}


func (m model) View() tea.View {
	// Define some styles using Lip Gloss
	styleFocused := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#6200EE")).
		Padding(0, 1).
		Bold(true)

	styleNormal := lipgloss.NewStyle().Padding(0, 1)

	s := lipgloss.NewStyle().Foreground(lipgloss.Color("#00FFFF")).Render("Git Batcher Menu") + "\n\n"

	for i, choice := range m.options {
		if (m.cursor == i) {
			s += styleFocused.Render("[ " + choice + " ]") + "\n"
		} else {
			s += styleNormal.Render("  "+choice+"  ") + "\n"
		}
	}
	s += "\n(Use arrows to navigate, enter to select)\n"
	
	if m.selected != "" {
		s += fmt.Sprintf("\nYou selected: %s!", m.selected)
	}
	return tea.NewView(s)
}

func (m model) cursorDown(){
	m.cursor--
	var count int = len(m.options)
	if(m.cursor < 0){
		m.cursor = count - 1
	} else {
		m.cursor %= m.cursor
	}
}

func (m model) cursorUp(){
	m.cursor++
	m.cursor %= (len(m.options))
}


func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd){
	switch msg := msg.(type){
	case tea.KeyPressMsg:
		str := msg.String();
		// fmt.Println("MSG INPUT LINE: ", str)
		switch(str){
		case "up", "w":
			m.cursorUp();
			return m, nil
		case "down", "s":
			m.cursorDown();
			return m, nil
		case "right":
			return m, nil
		case "left":
			return m, nil
		case "ctrl+c", "q":
			return m, tea.Quit
		}

	}
	return m,nil
}
