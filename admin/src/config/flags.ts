export const flagPlatforms = ["android", "ios"] as const;

export type FlagRule = { value: boolean; platforms?: string[]; minAppVersion?: string; maxAppVersion?: string };

export type FlagRules = Readonly<Record<string, FlagRule>>;

export type ConfigFlag = {
  key: string;
  type: string;
  default: boolean;
  value: boolean;
  set: boolean;
  platforms: string[];
  minAppVersion: string;
  maxAppVersion: string;
};

export type FlagDraft = { set: boolean; value: boolean; platforms: string[]; minAppVersion: string; maxAppVersion: string };

export type FlagChange = { key: string; before: string; after: string };

const appVersion = /^\d+\.\d+\.\d+$/;

export function draftOf(flag: ConfigFlag): FlagDraft {
  return { set: flag.set, value: flag.value, platforms: [...flag.platforms], minAppVersion: flag.minAppVersion, maxAppVersion: flag.maxAppVersion };
}

export function ruleOf(draft: FlagDraft): FlagRule {
  const rule: FlagRule = { value: draft.value };
  if (draft.platforms.length > 0) {
    rule.platforms = flagPlatforms.filter((platform) => draft.platforms.includes(platform));
  }
  if (draft.minAppVersion !== "") {
    rule.minAppVersion = draft.minAppVersion;
  }
  if (draft.maxAppVersion !== "") {
    rule.maxAppVersion = draft.maxAppVersion;
  }
  return rule;
}

function versionParts(version: string): number[] {
  return version.split(".").map(Number);
}

function versionBelow(lower: string, upper: string): boolean {
  const [a, b] = [versionParts(lower), versionParts(upper)];
  for (let part = 0; part < 3; part++) {
    if (a[part] !== b[part]) {
      return a[part] < b[part];
    }
  }
  return false;
}

export function draftValid(draft: FlagDraft): boolean {
  if (!draft.set) {
    return true;
  }
  const bounds = [draft.minAppVersion, draft.maxAppVersion].filter((version) => version !== "");
  if (!bounds.every((version) => appVersion.test(version))) {
    return false;
  }
  return draft.minAppVersion === "" || draft.maxAppVersion === "" || !versionBelow(draft.maxAppVersion, draft.minAppVersion);
}

export function invalidFlags(flags: readonly ConfigFlag[], drafts: Readonly<Record<string, FlagDraft>>): string[] {
  return flags.filter((flag) => !draftValid(drafts[flag.key] ?? draftOf(flag))).map((flag) => flag.key);
}

function sameDraft(a: FlagDraft, b: FlagDraft): boolean {
  if (a.set !== b.set) {
    return false;
  }
  return !a.set || JSON.stringify(ruleOf(a)) === JSON.stringify(ruleOf(b));
}

export function changedFlags(flags: readonly ConfigFlag[], drafts: Readonly<Record<string, FlagDraft>>): string[] {
  return flags.filter((flag) => drafts[flag.key] !== undefined && !sameDraft(drafts[flag.key], draftOf(flag))).map((flag) => flag.key);
}

export function rulesOf(flags: readonly ConfigFlag[], drafts: Readonly<Record<string, FlagDraft>> = {}): FlagRules {
  const rules: Record<string, FlagRule> = {};
  for (const flag of flags) {
    const draft = drafts[flag.key] ?? draftOf(flag);
    if (draft.set) {
      rules[flag.key] = ruleOf(draft);
    }
  }
  return rules;
}

export function ruleText(rule: FlagRule | undefined, fallback: boolean): string {
  if (rule === undefined) {
    return String(fallback);
  }
  const audience = [...(rule.platforms ?? [])];
  if (rule.minAppVersion) {
    audience.push(`≥ ${rule.minAppVersion}`);
  }
  if (rule.maxAppVersion) {
    audience.push(`≤ ${rule.maxAppVersion}`);
  }
  return audience.length === 0 ? String(rule.value) : `${rule.value} (${audience.join(", ")})`;
}

export function flagChanges(flags: readonly ConfigFlag[], older: FlagRules, newer: FlagRules): FlagChange[] {
  return flags
    .map((flag) => ({ key: flag.key, before: ruleText(older[flag.key], flag.default), after: ruleText(newer[flag.key], flag.default) }))
    .filter((change) => change.before !== change.after);
}
