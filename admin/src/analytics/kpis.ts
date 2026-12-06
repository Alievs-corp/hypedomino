export type MatchDay = { day: string; mode: string; completed: number };

export type Cohort = { start: string; size: number; d1: number | null; d7: number | null };

export type ActiveDay = { day: string; accounts: number; matchesPerAccount: Record<string, number> };

export type EventDay = { day: string; name: string; events: number };

export const totalMatches = "total";

export type KpiReport = {
  from: string;
  to: string;
  aggregateDays: string[];
  matches: MatchDay[];
  activeAccounts: ActiveDay[];
  events: EventDay[];
  dailyCohorts: Cohort[];
  weeklyCohorts: Cohort[];
  funnelDays: number;
  weeklyFunnels: Funnel[];
  revenue: RevenueDay[];
};

export type RevenueDay = { day: string; currency: string; purchases: number; amountMicros: number; arpdauMicros: number | null };

export function fromMicros(micros: number): number {
  return micros / 1_000_000;
}

export function revenueOn(revenue: readonly RevenueDay[], day: string | undefined): RevenueDay[] {
  return revenue.filter((entry) => entry.day === day);
}

export type Funnel = { start: string; installs: number; logins: number; firstMatches: number; purchases: number; final: boolean };

export const defaultWeeks = 4;
export const maxWeeks = 13;
export const defaultFunnelDays = 7;
export const maxFunnelDays = 28;

export function reportWeeks(value: string | undefined): number {
  return boundedWholeNumber(value, maxWeeks, defaultWeeks);
}

export function reportFunnelDays(value: string | undefined): number {
  return boundedWholeNumber(value, maxFunnelDays, defaultFunnelDays);
}

export function reportEnd(value: string | undefined): string | undefined {
  if (!value || !/^[0-9]{4}-[0-9]{2}-[0-9]{2}$/.test(value)) {
    return undefined;
  }
  const parsed = new Date(`${value}T00:00:00Z`);
  return !Number.isNaN(parsed.getTime()) && parsed.toISOString().startsWith(value) ? value : undefined;
}

export function isAggregateDay(report: Pick<KpiReport, "aggregateDays">, day: string): boolean {
  return report.aggregateDays.includes(day);
}

function boundedWholeNumber(value: string | undefined, max: number, fallback: number): number {
  return value && /^[1-9][0-9]?$/.test(value) && Number(value) <= max ? Number(value) : fallback;
}

export type FunnelStep = { step: "install" | "login" | "first_match" | "purchase"; accounts: number; percent: number | null };

export function funnelSteps(funnel: Funnel): FunnelStep[] {
  return [
    { step: "install", accounts: funnel.installs, percent: null },
    { step: "login", accounts: funnel.logins, percent: retentionPercent(funnel.logins, funnel.installs) },
    { step: "first_match", accounts: funnel.firstMatches, percent: retentionPercent(funnel.firstMatches, funnel.logins) },
    { step: "purchase", accounts: funnel.purchases, percent: retentionPercent(funnel.purchases, funnel.firstMatches) },
  ];
}

export function retentionPercent(retained: number | null, size: number): number | null {
  if (retained === null || size === 0) {
    return null;
  }
  return Math.round((retained * 1000) / size) / 10;
}

export type MatchRow = { day: string; perMode: Record<string, number>; total: number };

export function matchModes(matches: readonly MatchDay[]): string[] {
  return [...new Set(matches.map((match) => match.mode))];
}

export function matchRows(matches: readonly MatchDay[]): MatchRow[] {
  const rows = new Map<string, MatchRow>();
  for (const match of matches) {
    const row = rows.get(match.day) ?? { day: match.day, perMode: {}, total: 0 };
    row.perMode[match.mode] = match.completed;
    row.total += match.completed;
    rows.set(match.day, row);
  }
  return [...rows.values()];
}

export type Retention = { cohort: Cohort; retained: number; percent: number | null };

export function latestRetention(cohorts: readonly Cohort[], day: "d1" | "d7"): Retention | null {
  for (let index = cohorts.length - 1; index >= 0; index--) {
    const cohort = cohorts[index]!;
    const retained = cohort[day];
    if (retained !== null) {
      return { cohort, retained, percent: retentionPercent(retained, cohort.size) };
    }
  }
  return null;
}

const csvHeader = "table,start,mode,metric,value";

export function kpisCsv(report: KpiReport): string {
  const lines = [
    ...report.matches.map((match) => ["matches", match.day, match.mode, "completed", String(match.completed)]),
    ...report.aggregateDays.map((day) => ["aggregate_day", day, "", "aggregate", "1"]),
    ...report.activeAccounts.flatMap(activeLines),
    ...report.events.map((event) => ["events", event.day, "", event.name, String(event.events)]),
    ...report.dailyCohorts.flatMap((cohort) => cohortLines("daily_cohort", cohort)),
    ...report.weeklyCohorts.flatMap((cohort) => cohortLines("weekly_cohort", cohort)),
    ...report.weeklyFunnels.flatMap((funnel) => funnelLines(report.funnelDays, funnel)),
    ...report.revenue.flatMap(revenueLines),
  ];
  return [csvHeader, ...lines.map((fields) => fields.join(","))].join("\n") + "\n";
}

export function kpisCsvFileName(report: KpiReport): string {
  return `kpis-${report.from}-${report.to}.csv`;
}

function activeLines(active: ActiveDay): string[][] {
  return [
    ["active", active.day, "", "accounts", String(active.accounts)],
    ...Object.entries(active.matchesPerAccount).map(([mode, perAccount]) => [
      "active",
      active.day,
      mode === totalMatches ? "" : mode,
      "matches_per_account",
      String(perAccount),
    ]),
  ];
}

function revenueLines(entry: RevenueDay): string[][] {
  const metrics: [string, number | null][] = [
    ["purchases", entry.purchases],
    ["amount", fromMicros(entry.amountMicros)],
    ["arpdau", entry.arpdauMicros === null ? null : fromMicros(entry.arpdauMicros)],
  ];
  return metrics.map(([metric, value]) => ["revenue", entry.day, entry.currency, metric, value === null ? "" : String(value)]);
}

function cohortLines(table: string, cohort: Cohort): string[][] {
  const metrics: [string, number | null][] = [
    ["size", cohort.size],
    ["d1_retained", cohort.d1],
    ["d1_percent", retentionPercent(cohort.d1, cohort.size)],
    ["d7_retained", cohort.d7],
    ["d7_percent", retentionPercent(cohort.d7, cohort.size)],
  ];
  return metrics.map(([metric, value]) => [table, cohort.start, "", metric, value === null ? "" : String(value)]);
}

function funnelLines(funnelDays: number, funnel: Funnel): string[][] {
  const metrics: [string, number | null][] = [
    ["window_days", funnelDays],
    ["final", funnel.final ? 1 : 0],
    ...funnelSteps(funnel).flatMap(({ step, accounts, percent }): [string, number | null][] =>
      step === "install" ? [[step, accounts]] : [[step, accounts], [`${step}_percent`, percent]],
    ),
  ];
  return metrics.map(([metric, value]) => ["weekly_funnel", funnel.start, "", metric, value === null ? "" : String(value)]);
}
