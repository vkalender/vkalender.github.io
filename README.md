# Veckokalender

A Swedish month calendar with ISO week numbers, public holidays and eves.
Sundays, public holidays and eves are displayed in red. Eves are not public
holidays by themselves, and whether someone
has the day off depends on their workplace and agreement.

Website: https://vkalender.github.io/

## Run locally

Install the Go version specified in `go.mod` and Node.js 20 or newer for the
interaction tests, then run:

```sh
go test ./...
node --test cmd/build/*.test.js
go run ./cmd/build
```

Open `public/index.html` in a browser. By default, the home page shows the
current month in Sweden. Use the navigation links or selectors to browse
1900–2100. With JavaScript enabled, today's date is highlighted using Sweden's
time zone, **Idag** returns to the current month, Persian dates can be shown
or hidden, and the light/dark setting is remembered in the browser. Persian dates
use the browser's calendar conversion. The first day of Farvardin is marked
with 🌱 for Nowruz, even when Persian dates are hidden. March pages show the
estimated spring equinox in Swedish and Iranian time for 1951–2050, calculated using
Meeus's astronomical algorithm and an estimate of ΔT; predicted times and
future time-zone rules may change. The equinox may occur on a different date
from the first day of Farvardin. Swedish daylight-saving clock changes are
marked 🕒 +1h or −1h using the time-zone database, including historical rules;
future rules may change. Other Iranian holidays are not included.
Selected Swedish name days are marked 🌼: [Sandra on 17 February](https://www.namn.nu/namn/sandra/)
and [Aron on 1 July](https://www.namn.nu/namn/aron/). These dates follow the
current calendar and are also shown for historical years.
Holiday definitions follow current Swedish rules and may not
reflect historical changes. The calendar has seasonal colours, including an
Easter theme in months containing Easter holidays and snowfall in December.
Reduced-motion settings disable the animation. On narrow screens, holiday names
remain available to screen readers but are hidden
visually. To choose another month for the home page:

```sh
go run ./cmd/build -month 2024-12
```

The generated site is intentionally not committed. Use `-out` to choose another
output directory.

## Analytics

Pages include Cloudflare Web Analytics. Visit the Cloudflare dashboard's Web
Analytics section to view page views and visits. The configured hostname must
match the site's hostname. Visitors' browsers send analytics data to Cloudflare;
blocking the script prevents those visits from being counted.

## Publish on GitHub Pages

In the repository's **Settings → Pages**, select **GitHub Actions** as the
build and deployment source. If your local branch is still named `master`,
rename it with `git branch -M main` before pushing the project to `main`. The
workflow runs the tests, builds the site and publishes it; it also rebuilds
daily so the home page's displayed month changes automatically.
