const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { test } = require("node:test");
const vm = require("node:vm");

function load(context, name) {
  vm.runInContext(readFileSync(`${__dirname}/static/js/${name}.js`, "utf8"), context);
}

const noop = () => {};
const element = () => ({ style: {}, append: noop, appendChild: noop });

test("history requests per refresh with the dashboard series", async (t) => {
  let requests = 0;
  const context = vm.createContext({
    URLSearchParams,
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
    addPasswordToggles: noop, initAuth: noop,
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
