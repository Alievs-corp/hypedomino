import { adminApi } from "@/admin/api";
import { canView } from "@/admin/navigation";
import { currentAdmin } from "@/admin/session";
import {
  fromMicros,
  funnelSteps,
  isAggregateDay,
  kpisCsv,
  kpisCsvFileName,
  latestRetention,
  matchModes,
  matchRows,
  maxFunnelDays,
  maxWeeks,
  reportEnd,
  reportFunnelDays,
  reportWeeks,
  retentionPercent,
  revenueOn,
  totalMatches,
  type ActiveDay,
  type Cohort,
  type Funnel,
  type KpiReport,
  type Retention,
  type RevenueDay,
} from "@/analytics/kpis";
import { serverTranslator } from "@/i18n/server";
import type { Translate } from "@/i18n/translate";

export const dynamic = "force-dynamic";

export default async function KpisPage({ searchParams }: { searchParams: Promise<{ weeks?: string; funnelDays?: string; to?: string }> }) {
  const t = await serverTranslator();
  const admin = await currentAdmin();
  if (!admin) {
    return <Notice text={t("auth.required")} />;
  }
  if (!canView(admin.permissions, "dashboards")) {
    return <Notice text={t("auth.forbidden")} />;
  }
  const params = await searchParams;
  const weeks = reportWeeks(params.weeks);
  const funnelDays = reportFunnelDays(params.funnelDays);
  const end = reportEnd(params.to);
  const response = await adminApi<KpiReport>("GET", `/admin/analytics/kpis?weeks=${weeks}&funnelDays=${funnelDays}${end ? `&to=${end}` : ""}`);
  if (response.status !== 200) {
    return <Notice text={t("kpis.load_failed")} />;
  }
  const report = response.body;
  return (
    <main className="mx-auto flex max-w-5xl flex-col gap-8 px-6 py-10">
      <div className="flex flex-col gap-2">
        <h1 className="text-2xl font-semibold">{t("kpis.title")}</h1>
        <p className="text-sm text-text-secondary">{t("kpis.explain")}</p>
      </div>
      <form method="get" className="flex flex-wrap items-end gap-3">
        <label className="flex flex-col gap-1 text-sm text-text-secondary">
          {t("kpis.weeks")}
          <input name="weeks" type="number" min={1} max={maxWeeks} defaultValue={weeks} className="w-24 rounded-md bg-surface px-3 py-1 text-text-primary" />
        </label>
        <label className="flex flex-col gap-1 text-sm text-text-secondary">
          {t("kpis.funnel_days")}
          <input name="funnelDays" type="number" min={1} max={maxFunnelDays} defaultValue={funnelDays} className="w-24 rounded-md bg-surface px-3 py-1 text-text-primary" />
        </label>
        <label className="flex flex-col gap-1 text-sm text-text-secondary">
          {t("kpis.to")}
          <input name="to" type="date" defaultValue={end ?? ""} className="rounded-md bg-surface px-3 py-1 text-text-primary" />
        </label>
        <button type="submit" className="rounded-md bg-primary px-4 py-2 text-on-primary">
          {t("kpis.show")}
        </button>
        <span className="text-sm text-text-secondary">
          {report.from} – {report.to} ({t(end ? "kpis.end_excluded" : "kpis.to_excluded")})
        </span>
      </form>
      {report.aggregateDays.length > 0 && <p className="text-sm text-text-secondary">{t("kpis.aggregate_explain")}</p>}
      <Cards t={t} report={report} />
      <Cohorts t={t} title={t("kpis.weekly_cohorts")} cohorts={report.weeklyCohorts} />
      <Funnels t={t} report={report} />
      <Matches t={t} report={report} />
      <ActiveAccounts t={t} report={report} />
      <Events t={t} report={report} />
      <Revenue t={t} report={report} />
      <Cohorts t={t} title={t("kpis.daily_cohorts")} cohorts={report.dailyCohorts} />
      <a
        href={`data:text/csv;charset=utf-8,${encodeURIComponent(kpisCsv(report))}`}
        download={kpisCsvFileName(report)}
        className="self-start rounded-md bg-surface px-3 py-1 text-text-secondary"
      >
        {t("analytics.export_csv")}
      </a>
    </main>
  );
}

function Cards({ t, report }: { t: Translate; report: KpiReport }) {
  const lastDay = matchRows(report.matches).at(-1);
  const lastActive = report.activeAccounts.at(-1);
  const lastCohort = report.dailyCohorts.at(-1);
  return (
    <section className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <Card
        title={t("kpis.card.matches")}
        value={lastDay ? t.number(lastDay.total) : "–"}
        detail={lastDay ? `${lastDay.day} · ${Object.entries(lastDay.perMode).map(([mode, completed]) => `${mode} ${t.number(completed)}`).join(" · ")}` : ""}
      />
      <Card title={t("kpis.card.active")} value={lastActive ? t.number(lastActive.accounts) : "–"} detail={lastActive?.day ?? ""} />
      <Card
        title={t("kpis.card.per_active")}
        value={perAccount(t, lastActive, totalMatches)}
        detail={lastActive ? `${lastActive.day} · ${matchModes(report.matches).map((mode) => `${mode} ${perAccount(t, lastActive, mode)}`).join(" · ")}` : ""}
      />
      <Card title={t("kpis.card.installs")} value={lastCohort ? t.number(lastCohort.size) : "–"} detail={lastCohort?.start ?? ""} />
      <RetentionCard t={t} title={t("kpis.card.d1")} retention={latestRetention(report.dailyCohorts, "d1")} />
      <RetentionCard t={t} title={t("kpis.card.d7")} retention={latestRetention(report.dailyCohorts, "d7")} />
      <Card title={t("kpis.card.revenue")} value={perCurrency(t, revenueOn(report.revenue, lastActive?.day), (entry) => entry.amountMicros)} detail={lastActive?.day ?? ""} />
      <Card title={t("kpis.card.arpdau")} value={perCurrency(t, revenueOn(report.revenue, lastActive?.day), (entry) => entry.arpdauMicros)} detail={lastActive?.day ?? ""} />
    </section>
  );
}

function RetentionCard({ t, title, retention }: { t: Translate; title: string; retention: Retention | null }) {
  if (!retention) {
    return <Card title={title} value="–" detail={t("kpis.pending")} />;
  }
  return <Card title={title} value={share(t, retention.percent)} detail={`${retention.cohort.start} · ${t.number(retention.retained)} / ${t.number(retention.cohort.size)}`} />;
}

function Card({ title, value, detail }: { title: string; value: string; detail: string }) {
  return (
    <div className="flex flex-col gap-1 rounded-md bg-surface px-4 py-3">
      <span className="text-sm text-text-secondary">{title}</span>
      <span className="text-2xl font-semibold">{value}</span>
      <span className="text-xs text-text-muted">{detail}</span>
    </div>
  );
}

function Cohorts({ t, title, cohorts }: { t: Translate; title: string; cohorts: Cohort[] }) {
  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-lg font-semibold">{title}</h2>
      <table className="w-full text-left text-sm">
        <thead className="text-text-muted">
          <tr>
            <th className="py-2">{t("kpis.cohort_start")}</th>
            <th className="py-2">{t("kpis.cohort_size")}</th>
            <th className="py-2">D1</th>
            <th className="py-2">D7</th>
          </tr>
        </thead>
        <tbody>
          {cohorts.map((cohort) => (
            <tr key={cohort.start}>
              <td className="py-1 font-mono">{cohort.start}</td>
              <td className="py-1">{t.number(cohort.size)}</td>
              <td className="py-1">{retained(t, cohort.d1, cohort.size)}</td>
              <td className="py-1">{retained(t, cohort.d7, cohort.size)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

function Funnels({ t, report }: { t: Translate; report: KpiReport }) {
  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-lg font-semibold">{t("kpis.funnel")}</h2>
      <p className="text-sm text-text-secondary">{t("kpis.funnel_explain")}</p>
      <p className="text-sm text-text-secondary">
        {t("kpis.funnel_days")}: {t.number(report.funnelDays)}
      </p>
      <table className="w-full text-left text-sm">
        <thead className="text-text-muted">
          <tr>
            <th className="py-2">{t("kpis.cohort_start")}</th>
            <th className="py-2">{t("kpis.funnel.install")}</th>
            <th className="py-2">{t("kpis.funnel.login")}</th>
            <th className="py-2">{t("kpis.funnel.first_match")}</th>
            <th className="py-2">{t("kpis.funnel.purchase")}</th>
            <th className="py-2">{t("kpis.funnel.state")}</th>
          </tr>
        </thead>
        <tbody>
          {report.weeklyFunnels.map((funnel) => (
            <FunnelRow key={funnel.start} t={t} funnel={funnel} />
          ))}
        </tbody>
      </table>
    </section>
  );
}

function FunnelRow({ t, funnel }: { t: Translate; funnel: Funnel }) {
  return (
    <tr>
      <td className="py-1 font-mono">{funnel.start}</td>
      {funnelSteps(funnel).map(({ step, accounts, percent }) => (
        <td key={step} className="py-1">
          {step === "install" ? t.number(accounts) : `${t.number(accounts)} (${share(t, percent)})`}
        </td>
      ))}
      <td className="py-1">{funnel.final ? t("kpis.funnel.final") : t("kpis.funnel.in_progress")}</td>
    </tr>
  );
}

function Matches({ t, report }: { t: Translate; report: KpiReport }) {
  const modes = matchModes(report.matches);
  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-lg font-semibold">{t("kpis.matches")}</h2>
      <table className="w-full text-left text-sm">
        <thead className="text-text-muted">
          <tr>
            <th className="py-2">{t("analytics.day")}</th>
            {modes.map((mode) => (
              <th key={mode} className="py-2">
                {mode}
              </th>
            ))}
            <th className="py-2">{t("kpis.total")}</th>
          </tr>
        </thead>
        <tbody>
          {matchRows(report.matches).map((row) => (
            <tr key={row.day}>
              <td className="py-1 font-mono">{row.day}</td>
              {modes.map((mode) => (
                <td key={mode} className="py-1">
                  {t.number(row.perMode[mode] ?? 0)}
                </td>
              ))}
              <td className="py-1">{t.number(row.total)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

function ActiveAccounts({ t, report }: { t: Translate; report: KpiReport }) {
  const modes = matchModes(report.matches);
  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-lg font-semibold">{t("kpis.active")}</h2>
      <p className="text-sm text-text-secondary">{t("kpis.active_explain")}</p>
      <table className="w-full text-left text-sm">
        <thead className="text-text-muted">
          <tr>
            <th className="py-2">{t("analytics.day")}</th>
            <th className="py-2">{t("kpis.active_accounts")}</th>
            {modes.map((mode) => (
              <th key={mode} className="py-2">
                {mode}
              </th>
            ))}
            <th className="py-2">{t("kpis.total")}</th>
          </tr>
        </thead>
        <tbody>
          {report.activeAccounts.map((active) => (
            <tr key={active.day}>
              <td className="py-1 font-mono">
                <Day t={t} report={report} day={active.day} />
              </td>
              <td className="py-1">{t.number(active.accounts)}</td>
              {modes.map((mode) => (
                <td key={mode} className="py-1">
                  {perAccount(t, active, mode)}
                </td>
              ))}
              <td className="py-1">{perAccount(t, active, totalMatches)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

function Day({ t, report, day }: { t: Translate; report: KpiReport; day: string }) {
  return (
    <>
      {day}
      {isAggregateDay(report, day) && <span className="ml-2 font-sans text-xs text-text-muted">{t("kpis.aggregate_day")}</span>}
    </>
  );
}

function Events({ t, report }: { t: Translate; report: KpiReport }) {
  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-lg font-semibold">{t("kpis.events")}</h2>
      <p className="text-sm text-text-secondary">{t("kpis.events_explain")}</p>
      <table className="w-full text-left text-sm">
        <thead className="text-text-muted">
          <tr>
            <th className="py-2">{t("analytics.day")}</th>
            <th className="py-2">{t("kpis.event_name")}</th>
            <th className="py-2">{t("kpis.event_count")}</th>
          </tr>
        </thead>
        <tbody>
          {report.events.map((event) => (
            <tr key={`${event.day}-${event.name}`}>
              <td className="py-1 font-mono">
                <Day t={t} report={report} day={event.day} />
              </td>
              <td className="py-1 font-mono">{event.name}</td>
              <td className="py-1">{t.number(event.events)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

function Revenue({ t, report }: { t: Translate; report: KpiReport }) {
  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-lg font-semibold">{t("kpis.revenue")}</h2>
      <p className="text-sm text-text-secondary">{t("kpis.revenue_explain")}</p>
      <table className="w-full text-left text-sm">
        <thead className="text-text-muted">
          <tr>
            <th className="py-2">{t("analytics.day")}</th>
            <th className="py-2">{t("kpis.revenue.currency")}</th>
            <th className="py-2">{t("kpis.revenue.purchases")}</th>
            <th className="py-2">{t("kpis.revenue.amount")}</th>
            <th className="py-2">ARPDAU</th>
          </tr>
        </thead>
        <tbody>
          {report.revenue.map((entry) => (
            <tr key={`${entry.day}-${entry.currency}`}>
              <td className="py-1 font-mono">{entry.day}</td>
              <td className="py-1 font-mono">{entry.currency}</td>
              <td className="py-1">{t.number(entry.purchases)}</td>
              <td className="py-1">{money(t, entry.amountMicros)}</td>
              <td className="py-1">{money(t, entry.arpdauMicros)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

function perCurrency(t: Translate, revenue: RevenueDay[], micros: (entry: RevenueDay) => number | null): string {
  if (revenue.length === 0) {
    return "–";
  }
  return revenue.map((entry) => `${money(t, micros(entry))} ${entry.currency}`).join(" · ");
}

function money(t: Translate, micros: number | null): string {
  return micros === null ? "–" : t.number(fromMicros(micros));
}

function perAccount(t: Translate, active: ActiveDay | undefined, mode: string): string {
  const value = active?.matchesPerAccount[mode];
  return value === undefined ? "–" : t.number(value);
}

function retained(t: Translate, count: number | null, size: number): string {
  if (count === null) {
    return t("kpis.pending");
  }
  return `${share(t, retentionPercent(count, size))} (${t.number(count)})`;
}

function share(t: Translate, percent: number | null): string {
  return percent === null ? "–" : `${t.number(percent)}%`;
}

function Notice({ text }: { text: string }) {
  return (
    <main className="mx-auto max-w-3xl px-6 py-24">
      <p className="text-text-secondary">{text}</p>
    </main>
  );
}
