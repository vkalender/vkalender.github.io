package main

import (
	"bytes"
	"embed"
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/vkalender/vkalender.github.io/internal/calendar"
)

//go:embed page.html
var pageFiles embed.FS

const (
	firstYear = 1900
	lastYear  = 2100
)

type monthOption struct {
	Number int
	Name   string
}

type pageData struct {
	calendar.Month
	Year, MonthNumber                                int
	Root                                             string
	PreviousMonth, NextMonth, PreviousYear, NextYear string
	Years                                            []int
	Months                                           []monthOption
}

func main() {
	month := flag.String("month", "", "month shown on the home page (YYYY-MM; defaults to the current month in Sweden)")
	output := flag.String("out", "public", "output directory")
	flag.Parse()
	if err := build(*month, *output); err != nil {
		log.Fatal(err)
	}
}

func build(month, output string) error {
	var date time.Time
	if month == "" {
		location, err := time.LoadLocation("Europe/Stockholm")
		if err != nil {
			return fmt.Errorf("load Swedish time zone: %w", err)
		}
		date = time.Now().In(location)
	} else {
		var err error
		date, err = time.Parse("2006-01", month)
		if err != nil {
			return fmt.Errorf("parse month %q (expected YYYY-MM): %w", month, err)
		}
	}

	if date.Year() < firstYear || date.Year() > lastYear {
		return fmt.Errorf("month must be between %d-01 and %d-12", firstYear, lastYear)
	}
	page, err := template.ParseFS(pageFiles, "page.html")
	if err != nil {
		return fmt.Errorf("parse page template: %w", err)
	}

	years := make([]int, 0, lastYear-firstYear+1)
	for year := firstYear; year <= lastYear; year++ {
		years = append(years, year)
	}
	months := make([]monthOption, 0, 12)
	for month := time.January; month <= time.December; month++ {
		data, err := calendar.NewMonth(2000, month)
		if err != nil {
			return err
		}
		months = append(months, monthOption{Number: int(month), Name: data.Name})
	}

	if err := writePage(page, output, "index.html", "", date, years, months); err != nil {
		return err
	}
	for year := firstYear; year <= lastYear; year++ {
		for month := time.January; month <= time.December; month++ {
			date := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
			if err := writePage(page, output, pagePath(date), "../../", date, years, months); err != nil {
				return err
			}
		}
	}
	return nil
}

func pagePath(date time.Time) string {
	return date.Format("2006/01/index.html")
}

func writePage(page *template.Template, output, path, root string, date time.Time, years []int, months []monthOption) error {
	month, err := calendar.NewMonth(date.Year(), date.Month())
	if err != nil {
		return err
	}
	data := pageData{
		Month: month, Year: date.Year(), MonthNumber: int(date.Month()),
		Root: root, Years: years, Months: months,
	}
	link := func(date time.Time) string {
		if date.Year() < firstYear || date.Year() > lastYear {
			return ""
		}
		return root + pagePath(date)
	}
	first := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
	data.PreviousMonth = link(first.AddDate(0, -1, 0))
	data.NextMonth = link(first.AddDate(0, 1, 0))
	data.PreviousYear = link(first.AddDate(-1, 0, 0))
	data.NextYear = link(first.AddDate(1, 0, 0))

	var html bytes.Buffer
	if err := page.Execute(&html, data); err != nil {
		return fmt.Errorf("render %s: %w", path, err)
	}
	filename := filepath.Join(output, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return fmt.Errorf("create directory for %s: %w", path, err)
	}
	if err := os.WriteFile(filename, html.Bytes(), 0644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
