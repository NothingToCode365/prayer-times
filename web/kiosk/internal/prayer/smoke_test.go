package prayer

import (
	"testing"
	"time"

	calc "github.com/mnadev/adhango/pkg/calc"
	data "github.com/mnadev/adhango/pkg/data"
	util "github.com/mnadev/adhango/pkg/util"
)

// Reference values verified against adhan-js for Elk Grove, CA on 2026-08-09
// (ISNA/NorthAmerica, Shafi, America/Los_Angeles). The JS suite asserts these
// exact strings — the Go port must match within 1 minute.
var referenceTimes = map[string]string{
	"fajr":    "4:53 AM",
	"dhuhr":   "1:12 PM",
	"asr":     "4:59 PM",
	"maghrib": "8:07 PM",
	"isha":    "9:28 PM",
}

func TestElkGroveReferenceMatchesJS(t *testing.T) {
	date := data.NewDateComponents(time.Date(2026, 8, 9, 0, 0, 0, 0, time.UTC))
	params := calc.GetMethodParameters(calc.NORTH_AMERICA)
	params.Madhab = calc.SHAFI_HANBALI_MALIKI

	coords, err := util.NewCoordinates(38.4088, -121.3716)
	if err != nil {
		t.Fatalf("coords: %v", err)
	}

	times, err := calc.NewPrayerTimes(coords, date, params)
	if err != nil {
		t.Fatalf("prayer times: %v", err)
	}
	if err := times.SetTimeZone("America/Los_Angeles"); err != nil {
		t.Fatalf("timezone: %v", err)
	}

	loc, _ := time.LoadLocation("America/Los_Angeles")
	got := map[string]string{
		"fajr":    times.Fajr.In(loc).Format("3:04 PM"),
		"dhuhr":   times.Dhuhr.In(loc).Format("3:04 PM"),
		"asr":     times.Asr.In(loc).Format("3:04 PM"),
		"maghrib": times.Maghrib.In(loc).Format("3:04 PM"),
		"isha":    times.Isha.In(loc).Format("3:04 PM"),
	}

	for prayer, want := range referenceTimes {
		if got[prayer] != want {
			t.Errorf("%s: got %q, want %q", prayer, got[prayer], want)
		}
	}
}
