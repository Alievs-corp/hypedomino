"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { changedFlags, draftOf, flagPlatforms, invalidFlags, rulesOf, type ConfigFlag, type FlagDraft, type FlagRules } from "@/config/flags";
import type { ConfigResult } from "@/config/result";
import { useTranslator } from "@/i18n/client";

const fieldClass = "w-24 rounded-md bg-surface px-3 py-1 text-text-primary";

export function FlagEditor({ flags, canPublish, publish }: { flags: ConfigFlag[]; canPublish: boolean; publish: (rules: FlagRules, reason: string) => Promise<ConfigResult> }) {
  const t = useTranslator();
  const router = useRouter();
  const [drafts, setDrafts] = useState<Record<string, FlagDraft>>({});
  const [reason, setReason] = useState("");
  const [result, setResult] = useState<ConfigResult | null>(null);
  const [pending, startTransition] = useTransition();
  const invalid = invalidFlags(flags, drafts);
  const changed = changedFlags(flags, drafts);

  function draft(flag: ConfigFlag): FlagDraft {
    return drafts[flag.key] ?? draftOf(flag);
  }

  function edit(flag: ConfigFlag, change: Partial<FlagDraft>) {
    setDrafts((current) => ({ ...current, [flag.key]: { ...(current[flag.key] ?? draftOf(flag)), set: true, ...change } }));
  }

  function togglePlatform(flag: ConfigFlag, platform: string) {
    const platforms = draft(flag).platforms;
    edit(flag, { platforms: platforms.includes(platform) ? platforms.filter((known) => known !== platform) : [...platforms, platform] });
  }

  function publishChanges() {
    startTransition(async () => {
      const outcome = await publish(rulesOf(flags, drafts), reason);
      setResult(outcome);
      if (outcome.ok) {
        setDrafts({});
        router.refresh();
      }
    });
  }

  return (
    <section className="flex flex-col gap-4">
      <h2 className="text-lg font-semibold">{t("flags.title")}</h2>
      <p className="text-sm text-text-secondary">{t("flags.intro")}</p>
      <table className="text-sm">
        <thead className="text-left text-text-muted">
          <tr>
            <th className="py-2 pr-4">{t("config.key")}</th>
            <th className="py-2 pr-4">{t("config.value")}</th>
            <th className="py-2 pr-4">{t("flags.platforms")}</th>
            <th className="py-2 pr-4">{t("flags.min_app_version")}</th>
            <th className="py-2 pr-4">{t("flags.max_app_version")}</th>
            <th className="py-2 pr-4">{t("config.default")}</th>
          </tr>
        </thead>
        <tbody>
          {flags.map((flag) => {
            const current = draft(flag);
            return (
              <tr key={flag.key} className="border-t border-surface">
                <td className="py-2 pr-4 font-mono">{flag.key}</td>
                <td className="py-2 pr-4">
                  <select
                    aria-label={flag.key}
                    disabled={!canPublish}
                    value={String(current.set ? current.value : flag.default)}
                    onChange={(event) => edit(flag, { value: event.target.value === "true" })}
                    className="rounded-md bg-surface px-3 py-1 text-text-primary"
                  >
                    <option value="true">{t("flags.on")}</option>
                    <option value="false">{t("flags.off")}</option>
                  </select>
                </td>
                <td className="py-2 pr-4">
                  {flagPlatforms.map((platform) => (
                    <label key={platform} className="mr-3 inline-flex items-center gap-1">
                      <input type="checkbox" disabled={!canPublish || !current.set} checked={current.set && current.platforms.includes(platform)} onChange={() => togglePlatform(flag, platform)} />
                      {platform}
                    </label>
                  ))}
                </td>
                <td className="py-2 pr-4">
                  <input
                    aria-label={`${flag.key} ${t("flags.min_app_version")}`}
                    aria-invalid={invalid.includes(flag.key)}
                    readOnly={!canPublish || !current.set}
                    value={current.set ? current.minAppVersion : ""}
                    onChange={(event) => edit(flag, { minAppVersion: event.target.value.trim() })}
                    className={fieldClass}
                  />
                </td>
                <td className="py-2 pr-4">
                  <input
                    aria-label={`${flag.key} ${t("flags.max_app_version")}`}
                    aria-invalid={invalid.includes(flag.key)}
                    readOnly={!canPublish || !current.set}
                    value={current.set ? current.maxAppVersion : ""}
                    onChange={(event) => edit(flag, { maxAppVersion: event.target.value.trim() })}
                    className={fieldClass}
                  />
                </td>
                <td className="py-2 pr-4 text-text-secondary">
                  {flag.default ? t("flags.on") : t("flags.off")}{" "}
                  {canPublish && current.set && (
                    <button type="button" onClick={() => setDrafts((all) => ({ ...all, [flag.key]: { ...current, set: false } }))} className="ml-2 underline">
                      {t("flags.use_default")}
                    </button>
                  )}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
      {invalid.length > 0 && (
        <p role="alert" className="text-sm text-danger-text">
          {t("flags.invalid_version")}: {invalid.join(", ")}
        </p>
      )}
      {canPublish && (
        <section className="flex flex-col gap-3">
          <label className="flex flex-col gap-1 text-sm text-text-secondary">
            {t("config.reason")}
            <input value={reason} onChange={(event) => setReason(event.target.value)} className="rounded-md bg-surface px-3 py-1 text-text-primary" />
          </label>
          <button
            type="button"
            disabled={pending || changed.length === 0 || invalid.length > 0}
            onClick={publishChanges}
            className="self-start rounded-md bg-primary px-4 py-2 text-on-primary disabled:opacity-40"
          >
            {t("config.publish")}
          </button>
          {result && (
            <p role="status" className="text-sm text-text-secondary">
              {result.ok ? `${t("config.published")}: ${result.version}` : `${t("config.refused")}: ${result.error} ${result.detail}`}
            </p>
          )}
        </section>
      )}
    </section>
  );
}
