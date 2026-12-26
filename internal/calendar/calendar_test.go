package calendar

import (
	"fmt"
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

func TestMarchEquinoxInSwedishTime(t *testing.T) {
	// Reference: https://www.astropixels.com/ephemeris/soleq2001.html (UTC).
	for _, tt := range []struct {
		year int
		want time.Time
	}{
		{2011, time.Date(2011, time.March, 21, 0, 21, 0, 0, time.UTC)},
		{2024, time.Date(2024, time.March, 20, 4, 7, 0, 0, time.UTC)},
		{2027, time.Date(2027, time.March, 20, 21, 25, 0, 0, time.UTC)},
		{2044, time.Date(2044, time.March, 20, 0, 20, 0, 0, time.UTC)},
	} {
		m, err := NewMonth(tt.year, time.March)
		if err != nil {
			t.Fatal(err)
		}

		var day int
		var clock string
		if _, err := fmt.Sscanf(m.Equinox, "%d mars kl %s", &day, &clock); err != nil {
			t.Fatalf("invalid equinox %q: %v", m.Equinox, err)
		}
		got, err := time.Parse("2006-01-02 15:04", fmt.Sprintf("%d-03-%02d %s", tt.year, day, clock))
		if err != nil {
			t.Fatal(err)
		}
		if diff := got.Sub(tt.want); diff < -2*time.Minute || diff > 2*time.Minute {
			t.Errorf("%d: equinox %q differs from reference %s", tt.year, m.Equinox, tt.want)
		}
	}
	for _, date := range []struct {
		year  int
		month time.Month
	}{{1950, time.March}, {2051, time.March}, {2027, time.April}} {
		m, err := NewMonth(date.year, date.month)
		if err != nil {
			t.Fatal(err)
		}
		if m.Equinox != "" {
			t.Errorf("%d-%02d unexpectedly has equinox %q", date.year, date.month, m.Equinox)
		}
	}
}

func TestEquinoxInIranianTime(t *testing.T) {
	m, err := NewMonth(2023, time.March)
	if err != nil {
		t.Fatal(err)
	}
	// The equinox falls on different civil dates in Sweden and Iran in 2023.
	if m.Equinox != "20 mars kl 22:24" || m.EquinoxIran != "21 mars kl 00:54" {
		t.Errorf("unexpected equinox times: Sweden %q, Iran %q", m.Equinox, m.EquinoxIran)
	}
}

func TestSwedishDaylightSavingChanges(t *testing.T) {
	for _, tt := range []struct {
		year   int
		month  time.Month
		day    int
		change int
	}{
		{2027, time.March, 28, 1},
		{2027, time.October, 31, -1},
		{1980, time.April, 6, 1},
		{1980, time.September, 28, -1},
		{1916, time.May, 15, 1},
		{1916, time.October, 1, -1},
		{1979, time.March, 0, 0},
		{2027, time.April, 0, 0},
	} {
		m, err := NewMonth(tt.year, tt.month)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, week := range m.Weeks {
			for _, day := range week.Days {
				if day.ClockChange != 0 {
					found++
					if day.Number != tt.day || day.ClockChange != tt.change {
						t.Errorf("%d-%02d: unexpected change on day %d: %+d", tt.year, tt.month, day.Number, day.ClockChange)
					}
				}
			}
		}
		if (found == 1) != (tt.change != 0) || found > 1 {
			t.Errorf("%d-%02d: got %d clock changes, expected change %+d", tt.year, tt.month, found, tt.change)
		}
	}
}

func TestSelectedNameDays(t *testing.T) {
	for _, tt := range []struct {
		year  int
		month time.Month
		day   int
		name  string
		red   bool
	}{
		{2027, time.February, 17, "Sandra", false},
		{2027, time.July, 1, "Aron", false},
		{2030, time.February, 17, "Sandra", true},
		{2029, time.July, 1, "Aron", true},
		{2027, time.June, 0, "", false},
	} {
		m, err := NewMonth(tt.year, tt.month)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, week := range m.Weeks {
			for _, day := range week.Days {
				if day.NameDay != "" {
					found++
					if day.Number != tt.day || day.NameDay != tt.name || day.RedDay != tt.red {
						t.Errorf("%d-%02d: unexpected name day: %+v", tt.year, tt.month, day)
					}
				}
			}
		}
		if (found == 1) != (tt.name != "") || found > 1 {
			t.Errorf("%d-%02d: got %d name days, expected %q", tt.year, tt.month, found, tt.name)
		}
	}
}
