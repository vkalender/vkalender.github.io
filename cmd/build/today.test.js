const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");

const page = fs.readFileSync(path.join(__dirname, "page.html"), "utf8");
const script = page.match(/<script>([\s\S]*?)<\/script>/)[1];

function openCalendar(year, month, initialTime, baseURI = "https://example.test/week-calendar/2024/12/index.html") {
  let now = initialTime;
  class Clock extends Date {
    constructor() { super(now); }
  }
  const cells = new Map([24, 25].map(day => {
    const classes = new Set(["red"]);
    const cell = {
      classList: {
        add: value => classes.add(value),
        remove: value => classes.delete(value),
        contains: value => classes.has(value),
      },
      attributes: {},
      setAttribute(key, value) { this.attributes[key] = value; },
      removeAttribute(key) { delete this.attributes[key]; },
      appendChild(label) { this.label = label; label.remove = () => { this.label = null; }; },
      querySelector() { return this.label; },
    };
    return [day, cell];
  }));
  const calendar = {
    dataset: {year: String(year), month: String(month)},
    querySelector(selector) {
      if (selector === "td.today") return [...cells.values()].find(cell => cell.classList.contains("today"));
      const match = selector.match(/td\[data-day="(\d+)"\]/);
      return match ? cells.get(Number(match[1])) : null;
    },
  };
  const form = {
    dataset: {root: "../../"},
    elements: {year: {value: "2022"}, month: {value: "06"}},
    addEventListener(type, handler) { this.handler = handler; },
  };
  const link = {};
  const document = {
    baseURI,
    getElementById(id) { return id === "jump" ? form : link; },
    querySelector() { return calendar; },
    createElement() { return {}; },
  };
  const window = {location: {}};
  let tick;
  vm.runInNewContext(script, {
    document, window, URL, Intl, Date: Clock,
    setInterval(handler) { tick = handler; },
  });
  return {cells, link, form, window, advance(time) { now = time; tick(); }};
}

test("today follows Swedish time, including midnight and year changes", () => {
  const page = openCalendar(2024, 12, "2024-12-23T23:30:00Z");
  assert.equal(page.cells.get(24).attributes["aria-current"], "date");
  assert.equal(page.cells.get(24).label.textContent, "Idag");
  assert.equal(page.link.href, "https://example.test/week-calendar/2024/12/index.html");

  page.advance("2024-12-24T23:30:00Z");
  assert.equal(page.cells.get(24).attributes["aria-current"], undefined);
  assert.equal(page.cells.get(24).label, null);
  assert.equal(page.cells.get(24).classList.contains("red"), true);
  assert.equal(page.cells.get(25).attributes["aria-current"], "date");

  page.advance("2024-12-31T23:30:00Z");
  assert.equal(page.cells.get(25).attributes["aria-current"], undefined);
  assert.equal(page.link.href, "https://example.test/week-calendar/2025/01/index.html");
});

test("another month has no today marker and navigation still works", () => {
  const page = openCalendar(2025, 1, "2024-12-23T23:30:00Z");
  assert.equal([...page.cells.values()].some(cell => cell.classList.contains("today")), false);
  assert.equal(page.link.href, "https://example.test/week-calendar/2024/12/index.html");
  page.form.handler({preventDefault() {}});
  assert.equal(page.window.location.href, "https://example.test/week-calendar/2022/06/index.html");
});

test("today and month selection work when the site is at the domain root", () => {
  const page = openCalendar(2024, 12, "2024-12-23T23:30:00Z", "https://example.test/2024/12/index.html");
  assert.equal(page.link.href, "https://example.test/2024/12/index.html");
  page.form.handler({preventDefault() {}});
  assert.equal(page.window.location.href, "https://example.test/2022/06/index.html");
});
