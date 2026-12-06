import assert from "node:assert/strict";
import { test } from "node:test";
import {
  fromMicros,
  funnelSteps,
  kpisCsv,
  kpisCsvFileName,
  latestRetention,
  matchModes,
  matchRows,
  reportFunnelDays,
  reportWeeks,
  retentionPercent,
  revenueOn,
  reportEnd,
  isAggregateDay,
  type KpiReport,
} from "./kpis.ts";

const report: KpiReport = {
  from: "2026-11-09",
  to: "2026-11-11",
  aggregateDays: ["2026-11-09"],
  matches: [
    { day: "2026-11-09", mode: "1v1", completed: 3 },
    { day: "2026-11-09", mode: "2v2", completed: 1 },
    { day: "2026-11-10", mode: "1v1", completed: 0 },
    { day: "2026-11-10", mode: "2v2", completed: 2 },
  ],
  activeAccounts: [
    { day: "2026-11-09", accounts: 3, matchesPerAccount: { "1v1": 1, "2v2": 0.33, total: 1.33 } },
    { day: "2026-11-10", accounts: 0, matchesPerAccount: {} },
  ],
  events: [
    { day: "2026-11-09", name: "app_open", events: 42 },
    { day: "2026-11-10", name: "screen_view", events: 1 },
  ],
  dailyCohorts: [
    { start: "2026-11-09", size: 3, d1: 1, d7: null },
    { start: "2026-11-10", size: 0, d1: null, d7: null },
  ],
  weeklyCohorts: [{ start: "2026-11-09", size: 3, d1: null, d7: null }],
  funnelDays: 7,
  weeklyFunnels: [{ start: "2026-11-09", installs: 3, logins: 2, firstMatches: 0, purchases: 0, final: false }],
  revenue: [
    { day: "2026-11-09", currency: "EUR", purchases: 2, amountMicros: 3980000, arpdauMicros: 1326667 },
    { day: "2026-11-10", currency: "TRY", purchases: 1, amountMicros: 59990000, arpdauMicros: null },
  ],
};

test("only a whole number of weeks from 1 to 13 is asked for, otherwise 4", () => {
  assert.equal(reportWeeks("1"), 1);
  assert.equal(reportWeeks("13"), 13);
  assert.equal(reportWeeks(undefined), 4);
  assert.equal(reportWeeks("0"), 4);
  assert.equal(reportWeeks("14"), 4);
  assert.equal(reportWeeks("2.5"), 4);
  assert.equal(reportWeeks("x"), 4);
});

test("only a whole number of funnel days from 1 to 28 is asked for, otherwise 7", () => {
  assert.equal(reportFunnelDays("1"), 1);
  assert.equal(reportFunnelDays("28"), 28);
  assert.equal(reportFunnelDays(undefined), 7);
  assert.equal(reportFunnelDays("0"), 7);
  assert.equal(reportFunnelDays("29"), 7);
  assert.equal(reportFunnelDays("1.5"), 7);
});

test("the end is a real calendar day written as YYYY-MM-DD, otherwise none", () => {
  assert.equal(reportEnd("2025-10-01"), "2025-10-01");
  assert.equal(reportEnd("2024-02-29"), "2024-02-29");
  assert.equal(reportEnd(undefined), undefined);
  assert.equal(reportEnd(""), undefined);
  assert.equal(reportEnd("2025-02-29"), undefined);
  assert.equal(reportEnd("2025-13-01"), undefined);
  assert.equal(reportEnd("2025-1-01"), undefined);
  assert.equal(reportEnd("yesterday"), undefined);
});

test("a day counted into the daily aggregates is marked", () => {
  assert.equal(isAggregateDay(report, "2026-11-09"), true);
  assert.equal(isAggregateDay(report, "2026-11-10"), false);
});

test("each funnel step after install is a share of the step before it", () => {
  assert.deepEqual(funnelSteps({ start: "2026-11-09", installs: 8, logins: 6, firstMatches: 3, purchases: 1, final: true }), [
    { step: "install", accounts: 8, percent: null },
    { step: "login", accounts: 6, percent: 75 },
    { step: "first_match", accounts: 3, percent: 50 },
    { step: "purchase", accounts: 1, percent: 33.3 },
  ]);
  assert.deepEqual(funnelSteps({ start: "2026-11-16", installs: 0, logins: 0, firstMatches: 0, purchases: 0, final: false })[1], { step: "login", accounts: 0, percent: null });
});

test("retention is the share of the cohort with one decimal, none while pending or empty", () => {
  assert.equal(retentionPercent(1, 3), 33.3);
  assert.equal(retentionPercent(2, 3), 66.7);
  assert.equal(retentionPercent(0, 4), 0);
  assert.equal(retentionPercent(null, 3), null);
  assert.equal(retentionPercent(0, 0), null);
});

test("matches become one row per day with every mode and the total", () => {
  assert.deepEqual(matchModes(report.matches), ["1v1", "2v2"]);
  assert.deepEqual(matchRows(report.matches), [
    { day: "2026-11-09", perMode: { "1v1": 3, "2v2": 1 }, total: 4 },
    { day: "2026-11-10", perMode: { "1v1": 0, "2v2": 2 }, total: 2 },
  ]);
});

test("the latest retention is the newest cohort whose return day has ended", () => {
  assert.deepEqual(latestRetention(report.dailyCohorts, "d1"), { cohort: report.dailyCohorts[0], retained: 1, percent: 33.3 });
  assert.equal(latestRetention(report.dailyCohorts, "d7"), null);
});

test("revenue is read per day and currency from micros", () => {
  assert.equal(fromMicros(1990000), 1.99);
  assert.equal(fromMicros(0), 0);
  assert.deepEqual(revenueOn(report.revenue, "2026-11-10"), [report.revenue[1]]);
  assert.deepEqual(revenueOn(report.revenue, "2026-11-11"), []);
  assert.deepEqual(revenueOn(report.revenue, undefined), []);
});

test("the CSV lists the completed matches, the aggregate days, the active accounts, the event counts with matches per account, every cohort with its counts and shares, every weekly funnel and the revenue per day and currency", () => {
  assert.equal(kpisCsvFileName(report), "kpis-2026-11-09-2026-11-11.csv");
  assert.equal(
    kpisCsv(report),
    [
      "table,start,mode,metric,value",
      "matches,2026-11-09,1v1,completed,3",
      "matches,2026-11-09,2v2,completed,1",
      "matches,2026-11-10,1v1,completed,0",
      "matches,2026-11-10,2v2,completed,2",
      "aggregate_day,2026-11-09,,aggregate,1",
      "active,2026-11-09,,accounts,3",
      "active,2026-11-09,1v1,matches_per_account,1",
      "active,2026-11-09,2v2,matches_per_account,0.33",
      "active,2026-11-09,,matches_per_account,1.33",
      "active,2026-11-10,,accounts,0",
      "events,2026-11-09,,app_open,42",
      "events,2026-11-10,,screen_view,1",
      "daily_cohort,2026-11-09,,size,3",
      "daily_cohort,2026-11-09,,d1_retained,1",
      "daily_cohort,2026-11-09,,d1_percent,33.3",
      "daily_cohort,2026-11-09,,d7_retained,",
      "daily_cohort,2026-11-09,,d7_percent,",
      "daily_cohort,2026-11-10,,size,0",
      "daily_cohort,2026-11-10,,d1_retained,",
      "daily_cohort,2026-11-10,,d1_percent,",
      "daily_cohort,2026-11-10,,d7_retained,",
      "daily_cohort,2026-11-10,,d7_percent,",
      "weekly_cohort,2026-11-09,,size,3",
      "weekly_cohort,2026-11-09,,d1_retained,",
      "weekly_cohort,2026-11-09,,d1_percent,",
      "weekly_cohort,2026-11-09,,d7_retained,",
      "weekly_cohort,2026-11-09,,d7_percent,",
      "weekly_funnel,2026-11-09,,window_days,7",
      "weekly_funnel,2026-11-09,,final,0",
      "weekly_funnel,2026-11-09,,install,3",
      "weekly_funnel,2026-11-09,,login,2",
      "weekly_funnel,2026-11-09,,login_percent,66.7",
      "weekly_funnel,2026-11-09,,first_match,0",
      "weekly_funnel,2026-11-09,,first_match_percent,0",
      "weekly_funnel,2026-11-09,,purchase,0",
      "weekly_funnel,2026-11-09,,purchase_percent,",
      "revenue,2026-11-09,EUR,purchases,2",
      "revenue,2026-11-09,EUR,amount,3.98",
      "revenue,2026-11-09,EUR,arpdau,1.326667",
      "revenue,2026-11-10,TRY,purchases,1",
      "revenue,2026-11-10,TRY,amount,59.99",
      "revenue,2026-11-10,TRY,arpdau,",
    ].join("\n") + "\n",
  );
});
