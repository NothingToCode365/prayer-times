package main

import (
	"fmt"
	"os"
	"time"

	calc "github.com/mnadev/adhango/pkg/calc"
	data "github.com/mnadev/adhango/pkg/data"
	util "github.com/mnadev/adhango/pkg/util"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Models and Types
type model struct {
	table table.Model
}

func CalculatePrayerTimes() *calc.PrayerTimes {
	params := calc.GetMethodParameters(calc.NORTH_AMERICA)
	params.Madhab = calc.SHAFI_HANBALI_MALIKI
	date := data.NewDateComponents(time.Now())

	// Hard code to Masjid Annur, 38.4997056,-121.4420662
	coords, err := util.NewCoordinates(38.4997056, -121.4420662)
	if err != nil {
		fmt.Printf("got error %+v", err)
		return nil
	}

	prayerTimes, err := calc.NewPrayerTimes(coords, date, params)
	if err != nil {
		fmt.Printf("got error %+v", err)
		return nil
	}

	err = prayerTimes.SetTimeZone("America/Los_Angeles")
	if err != nil {
		fmt.Printf("got error %+v", err)
		return nil
	}

	return prayerTimes

}

func CurrentPrayerIndex(prayerTimes *calc.PrayerTimes) int {
	now := time.Now()

	// If Fajr hasn't passed yet or it is Fajr...
	if !now.After(prayerTimes.Fajr) || now.Equal(prayerTimes.Fajr) {
		return 0
	}
	if !now.After(prayerTimes.Sunrise) || now.Equal(prayerTimes.Sunrise) {
		return 1
	}
	if !now.After(prayerTimes.Dhuhr) || now.Equal(prayerTimes.Dhuhr) {
		return 2
	}
	if !now.After(prayerTimes.Asr) || now.Equal(prayerTimes.Asr) {
		return 3
	}
	if !now.After(prayerTimes.Maghrib) || now.Equal(prayerTimes.Maghrib) {
		return 4
	}
	if !now.After(prayerTimes.Isha) || now.Equal(prayerTimes.Isha) {
		return 5
	}
	// If it's not midnight yet
	if now.Hour() != 0 || now.Minute() != 0 {
		return 5
	}
	return 0
}

func GetTableData(prayerTimes *calc.PrayerTimes) table.Model {
	columns := []table.Column{
		{Title: "Prayer", Width: 20},
		{Title: "Time", Width: 30},
	}

	rows := []table.Row{
		{"Fajr", prayerTimes.Fajr.Format(time.Kitchen)},
		{"Sunrise", prayerTimes.Sunrise.Format(time.Kitchen)},
		{"Dhuhr", prayerTimes.Dhuhr.Format(time.Kitchen)},
		{"Asr", prayerTimes.Asr.Format(time.Kitchen)},
		{"Maghrib", prayerTimes.Maghrib.Format(time.Kitchen)},
		{"Isha", prayerTimes.Isha.Format(time.Kitchen)},
	}

	tableData := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithHeight(10),
		table.WithWidth(50),
	)

	tableData.SetCursor(CurrentPrayerIndex(prayerTimes))

	return tableData
}

func (m model) Init() tea.Cmd { return nil }

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("140"))

func (m model) View() tea.View {
	t := tea.NewView(baseStyle.Render(m.table.View()) + "\n " + time.Now().Format("Monday 01-02-2006") + "\n")
	t.AltScreen = true
	return t
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		case "q", "ctrl+c":
			return m, tea.Quit
			// case "enter":
			// 	return m, tea.Batch(
			// 		tea.Printf("Let's go to %s!", m.table.SelectedRow()[1]),
			// 	)
		}

	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func main() {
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
	runTUI()
}

func runTUI() {
	prayerTimes := CalculatePrayerTimes()
	if prayerTimes == nil {
		fmt.Println("Error calculating prayer times")
		os.Exit(1)
	}

	t := GetTableData(prayerTimes)
	s := table.DefaultStyles()

	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	m := model{t}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
