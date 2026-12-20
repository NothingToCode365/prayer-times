package main

import (
	"fmt"
	"time"

	"github.com/hablullah/go-hijri"
	calc "github.com/mnadev/adhango/pkg/calc"
	data "github.com/mnadev/adhango/pkg/data"
	util "github.com/mnadev/adhango/pkg/util"
)

type prayerSlot struct {
	Key   string
	Label string
	Time  time.Time
}

type schedule struct {
	Slots []prayerSlot
	Next  prayerSlot
	OK    bool
}

var hijriMonths = []string{
	"", "Muharram", "Safar", "Rabi al-Awwal", "Rabi al-Thani",
	"Jumada al-Awwal", "Jumada al-Thani", "Rajab", "Sha'ban",
	"Ramadan", "Shawwal", "Dhu al-Qadah", "Dhu al-Hijjah",
}

func methodFromID(id string) calc.CalculationMethod {
	switch id {
	case "NorthAmerica":
		return calc.NORTH_AMERICA
	case "Egyptian":
		return calc.EGYPTIAN
	case "UmmAlQura":
		return calc.UMM_AL_QURA
	case "Karachi":
		return calc.KARACHI
	case "Dubai":
		return calc.DUBAI
	case "Qatar":
		return calc.QATAR
	case "Kuwait":
		return calc.KUWAIT
	case "MoonsightingCommittee":
		return calc.MOON_SIGHTING_COMMITTEE
	case "Singapore":
		return calc.SINGAPORE
	default:
		return calc.NORTH_AMERICA
	}
}

func highLatitudeFromID(id string) calc.HighLatitudeRule {
	switch id {
	case "seventhofthenight":
		return calc.SEVENTH_OF_THE_NIGHT
	case "twilightangle":
		return calc.TWILIGHT_ANGLE
	default:
		return calc.MIDDLE_OF_THE_NIGHT
	}
}

func madhabFromID(id string) calc.AsrJuristicMethod {
	if id == "hanafi" {
		return calc.HANAFI
	}
	return calc.SHAFI_HANBALI_MALIKI
}

func locationForSettings(s Settings) (*time.Location, error) {
	name := s.TimeZone
	if name == "" {
		name = defaultSettings.TimeZone
	}
	return time.LoadLocation(name)
}

func calculateTimes(s Settings, when time.Time) (*calc.PrayerTimes, error) {
	coords, err := util.NewCoordinates(s.Latitude, s.Longitude)
	if err != nil {
		return nil, err
	}
	loc, err := locationForSettings(s)
	if err != nil {
		return nil, err
	}
	local := when.In(loc)
	params := calc.GetMethodParameters(methodFromID(s.Method))
	params.Madhab = madhabFromID(s.Asr)
	params.HighLatitudeRule = highLatitudeFromID(s.HighLatitude)
	params.Adjustments = calc.PrayerAdjustments{
		FajrAdj:    s.Adjustments.Fajr,
		DhuhrAdj:   s.Adjustments.Dhuhr,
		AsrAdj:     s.Adjustments.Asr,
		MaghribAdj: s.Adjustments.Maghrib,
		IshaAdj:    s.Adjustments.Isha,
	}
	times, err := calc.NewPrayerTimes(coords, data.NewDateComponents(local), params)
	if err != nil {
		return nil, err
	}
	if err := times.SetTimeZone(loc.String()); err != nil {
		return nil, err
	}
	if times.Fajr.IsZero() || times.Dhuhr.IsZero() || times.Asr.IsZero() || times.Maghrib.IsZero() || times.Isha.IsZero() {
		return nil, fmt.Errorf("incomplete prayer times")
	}
	return times, nil
}

func buildSchedule(s Settings, now time.Time) schedule {
	today, err := calculateTimes(s, now)
	if err != nil {
		return schedule{}
	}
	slots := []prayerSlot{
		{"fajr", "Fajr", today.Fajr},
		{"sunrise", "Sunrise", today.Sunrise},
		{"dhuhr", "Dhuhr", today.Dhuhr},
		{"asr", "Asr", today.Asr},
		{"maghrib", "Maghrib", today.Maghrib},
		{"isha", "Isha", today.Isha},
	}
	nextKeys := []string{"fajr", "dhuhr", "asr", "maghrib", "isha"}
	for _, key := range nextKeys {
		for _, slot := range slots {
			if slot.Key == key && slot.Time.After(now) {
				return schedule{Slots: slots, Next: slot, OK: true}
			}
		}
	}
	local := locationNow(s, now)
	nextDay := time.Date(local.Year(), local.Month(), local.Day()+1, 12, 0, 0, 0, local.Location())
	tomorrow, err := calculateTimes(s, nextDay)
	if err != nil {
		return schedule{}
	}
	return schedule{
		Slots: slots,
		Next:  prayerSlot{"fajr", "Fajr", tomorrow.Fajr},
		OK:    true,
	}
}

func locationNow(s Settings, now time.Time) time.Time {
	loc, err := locationForSettings(s)
	if err != nil {
		return now
	}
	return now.In(loc)
}

func displayTime(sched schedule, slot prayerSlot) time.Time {
	if slot.Key == sched.Next.Key {
		return sched.Next.Time
	}
	return slot.Time
}

func formatClock(s Settings, now time.Time) string {
	local := locationNow(s, now)
	if s.TimeFormat == "24h" {
		return local.Format("15:04")
	}
	return local.Format("3:04 PM")
}

func formatPrayerTime(s Settings, t time.Time) string {
	local := locationNow(s, t)
	if s.TimeFormat == "24h" {
		return local.Format("15:04")
	}
	return local.Format("3:04 PM")
}

func formatGregorian(s Settings, now time.Time) string {
	return locationNow(s, now).Format("Mon, Jan 2, 2006")
}

func formatHijri(s Settings, now time.Time) string {
	date, err := hijri.CreateUmmAlQuraDate(localCalendarDay(s, now))
	if err != nil {
		return ""
	}
	month := "Month"
	if date.Month >= 1 && int(date.Month) < len(hijriMonths) {
		month = hijriMonths[date.Month]
	}
	return fmt.Sprintf("%d %s %d AH", date.Day, month, date.Year)
}

type muslimHoliday struct {
	Name  string
	Month int64
	Day   int64
}

var muslimHolidays = []muslimHoliday{
	{"Islamic New Year", 1, 1},
	{"Ashura", 1, 10},
	{"Mawlid", 3, 12},
	{"Isra and Mi'raj", 7, 27},
	{"Ramadan", 9, 1},
	{"Laylat al-Qadr", 9, 27},
	{"Eid al-Fitr", 10, 1},
	{"Day of Arafah", 12, 9},
	{"Eid al-Adha", 12, 10},
}

func localCalendarDay(s Settings, now time.Time) time.Time {
	local := locationNow(s, now)
	return time.Date(local.Year(), local.Month(), local.Day(), 12, 0, 0, 0, time.UTC)
}

func holidayOn(day time.Time) string {
	date, err := hijri.CreateUmmAlQuraDate(day)
	if err != nil {
		return ""
	}
	for _, holiday := range muslimHolidays {
		if date.Month == holiday.Month && date.Day == holiday.Day {
			return holiday.Name
		}
	}
	return ""
}

func nextMuslimHoliday(s Settings, now time.Time) (string, time.Time, bool) {
	start := localCalendarDay(s, now)
	for i := 0; i < 400; i++ {
		day := start.AddDate(0, 0, i)
		if name := holidayOn(day); name != "" {
			return name, day, true
		}
	}
	return "", time.Time{}, false
}

func formatNextHoliday(s Settings, now time.Time) string {
	name, day, ok := nextMuslimHoliday(s, now)
	if !ok {
		return ""
	}
	if day.Equal(localCalendarDay(s, now)) {
		return name + " today"
	}
	return name + " · " + day.Format("Jan 2")
}
