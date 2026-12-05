export const versionFields = ["PrivacyPolicyVersion", "TermsVersion"] as const;
export const linkFields = ["PrivacyPolicyUrl", "TermsOfUseUrl"] as const;
export const retentionField = "ConsentRecordRetentionYears";
export const maxRetentionYears = 10;
export const maxLinkLength = 512;
export const agesField = "MinAccountAgeByCountry";
export const defaultAgeCountry = "default";
export const maxMinAccountAge = 21;
export const editorialField = "PrivacyPolicyEditorialOf";
export const maxEditorialVersions = 32;

type VersionField = (typeof versionFields)[number];
type LinkField = (typeof linkFields)[number];

export type PrivacyConfig = Partial<Record<VersionField | LinkField, string> & Record<typeof retentionField, number> & Record<typeof agesField, Record<string, number>> & Record<typeof editorialField, string[]>>;
export type PrivacyFields = Record<VersionField | LinkField | typeof retentionField | typeof agesField | typeof editorialField, string>;

const versionPattern = /^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$/;
const countryPattern = /^[A-Z]{2}$/;
const wholeNumber = /^\d+$/;
const blank = /[\s\p{Cc}]/u;

export function validLink(text: string): boolean {
  if (text === "" || text.length > maxLinkLength || blank.test(text)) {
    return false;
  }
  try {
    const parsed = new URL(text);
    return parsed.protocol === "https:" && parsed.hostname !== "" && parsed.username === "" && parsed.password === "";
  } catch {
    return false;
  }
}

export function parseAges(text: string): Record<string, number> | null {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch {
    return null;
  }
  if (parsed === null || typeof parsed !== "object" || Array.isArray(parsed)) {
    return null;
  }
  const entries = Object.entries(parsed);
  const valid = entries.every(
    ([country, age]) => (country === defaultAgeCountry || countryPattern.test(country)) && typeof age === "number" && Number.isInteger(age) && age >= 0 && age <= maxMinAccountAge,
  );
  return valid ? Object.fromEntries(entries) : null;
}

export function parseVersionList(text: string): string[] | null {
  const list = text.split(",").map((entry) => entry.trim());
  return list.length <= maxEditorialVersions && list.every((entry) => versionPattern.test(entry)) ? list : null;
}

export function fieldsFromConfig(config: PrivacyConfig | null): PrivacyFields {
  const retention = config?.[retentionField];
  const ages = config?.[agesField];
  return {
    PrivacyPolicyVersion: config?.PrivacyPolicyVersion ?? "",
    TermsVersion: config?.TermsVersion ?? "",
    PrivacyPolicyUrl: config?.PrivacyPolicyUrl ?? "",
    TermsOfUseUrl: config?.TermsOfUseUrl ?? "",
    [retentionField]: retention === undefined ? "" : String(retention),
    [agesField]: ages === undefined ? "" : JSON.stringify(ages),
    [editorialField]: config?.[editorialField]?.join(", ") ?? "",
  };
}

export function badFields(fields: PrivacyFields): string[] {
  const bad: string[] = versionFields.filter((name) => fields[name] !== "" && !versionPattern.test(fields[name]));
  bad.push(...linkFields.filter((name) => fields[name] !== "" && !validLink(fields[name])));
  const retention = fields[retentionField];
  if (retention !== "" && !(wholeNumber.test(retention) && Number(retention) >= 1 && Number(retention) <= maxRetentionYears)) {
    bad.push(retentionField);
  }
  if (fields[agesField] !== "" && parseAges(fields[agesField]) === null) {
    bad.push(agesField);
  }
  if (fields[editorialField] !== "" && parseVersionList(fields[editorialField]) === null) {
    bad.push(editorialField);
  }
  return bad;
}

export function configFromFields(fields: PrivacyFields): PrivacyConfig {
  const config: PrivacyConfig = {};
  for (const name of [...versionFields, ...linkFields]) {
    if (fields[name] !== "") {
      config[name] = fields[name];
    }
  }
  if (fields[retentionField] !== "") {
    config[retentionField] = Number(fields[retentionField]);
  }
  const ages = fields[agesField] === "" ? null : parseAges(fields[agesField]);
  if (ages !== null) {
    config[agesField] = ages;
  }
  const editorial = fields[editorialField] === "" ? null : parseVersionList(fields[editorialField]);
  if (editorial !== null) {
    config[editorialField] = editorial;
  }
  return config;
}

export function clearsPolicyVersion(published: PrivacyConfig | null, next: PrivacyConfig): boolean {
  return published?.PrivacyPolicyVersion !== undefined && next.PrivacyPolicyVersion === undefined;
}
