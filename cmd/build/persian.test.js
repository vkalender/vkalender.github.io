const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");

const page = fs.readFileSync(path.join(__dirname, "page.html"), "utf8");
const settings = page.match(/<script id="settings-script">([\s\S]*?)<\/script>/)[1];
const script = page.match(/<script id="persian-script">([\s\S]*?)<\/script>/)[1];

function openCalendar(year, month, days, storage = new Map(), intl = Intl) {
  const cells = new Map(days.map(day => {
    const cell = {
      dataset: {day: String(day)},
      querySelector() { return {after(label) { cell.label = label; }}; },
      appendChild(marker) { cell.marker = marker; },
    };
    return [day, cell];
  }));
  const calendar = {
    dataset: {year: String(year), month: String(month)},
    querySelectorAll() { return [...cells.values()]; },
  };
  const toggle = {
    checked: true,
    addEventListener(type, handler) { this.change = handler; },
  };
  const control = {hidden: true};
  const error = {hidden: true};
  const months = {};
  const elements = {"persian-toggle": toggle, "persian-control": control, "persian-error": error, "persian-months": months};
  const document = {
    querySelector() { return calendar; },
    getElementById(id) { return elements[id]; },
    createElement() {
      return {
        attributes: {}, children: [],
        setAttribute(key, value) { this.attributes[key] = value; },
        appendChild(child) { this.children.push(child); },
      };
    },
  };
  const window = {localStorage: {
    getItem(key) { return storage.has(key) ? storage.get(key) : null; },
    setItem(key, value) { storage.set(key, value); },
  }};
  vm.runInNewContext(settings + script, {document, window, Intl: intl, Date, console});
  return {cells, toggle, control, error, months};
}

test("Persian dates cross Nowruz and leap years correctly", () => {
  const calendar2024 = openCalendar(2024, 3, [19, 20, 21]);
  assert.equal(calendar2024.cells.get(19).label.title, "۲۹ اسفند ۱۴۰۲");
  assert.equal(calendar2024.cells.get(20).label.title, "۱ فروردین ۱۴۰۳");
  assert.equal(calendar2024.cells.get(20).label.textContent, "۱");
  assert.equal(calendar2024.cells.get(20).label.attributes["aria-label"], "۱ فروردین ۱۴۰۳");
  assert.equal(calendar2024.cells.get(20).marker.textContent, "🌱");
  assert.equal(calendar2024.cells.get(20).marker.children[0].textContent, " Nowruz");
  assert.equal(calendar2024.cells.get(19).marker, undefined);
  assert.equal(calendar2024.months.textContent, "اسفند ۱۴۰۲ – فروردین ۱۴۰۳");

  const calendar2025 = openCalendar(2025, 3, [20, 21]);
  assert.equal(calendar2025.cells.get(20).label.title, "۳۰ اسفند ۱۴۰۳");
  assert.equal(calendar2025.cells.get(21).label.title, "۱ فروردین ۱۴۰۴");
  assert.equal(calendar2025.cells.get(21).marker.textContent, "🌱");
  assert.equal(calendar2025.cells.get(20).marker, undefined);
});

test("the Persian date preference persists across months", () => {
  const storage = new Map();
  const first = openCalendar(2024, 3, [19, 20], storage);
  assert.equal(first.control.hidden, false);
  assert.equal(first.cells.get(20).label.hidden, false);
  first.toggle.checked = false;
  first.toggle.change();
  assert.equal(first.cells.get(20).label.hidden, true);
  assert.equal(first.cells.get(20).marker.textContent, "🌱");
  assert.equal(first.toggle.checked, false);

  const next = openCalendar(2024, 4, [19, 20], storage);
  assert.equal(next.cells.get(20).label.hidden, true);
  assert.equal(next.toggle.checked, false);
  next.toggle.checked = true;
  next.toggle.change();
  assert.equal(next.cells.get(20).label.hidden, false);
  assert.equal(next.toggle.checked, true);
});

test("unsupported Persian calendars are reported rather than mislabelled", () => {
  const intl = {DateTimeFormat: class { resolvedOptions() { return {calendar: "gregory"}; } }};
  const result = openCalendar(2024, 3, [20], new Map(), intl);
  assert.equal(result.control.hidden, true);
  assert.equal(result.error.hidden, false);
  assert.match(result.error.textContent, /stöds inte/);
  assert.equal(result.cells.get(20).label, undefined);
});
