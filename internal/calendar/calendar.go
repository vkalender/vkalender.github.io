package calendar

import (
	"fmt"
	"time"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/se"
	"github.com/soniakeys/meeus/v3/deltat"
	"github.com/soniakeys/meeus/v3/julian"
	"github.com/soniakeys/meeus/v3/solstice"
)

var monthNames = [...]string{
	"januari", "februari", "mars", "april", "maj", "juni",
	"juli", "augusti", "september", "oktober", "november", "december",
}

type Day struct {
	Number      int
	InMonth     bool
	RedDay      bool
	Holiday     string
	Evening     bool
	ClockChange int
	NameDay     string
}

type Week struct {
	Number int
	Days   [7]Day
}

type Month struct {
	Name        string
	Title       string
	Season      string
	Equinox     string
	EquinoxIran string
	Weeks       []Week
}

func season(month time.Month) string {
	switch month {
	case time.December:
		return "christmas"
	case time.January, time.February:
		return "winter"
	case time.March, time.April, time.May:
		return "spring"
	case time.June:
		return "midsummer"
	case time.July, time.August:
		return "summer"
	case time.October:
		return "halloween"
	default:
		return "autumn"
	}
}

func clockChanges(year int, month time.Month, location *time.Location) map[int]int {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := first.AddDate(0, 1, 0).Add(48 * time.Hour)
	changes := make(map[int]int)
	for instant := first.Add(-48 * time.Hour).In(location); ; {
		_, transition := instant.ZoneBounds()
		if transition.IsZero() || !transition.Before(end) {
			break
		}
		before := transition.Add(-time.Nanosecond)
		after := transition.In(location)
		_, beforeOffset := before.Zone()
		_, afterOffset := after.Zone()
		difference := afterOffset - beforeOffset
		if after.Year() == year && after.Month() == month && before.IsDST() != after.IsDST() &&
			(difference == 3600 || difference == -3600) {
			changes[after.Day()] = difference / 3600
		}
		instant = after
	}
	return changes
}

// NewMonth builds Monday-to-Sunday weeks for a Swedish calendar month.
func NewMonth(year int, month time.Month) (Month, error) {
	if year < 1 || year > 9999 || month < time.January || month > time.December {
		return Month{}, fmt.Errorf("invalid year or month: %d-%d", year, month)
	}

	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	start := first.AddDate(0, 0, -(int(first.Weekday())+6)%7)
	holidays := cal.Calendar{Holidays: se.Holidays}
	name := monthNames[month-1]
	result := Month{Name: name, Title: fmt.Sprintf("%s %d", name, year), Season: season(month)}
	location, err := time.LoadLocation("Europe/Stockholm")
	if err != nil {
		return Month{}, fmt.Errorf("load Swedish time zone: %w", err)
	}
	changes := clockChanges(year, month, location)
	if month == time.March && year >= 1951 && year <= 2050 {
		iran, err := time.LoadLocation("Asia/Tehran")
		if err != nil {
			return Month{}, fmt.Errorf("load Iranian time zone: %w", err)
		}
		jde := solstice.March(year)
		delta := deltat.PolyAfter2000(float64(year) + 0.21)
		if year <= 2010 {
			delta = deltat.Interp10A(jde)
		}
		// The equinox is in terrestrial time; subtract ΔT to estimate universal time.
		equinox := julian.JDToTime(jde - delta.Day()).Round(time.Minute)
		swedishTime := equinox.In(location)
		iranianTime := equinox.In(iran)
		result.Equinox = fmt.Sprintf("%d mars kl %s", swedishTime.Day(), swedishTime.Format("15:04"))
		result.EquinoxIran = fmt.Sprintf("%d mars kl %s", iranianTime.Day(), iranianTime.Format("15:04"))
	}

	for weekStart := start; weekStart.Before(first.AddDate(0, 1, 0)); weekStart = weekStart.AddDate(0, 0, 7) {
		_, number := weekStart.ISOWeek()
		week := Week{Number: number}
		for i := range week.Days {
			date := weekStart.AddDate(0, 0, i)
			if date.Month() != month {
				continue
			}
			day := Day{Number: date.Day(), InMonth: true, RedDay: date.Weekday() == time.Sunday, ClockChange: changes[date.Day()]}
			switch {
			case month == time.February && day.Number == 17:
				day.NameDay = "Sandra"
			case month == time.July && day.Number == 1:
				day.NameDay = "Aron"
			}
			if _, _, holiday := holidays.IsHoliday(date); holiday != nil {
				day.Holiday = holiday.Name
				day.Evening = holiday.Type == cal.ObservanceOther
				day.RedDay = day.RedDay || holiday.Type == cal.ObservancePublic
				switch holiday.Name {
				case "Långfredagen", "Påskdagen", "Annandag påsk":
					result.Season = "easter"
				}
			}
			week.Days[i] = day
		}
		result.Weeks = append(result.Weeks, week)
	}
	return result, nil
}
