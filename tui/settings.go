package main

type Adjustments struct {
	Fajr    int `json:"fajr"`
	Dhuhr   int `json:"dhuhr"`
	Asr     int `json:"asr"`
	Maghrib int `json:"maghrib"`
	Isha    int `json:"isha"`
}

type Settings struct {
	LocationLabel string
	Latitude      float64
	Longitude     float64
	TimeZone      string
	TimeFormat    string
	Method        string
	Asr           string
	HighLatitude  string
	Adjustments   Adjustments
}

var defaultSettings = Settings{
	LocationLabel: "Sacramento, CA",
	Latitude:      38.5816,
	Longitude:     -121.4944,
	TimeZone:      "America/Los_Angeles",
	TimeFormat:    "12h",
	Method:        "NorthAmerica",
	Asr:           "standard",
	HighLatitude:  "middleofthenight",
}
