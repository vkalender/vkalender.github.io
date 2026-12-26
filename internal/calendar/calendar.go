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
	Number  int
	InMonth bool
	RedDay  bool
	Holiday string
	Evening bool
}

type Week struct {
	Number int
	Days   [7]Day
}

type Month struct {
	Name    string
	Title   string
	Season  string
	Equinox string
	Weeks   []Week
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
	if month == time.March && year >= 1951 && year <= 2050 {
		location, err := time.LoadLocation("Europe/Stockholm")
		if err != nil {
			return Month{}, fmt.Errorf("load Swedish time zone: %w", err)
		}
		jde := solstice.March(year)
		delta := deltat.PolyAfter2000(float64(year) + 0.21)
		if year <= 2010 {
			delta = deltat.Interp10A(jde)
		}
		// The equinox is in terrestrial time; subtract ΔT to estimate universal time.
		equinox := julian.JDToTime(jde - delta.Day()).In(location).Round(time.Minute)
		result.Equinox = fmt.Sprintf("%d mars kl %s", equinox.Day(), equinox.Format("15:04"))
	}

	for weekStart := start; weekStart.Before(first.AddDate(0, 1, 0)); weekStart = weekStart.AddDate(0, 0, 7) {
		_, number := weekStart.ISOWeek()
		week := Week{Number: number}
		for i := range week.Days {
			date := weekStart.AddDate(0, 0, i)
			if date.Month() != month {
				continue
			}
			day := Day{Number: date.Day(), InMonth: true, RedDay: date.Weekday() == time.Sunday}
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
