package calendar

import (
	"testing"
	"time"
)

func TestISOWeeksAcrossYearBoundary(t *testing.T) {
	tests := []struct {
		year  int
		month time.Month
		want  []int
	}{
		{2021, time.January, []int{53, 1, 2, 3, 4}},
		{2024, time.December, []int{48, 49, 50, 51, 52, 1}},
	}
	for _, tt := range tests {
		m, err := NewMonth(tt.year, tt.month)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Weeks) != len(tt.want) {
			t.Fatalf("%d-%02d: got %d weeks, want %d", tt.year, tt.month, len(m.Weeks), len(tt.want))
		}
		for i, want := range tt.want {
			if got := m.Weeks[i].Number; got != want {
				t.Errorf("%d-%02d week %d: got %d, want %d", tt.year, tt.month, i, got, want)
			}
		}
	}
}

func TestSwedishHolidaysAndEves(t *testing.T) {
	tests := []struct {
		year    int
		month   time.Month
		day     int
		name    string
		red     bool
		evening bool
	}{
		{2024, time.June, 6, "Sveriges nationaldag", true, false},
		{2024, time.June, 21, "Midsommarafton", false, true},
		{2024, time.December, 24, "Julafton", false, true},
		{2024, time.December, 25, "Juldagen", true, false},
		{2024, time.December, 31, "Nyårsafton", false, true},
		{2023, time.December, 24, "Julafton", true, true},
		{2024, time.June, 9, "", true, false},
	}
	for _, tt := range tests {
		m, err := NewMonth(tt.year, tt.month)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, week := range m.Weeks {
			for _, day := range week.Days {
				if day.InMonth && day.Number == tt.day {
					found = true
					if day.Holiday != tt.name || day.RedDay != tt.red || day.Evening != tt.evening {
						t.Errorf("%d-%02d-%02d: got %+v, want name %q, red %t, evening %t",
							tt.year, tt.month, tt.day, day, tt.name, tt.red, tt.evening)
					}
				}
			}
		}
		if !found {
			t.Errorf("%d-%02d-%02d not found", tt.year, tt.month, tt.day)
		}
	}
}

func TestMonthLayoutAndInvalidDate(t *testing.T) {
	m, err := NewMonth(2024, time.February)
	if err != nil {
		t.Fatal(err)
	}
	if m.Title != "februari 2024" || m.Weeks[0].Days[0].InMonth || m.Weeks[0].Days[3].Number != 1 {
		t.Fatalf("unexpected first week: %+v", m)
	}
	if got := m.Weeks[len(m.Weeks)-1].Days[3].Number; got != 29 {
		t.Errorf("last Thursday = %d, want leap day 29", got)
	}
	for _, date := range []struct {
		year  int
		month time.Month
	}{{0, time.January}, {2024, 0}, {2024, 13}, {10000, time.January}} {
		if _, err := NewMonth(date.year, date.month); err == nil {
			t.Errorf("NewMonth(%d, %d) should fail", date.year, date.month)
		}
	}
}

func TestSeasonFollowsViewedMonthAndEaster(t *testing.T) {
	tests := []struct {
		year   int
		month  time.Month
		season string
	}{
		{2024, time.January, "winter"},
		{2024, time.March, "easter"},
		{2024, time.April, "easter"},
		{2026, time.March, "spring"},
		{2026, time.April, "easter"},
		{2026, time.June, "midsummer"},
		{2026, time.August, "summer"},
		{2026, time.October, "halloween"},
		{2026, time.November, "autumn"},
		{2026, time.December, "christmas"},
	}
	for _, tt := range tests {
		m, err := NewMonth(tt.year, tt.month)
		if err != nil {
			t.Fatal(err)
		}
		if m.Season != tt.season {
			t.Errorf("%d-%02d season = %q, want %q", tt.year, tt.month, m.Season, tt.season)
		}
	}
}
