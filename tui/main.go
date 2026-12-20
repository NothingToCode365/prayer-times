package main

import (
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type tickMsg time.Time

type model struct {
	width, height int
	saved         Settings
	now           time.Time
}

func newModel() model {
	return model{
		width:  100,
		height: 32,
		saved:  defaultSettings,
		now:    time.Now(),
	}
}

func (m model) Init() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tickMsg:
		m.now = time.Time(msg)
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	v := tea.NewView(renderHomeTUI(m))
	v.AltScreen = true
	return v
}

func renderHomeTUI(m model) string {
	gold := lipgloss.NewStyle().Foreground(lipgloss.Color("#F0C14D")).Bold(true)
	white := lipgloss.NewStyle().Foreground(lipgloss.Color("#F7F4EC"))
	muted := lipgloss.NewStyle().Foreground(lipgloss.Color("#C9D3E0"))
	listW := min(48, max(28, m.width-4))
	row := lipgloss.NewStyle().Foreground(lipgloss.Color("#F7F4EC")).Width(listW)
	active := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#0B1A2E")).
		Background(lipgloss.Color("#F0C14D")).
		Bold(true).
		Width(listW)

	holiday := formatNextHoliday(m.saved, m.now)
	header := lipgloss.JoinHorizontal(lipgloss.Top,
		white.Render("⌖  "+m.saved.LocationLabel),
		lipgloss.PlaceHorizontal(max(20, m.width-40), lipgloss.Center, gold.Bold(true).Render(formatClock(m.saved, m.now))),
		gold.Render(holiday),
	)
	dates := muted.Render(formatGregorian(m.saved, m.now) + "  •  " + formatHijri(m.saved, m.now))

	sched := buildSchedule(m.saved, m.now)
	if !sched.OK {
		errBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#E23B3B")).
			Padding(1, 2).
			Width(min(64, m.width-4)).
			Render(white.Bold(true).Render("Prayer Times Unavailable") + "\n\n" +
				muted.Render("Cannot calculate prayer times for Sacramento, CA."))
		return lipgloss.JoinVertical(lipgloss.Left, header, dates, "", errBox, "", muted.Render("[q] Quit"))
	}

	var rows []string
	for _, slot := range sched.Slots {
		line := fmt.Sprintf(" %-10s %10s ", slot.Label, formatPrayerTime(m.saved, slot.Time))
		if slot.Key == sched.Next.Key {
			rows = append(rows, active.Render(line))
		} else {
			rows = append(rows, row.Render(line))
		}
	}
	main := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return lipgloss.JoinVertical(lipgloss.Left, header, dates, "", main)
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--preview" {
		dir := "preview"
		if len(os.Args) > 2 {
			dir = os.Args[2]
		}
		if err := writePreview(dir); err != nil {
			fmt.Println("preview:", err)
			os.Exit(1)
		}
		return
	}

	panel, err := findPanel()
	if err != nil {
		fmt.Println("Error finding panel:", err)
		os.Exit(1)
	}
	if panel != nil {
		if err := runKiosk(panel); err != nil {
			fmt.Println("Error running kiosk:", err)
			os.Exit(1)
		}
		return
	}
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
