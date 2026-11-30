"use server";

import { adminApi } from "@/admin/api";
import { rulesOf, type FlagRules } from "@/config/flags";
import { publishedValues, type KeyedConfig, type KeyValues } from "@/config/keys";
import type { ConfigResult } from "@/config/result";

const path = "/admin/config/liveops";

export async function rollbackLiveops(version: number, reason: string): Promise<ConfigResult> {
  const reply = await adminApi<{ config_version: number }>("POST", `${path}/rollback`, { version, reason });
  if (reply.status !== 200) {
    return { ok: false, error: reply.body.error ?? String(reply.status), detail: reply.body.detail ?? "" };
  }
  return { ok: true, version: reply.body.config_version };
}

async function publishSnapshot(merge: (current: KeyedConfig) => Record<string, unknown>, reason: string): Promise<ConfigResult> {
  const current = await adminApi<KeyedConfig>("GET", path);
  if (current.status !== 200) {
    return { ok: false, error: current.body.error ?? String(current.status), detail: current.body.detail ?? "" };
  }
  const reply = await adminApi<{ config_version: number }>("PUT", path, { values: merge(current.body), reason });
  if (reply.status !== 200) {
    return { ok: false, error: reply.body.error ?? String(reply.status), detail: reply.body.detail ?? "" };
  }
  return { ok: true, version: reply.body.config_version };
}

export async function publishLiveops(values: KeyValues, reason: string): Promise<ConfigResult> {
  return publishSnapshot((current) => ({ ...rulesOf(current.flags ?? []), ...values }), reason);
}

export async function publishLiveopsFlags(rules: FlagRules, reason: string): Promise<ConfigResult> {
  return publishSnapshot((current) => ({ ...publishedValues(current.keys, {}), ...rules }), reason);
}
