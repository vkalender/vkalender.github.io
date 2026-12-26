package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	dir := t.TempDir()
	if err := build("2024-12", dir); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		path string
		want []string
	}{
		{"index.html", []string{
			"december 2024", ">48</th>", ">1</th>", "Juldagen", "Julafton", "Nyårsafton",
			`<main data-year="2024" data-month="12">`,
			`<td data-day="24" class="red"><span class="date">24</span><span class="holiday">Julafton</span></td>`,
			`<td data-day="31" class="red"><span class="date">31</span><span class="holiday">Nyårsafton</span></td>`,
			`<td data-day="23"><span class="date">23</span></td>`,
			`<input id="persian-toggle" type="checkbox" checked>`,
			`<label for="persian-toggle">Persisk kalender: <span id="persian-months" lang="fa" dir="rtl"></span></label>`,
			`id="today-link" href="index.html">Idag</a>`,
			`href="2023/12/index.html" aria-label="Föregående år" title="Föregående år">&lt;&lt;</a>`,
			`href="2024/11/index.html" aria-label="Föregående månad" title="Föregående månad">&lt;</a>`,
			`href="2025/01/index.html" aria-label="Nästa månad" title="Nästa månad">&gt;</a>`,
			`href="2025/12/index.html" aria-label="Nästa år" title="Nästa år">&gt;&gt;</a>`,
			`<div class="calendar" data-season="christmas">`,
			`<span class="snow" aria-hidden="true">`,
			`<h1>december 2024 <span class="season-icon"`,
			`<option value="2024" selected>`, `<option value="12" selected>`,
		}},
		{"2024/06/index.html", []string{
			`data-season="midsummer"`,
			`<td data-day="21" class="red"><span class="date">21</span><span class="holiday">Midsommarafton</span></td>`,
		}},
		{"2027/02/index.html", []string{
			`<td data-day="17"><span class="date">17</span><span class="name-day" title="Namnsdag: Sandra">`,
			`<span class="name-day-name">Sandra</span>`,
		}},
		{"2027/07/index.html", []string{
			`<td data-day="1"><span class="date">1</span><span class="name-day" title="Namnsdag: Aron">`,
			`<span class="name-day-name">Aron</span>`,
		}},
		{"2025/04/index.html", []string{
			`data-season="easter"`,
			`<td data-day="18" class="red"><span class="date">18</span><span class="holiday">Långfredagen</span></td>`,
		}},
		{"2027/03/index.html", []string{
			"Nowruz: vårdagjämningen inträffar cirka 20 mars kl",
			"(svensk tid)",
			"20 mars kl 23:54 (iransk tid)",
			`<span class="clock-change" title="Sommartid börjar, klockan ställs fram en timme"`,
			">🕒&#43;1h</span>",
			"28 mars: sommartid börjar",
		}},
		{"2027/10/index.html", []string{
			`<span class="clock-change" title="Sommartid slutar, klockan ställs tillbaka en timme"`,
			">🕒-1h</span>",
			"31 oktober: sommartid slutar",
		}},
		{"1900/03/index.html", []string{
			"tiden för vårdagjämningen visas för åren 1951–2050",
		}},
		{"2023/12/index.html", []string{
			`<td data-day="24" class="red"><span class="date">24</span><span class="holiday">Julafton</span></td>`,
		}},
		{"2025/01/index.html", []string{
			"januari 2025", `href="../../2024/12/index.html"`, `href="../../2026/01/index.html"`,
			`href="../../index.html"`, `data-root="../../"`,
		}},
		{"1900/01/index.html", []string{
			`<span role="link" aria-disabled="true" aria-label="Föregående år" title="Föregående år">&lt;&lt;</span>`,
			`<span role="link" aria-disabled="true" aria-label="Föregående månad" title="Föregående månad">&lt;</span>`,
		}},
		{"2100/12/index.html", []string{
			`<span role="link" aria-disabled="true" aria-label="Nästa månad" title="Nästa månad">&gt;</span>`,
			`<span role="link" aria-disabled="true" aria-label="Nästa år" title="Nästa år">&gt;&gt;</span>`,
		}},
	}
	beacon := regexp.MustCompile(`<script type='module' src='https://static\.cloudflareinsights\.com/beacon\.min\.js' data-cf-beacon='([^']+)'></script>`)
	for _, tt := range tests {
		page, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(tt.path)))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range tt.want {
			if !strings.Contains(string(page), want) {
				t.Errorf("%s does not contain %q", tt.path, want)
			}
		}
		if strings.Contains(string(page), `class="birthday"`) || strings.Contains(string(page), "🎂") {
			t.Errorf("%s still contains birthday markers", tt.path)
		}
		matches := beacon.FindAllSubmatch(page, -1)
		if len(matches) != 1 {
			t.Errorf("%s has %d analytics scripts, want 1", tt.path, len(matches))
		} else {
			var settings struct {
				Token string `json:"token"`
			}
			if err := json.Unmarshal(matches[0][1], &settings); err != nil || settings.Token == "" {
				t.Errorf("%s has invalid analytics settings", tt.path)
			}
		}
		if tt.path == "index.html" {
			html := string(page)
			if strings.Contains(html, "Veckonummer enligt") || strings.Contains(html, "Helgdagar visas enligt") || strings.Contains(html, "(afton)") {
				t.Error("removed descriptions are still present")
			}
			if strings.Index(html, `id="persian-toggle"`) > strings.Index(html, `for="persian-toggle"`) {
				t.Error("Persian calendar checkbox should appear before its label")
			}
		}
	}
}

func TestBuildRejectsInvalidMonth(t *testing.T) {
	for _, month := range []string{"2024-13", "1899-12", "2101-01"} {
		if err := build(month, t.TempDir()); err == nil {
			t.Errorf("expected month %q to fail", month)
		}
	}
}
