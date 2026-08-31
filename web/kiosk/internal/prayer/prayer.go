// Package prayer computes daily prayer times for the kiosk, ported from the
// verified web-app logic (src/lib/prayer-times.ts). Times are absolute
// instants; all formatting uses the configured timezone explicitly.
package prayer

import (
	"fmt"
	"time"

	calc "github.com/mnadev/adhango/pkg/calc"
	data "github.com/mnadev/adhango/pkg/data"
	util "github.com/mnadev/adhango/pkg/util"

	"github.com/nothingasis/prayer-times/kiosk/internal/config"
)

// Prayer identifies one of the five daily prayers.
type Prayer string

const (
	Fajr    Prayer = "fajr"
	Dhuhr   Prayer = "dhuhr"
	Asr     Prayer = "asr"
	Maghrib Prayer = "maghrib"
	Isha    Prayer = "isha"
)

// All five daily prayers in order (sunrise intentionally excluded).
var DailyPrayers = []Prayer{Fajr, Dhuhr, Asr, Maghrib, Isha}

// Labels maps each prayer to its display name.
var Labels = map[Prayer]string{
	Fajr:    "Fajr",
	Dhuhr:   "Dhuhr",
	Asr:     "Asr",
	Maghrib: "Maghrib",
	Isha:    "Isha",
}

// Times holds the five prayer instants for one day.
type Times struct {
	Fajr, Dhuhr, Asr, Maghrib, Isha time.Time
}

// methodFromConfig maps our config enum onto adhango parameters.
// Returns the method's parameters so custom methods (Tehran/Turkey) work too.
func methodFromConfig(m config.Method) (*calc.CalculationParameters, error) {
	switch m {
	case config.MethodNorthAmerica:
		return calc.GetMethodParameters(calc.NORTH_AMERICA), nil
	case config.MethodMoonsighting:
		return calc.GetMethodParameters(calc.MOON_SIGHTING_COMMITTEE), nil
	case config.MethodMuslimWorldLg:
		return calc.GetMethodParameters(calc.MUSLIM_WORLD_LEAGUE), nil
	case config.MethodEgyptian:
		return calc.GetMethodParameters(calc.EGYPTIAN), nil
	case config.MethodKarachi:
		return calc.GetMethodParameters(calc.KARACHI), nil
	case config.MethodUmmAlQura:
		return calc.GetMethodParameters(calc.UMM_AL_QURA), nil
	case config.MethodDubai:
		return calc.GetMethodParameters(calc.DUBAI), nil
	case config.MethodQatar:
		return calc.GetMethodParameters(calc.QATAR), nil
	case config.MethodKuwait:
		return calc.GetMethodParameters(calc.KUWAIT), nil
	case config.MethodSingapore:
		return calc.GetMethodParameters(calc.SINGAPORE), nil
	case config.MethodTehran:
		// adhan "Tehran": Fajr 17.7°, Isha 14° (Maghrib 4.5° not settable in
		// adhango v0.1.0 — builder exposes Fajr/Isha angles only).
		return calc.NewCalculationParametersBuilder().
			SetFajrAngle(17.7).
			SetIshaAngle(14.0).
			SetMethodAdjustments(calc.PrayerAdjustments{}).
			Build(), nil
	case config.MethodTurkey:
		// adhan "Turkey": Fajr 18°, Isha 17°.
		return calc.NewCalculationParametersBuilder().
			SetFajrAngle(18.0).
			SetIshaAngle(17.0).
			SetMethodAdjustments(calc.PrayerAdjustments{}).
			Build(), nil
	case config.MethodOther:
		return calc.GetMethodParameters(calc.OTHER), nil
	default:
		return calc.GetMethodParameters(calc.NORTH_AMERICA), fmt.Errorf("unknown method %q", m)
	}
}

func madhabFromConfig(m config.Madhab) calc.AsrJuristicMethod {
	if m == config.MadhabHanafi {
		return calc.HANAFI
	}
	return calc.SHAFI_HANBALI_MALIKI
}

// GetTimes computes the five prayer times for the given date (defaults to
// today) from config. Returns absolute instants; format with the config tz.
func GetTimes(cfg config.Config, date time.Time) (Times, error) {
	method, err := methodFromConfig(cfg.Method)
	if err != nil {
		return Times{}, err
	}
	method.Madhab = madhabFromConfig(cfg.Madhab)
	params := method

	coords, err := util.NewCoordinates(cfg.Latitude, cfg.Longitude)
	if err != nil {
		return Times{}, err
	}
	// adhango resolves by the date's local calendar components; pass the
	// date's year/month/day in its own location.
	dc := data.NewDateComponents(date)

	pt, err := calc.NewPrayerTimes(coords, dc, params)
	if err != nil {
		return Times{}, err
	}

	return Times{
		Fajr:    pt.Fajr,
		Dhuhr:   pt.Dhuhr,
		Asr:     pt.Asr,
		Maghrib: pt.Maghrib,
		Isha:    pt.Isha,
	}, nil
}

// TimeFor returns the instant for a named prayer.
func (t Times) TimeFor(p Prayer) time.Time {
	switch p {
	case Fajr:
		return t.Fajr
	case Dhuhr:
		return t.Dhuhr
	case Asr:
		return t.Asr
	case Maghrib:
		return t.Maghrib
	case Isha:
		return t.Isha
	}
	return time.Time{}
}

// NextPrayer returns the next prayer after now (post-Isha → tomorrow's Fajr).
// Sunrise is never surfaced as "next".
func NextPrayer(t Times, now time.Time) Prayer {
	candidates := []struct {
		p    Prayer
		time time.Time
	}{
		{Fajr, t.Fajr}, {Dhuhr, t.Dhuhr}, {Asr, t.Asr},
		{Maghrib, t.Maghrib}, {Isha, t.Isha},
	}
	for _, c := range candidates {
		if c.time.After(now) {
			return c.p
		}
	}
	return Fajr // after Isha → tomorrow's Fajr
}

// NextPrayerTime returns the instant of the next prayer, computing tomorrow's
// when today's has passed (post-Isha rollover).
func NextPrayerTime(cfg config.Config, t Times, now time.Time) (time.Time, Prayer, error) {
	next := NextPrayer(t, now)
	nextTime := t.TimeFor(next)
	if nextTime.IsZero() || !nextTime.After(now) {
		// Today's has passed (or is zero in polar circles) — use tomorrow.
		tomorrow, err := GetTimes(cfg, now.AddDate(0, 0, 1))
		if err != nil {
			return time.Time{}, "", err
		}
		nextTime = tomorrow.TimeFor(next)
		if nextTime.IsZero() {
			return now, next, fmt.Errorf("no prayer time for %s (polar circle?)", next)
		}
		return nextTime, next, nil
	}
	return nextTime, next, nil
}

// Schedule returns today's five prayers with their times, oldest first.
func Schedule(cfg config.Config, now time.Time) ([]struct {
	Prayer Prayer
	Time   time.Time
}, error) {
	t, err := GetTimes(cfg, now)
	if err != nil {
		return nil, err
	}
	out := make([]struct {
		Prayer Prayer
		Time   time.Time
	}, 0, len(DailyPrayers))
	for _, p := range DailyPrayers {
		tt := t.TimeFor(p)
		if tt.IsZero() {
			continue // polar circle: prayer may not occur
		}
		out = append(out, struct {
			Prayer Prayer
			Time   time.Time
		}{p, tt})
	}
	return out, nil
}

// FormatTime formats a time in the config timezone (never device-local).
func FormatTime(t time.Time, tz string) string {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	return t.In(loc).Format("3:04 PM")
}
