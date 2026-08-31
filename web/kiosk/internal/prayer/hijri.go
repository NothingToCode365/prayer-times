package prayer

import (
	"fmt"
	"time"

	hijri "github.com/hablullah/go-hijri"
)

// HijriDate is a formatted Umm al-Qura date for display.
type HijriDate struct {
	Day   int
	Month string
	Year  int
	Label string // e.g. "Safar 26, 1448 AH"
}

// Hijri month names (1 = Muharram … 12 = Dhul Hijjah), Gregorian transliteration.
var hijriMonthNames = [...]string{
	"Muharram", "Safar", "Rabi al-Awwal", "Rabi al-Thani",
	"Jumada al-Awwal", "Jumada al-Thani", "Rajab", "Sha'ban",
	"Ramadan", "Shawwal", "Dhul Qadah", "Dhul Hijjah",
}

// GetHijriDate converts a Gregorian date to the Umm al-Qura calendar and
// returns display fields matching the web app's Intl output.
func GetHijriDate(date time.Time) (HijriDate, error) {
	h, err := hijri.CreateUmmAlQuraDate(date)
	if err != nil {
		return HijriDate{}, fmt.Errorf("hijri: %w", err)
	}
	if h.Month < 1 || h.Month > 12 {
		return HijriDate{}, fmt.Errorf("hijri: month out of range %d", h.Month)
	}
	month := hijriMonthNames[h.Month-1]
	return HijriDate{
		Day:   int(h.Day),
		Month: month,
		Year:  int(h.Year),
		Label: fmt.Sprintf("%s %d, %d AH", month, h.Day, h.Year),
	}, nil
}
