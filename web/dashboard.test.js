const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { test } = require("node:test");
const vm = require("node:vm");

function load(context, name) {
  vm.runInContext(readFileSync(`${__dirname}/static/js/${name}.js`, "utf8"), context);
}

const noop = () => {};
const element = () => ({ style: {}, append: noop, appendChild: noop });

test("event times use local fields and titles preserve UTC", () => {
  const context = vm.createContext({ LANG: "en" });
  load(context, "helpers");
  const d = new Date("2026-07-31T21:04:05Z");
  const pad = (n) => String(n).padStart(2, "0");
  const date = [d.getFullYear(), d.getMonth() + 1, d.getDate()].map(pad).join("-");
  const time = [d.getHours(), d.getMinutes(), d.getSeconds()].map(pad).join(":");
  assert.equal(context.fmtEventTime(d.toISOString()), `${date} ${time}`);
  assert.equal(context.fmtUTC(d), "2026-07-31 21:04:05 UTC");
});

test("history requests per refresh with the dashboard series", async (t) => {
  let requests = 0;
  const context = vm.createContext({
    URLSearchParams, LANG: "en", t: (text) => text,
    document: { createElement: element, getElementById: element },
    createSpark: element,
    fetch: async () => {
      requests++;
      return { ok: true, json: () => ({ points: [{ value: 1.25, time: 42 }] }) };
    },
  });
  load(context, "helpers");
  load(context, "metrics");
  const series = vm.runInContext(
    "[...Object.values(METRICS).flat(), ...Object.values(PRIMARY_HISTORY)]", context
  );
  const metrics = series.flatMap(({ history, extraHistory }) => [history, extraHistory]).filter(Boolean);
  const fetchHistory = context.createHistoryFetcher();
  const first = fetchHistory(metrics[0]);
  assert.equal(first, fetchHistory(metrics[0]));
  await Promise.all(metrics.map((metric) => fetchHistory(metric)));
  assert.equal(first, fetchHistory(metrics[0]));
  assert.equal(requests, new Set(metrics).size);
  t.diagnostic(`History requests/refresh: uncached ${metrics.length}, cached ${requests}`);
  assert.deepEqual([...(await first).values], [1.25]);
  assert.deepEqual([...(await first).times], [42]);
  const scoped = fetchHistory(metrics[0], "a");
  assert.equal(scoped, fetchHistory(metrics[0], "a"));
  assert.notEqual(scoped, fetchHistory(metrics[0], "b"));
  assert.notEqual(first, context.createHistoryFetcher()(metrics[0]));
  assert.equal(requests, new Set(metrics).size + 3);
});

test("interval skips a pending tick and resumes after failure", async () => {
  let calls = 0;
  let interval;
  const context = vm.createContext({
    addPasswordToggles: noop, initAuth: noop, initI18n: noop, LANG: "en", t: (text) => text,
    document: { querySelectorAll: () => [], getElementById: element },
    setInterval: (fn) => { interval = fn; },
    tickSysInfo: noop, tickUptimeSessions: noop,
    fetch: async () => { calls++; throw Error("offline"); },
  });
  load(context, "helpers");
  load(context, "main");
  await interval();
  await new Promise(setImmediate);
  assert.equal(calls, 1);
  await interval();
  assert.equal(calls, 2);
});

test("i18n: English by default, Spanish from storage, server messages too", () => {
  const i18n = (stored) => {
    const context = vm.createContext({ localStorage: { getItem: () => stored } });
    load(context, "i18n");
    return context;
  };
  const en = i18n(null);
  assert.equal(en.t("{n} containers", { n: 3 }), "3 containers");
  assert.equal(en.tServer("Disk / almost full"), "Disk / almost full");
  assert.equal(i18n("fr").t("Users"), "Users");

  const es = i18n("es");
  assert.equal(es.t("{n} containers", { n: 3 }), "3 contenedores");
  assert.equal(es.t("not in the dictionary {x}", { x: 1 }), "not in the dictionary 1");
  assert.equal(es.tServer("wrong username or password"), "usuario o contraseña incorrectos");
  assert.equal(es.tServer("Disk /data almost full"), "Disco /data casi lleno");
  assert.equal(es.tServer("High disk latency on sda"), "Latencia de disco alta en sda");
  assert.equal(es.tServer("some new server error"), "some new server error");
});
