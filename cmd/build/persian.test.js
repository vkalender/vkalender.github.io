const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");

const page = fs.readFileSync(path.join(__dirname, "page.html"), "utf8");
const script = page.match(/<script id="persian-script">([\s\S]*?)<\/script>/)[1];

function openCalendar(year, month, days, storage = new Map(), intl = Intl) {
  const cells = new Map(days.map(day => {
    const cell = {
      dataset: {day: String(day)},
      querySelector() { return {after(label) { cell.label = label; }}; },
    };
    return [day, cell];
  }));
  const calendar = {
    dataset: {year: String(year), month: String(month)},
    querySelectorAll() { return [...cells.values()]; },
  };
  const toggle = {
    hidden: true,
    attributes: {},
    setAttribute(key, value) { this.attributes[key] = value; },
    addEventListener(type, handler) { this.click = handler; },
  };
  const summary = {hidden: true};
  const months = {};
  const elements = {"persian-toggle": toggle, "persian-summary": summary, "persian-months": months};
  const document = {
    querySelector() { return calendar; },
    getElementById(id) { return elements[id]; },
    createElement() {
      return {attributes: {}, setAttribute(key, value) { this.attributes[key] = value; }};
    },
  };
  const window = {localStorage: {
    getItem(key) { return storage.has(key) ? storage.get(key) : null; },
    setItem(key, value) { storage.set(key, value); },
  }};
  vm.runInNewContext(script, {document, window, Intl: intl, Date, console});
  return {cells, toggle, summary, months};
}

test("Persian dates cross Nowruz and leap years correctly", () => {
  const calendar2024 = openCalendar(2024, 3, [19, 20, 21]);
  assert.equal(calendar2024.cells.get(19).label.title, "۲۹ اسفند ۱۴۰۲");
  assert.equal(calendar2024.cells.get(20).label.title, "۱ فروردین ۱۴۰۳");
  assert.equal(calendar2024.cells.get(20).label.textContent, "۱");
  assert.equal(calendar2024.cells.get(20).label.attributes["aria-label"], "۱ فروردین ۱۴۰۳");
  assert.equal(calendar2024.months.textContent, "اسفند ۱۴۰۲ – فروردین ۱۴۰۳");

  const calendar2025 = openCalendar(2025, 3, [20, 21]);
  assert.equal(calendar2025.cells.get(20).label.title, "۳۰ اسفند ۱۴۰۳");
  assert.equal(calendar2025.cells.get(21).label.title, "۱ فروردین ۱۴۰۴");
});

test("the Persian date preference persists across months", () => {
  const storage = new Map();
  const first = openCalendar(2024, 3, [19, 20], storage);
  assert.equal(first.toggle.hidden, false);
  assert.equal(first.cells.get(20).label.hidden, false);
  first.toggle.click();
  assert.equal(first.cells.get(20).label.hidden, true);
  assert.equal(first.summary.hidden, true);
  assert.equal(first.toggle.attributes["aria-pressed"], "false");

  const next = openCalendar(2024, 4, [19, 20], storage);
  assert.equal(next.cells.get(20).label.hidden, true);
  next.toggle.click();
  assert.equal(next.cells.get(20).label.hidden, false);
  assert.equal(next.summary.hidden, false);
  assert.equal(next.toggle.attributes["aria-pressed"], "true");
});

test("unsupported Persian calendars are reported rather than mislabelled", () => {
  const intl = {DateTimeFormat: class { resolvedOptions() { return {calendar: "gregory"}; } }};
  const result = openCalendar(2024, 3, [20], new Map(), intl);
  assert.equal(result.toggle.hidden, true);
  assert.equal(result.summary.hidden, false);
  assert.match(result.summary.textContent, /stöds inte/);
  assert.equal(result.cells.get(20).label, undefined);
});
