const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");

const page = fs.readFileSync(path.join(__dirname, "page.html"), "utf8");
const settings = page.match(/<script id="settings-script">([\s\S]*?)<\/script>/)[1];
const script = page.match(/<script id="theme-script">([\s\S]*?)<\/script>/)[1];

function openCalendar(storage, systemDark) {
  const button = {
    hidden: true,
    attributes: {},
    setAttribute(key, value) { this.attributes[key] = value; },
    addEventListener(type, handler) { this.click = handler; },
  };
  const document = {documentElement: {dataset: {}}, getElementById() { return button; }};
  const window = {
    localStorage: {
      getItem(key) { return storage.has(key) ? storage.get(key) : null; },
      setItem(key, value) { storage.set(key, value); },
    },
    matchMedia() { return {matches: systemDark}; },
  };
  vm.runInNewContext(settings + script, {document, window, console});
  return {button, document};
}

test("theme starts with the system preference and the choice persists", () => {
  const storage = new Map();
  const first = openCalendar(storage, true);
  assert.equal(first.document.documentElement.dataset.theme, "dark");
  assert.equal(first.button.hidden, false);
  assert.equal(first.button.attributes["aria-label"], "Byt till ljust läge");

  first.button.click();
  assert.equal(first.document.documentElement.dataset.theme, "light");
  assert.equal(first.button.attributes["aria-label"], "Byt till mörkt läge");

  const next = openCalendar(storage, true);
  assert.equal(next.document.documentElement.dataset.theme, "light");
  next.button.click();
  assert.equal(next.document.documentElement.dataset.theme, "dark");
  assert.equal(openCalendar(storage, false).document.documentElement.dataset.theme, "dark");
});
