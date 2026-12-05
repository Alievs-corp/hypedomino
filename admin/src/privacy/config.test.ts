import assert from "node:assert/strict";
import { test } from "node:test";
import { badFields, clearsPolicyVersion, configFromFields, fieldsFromConfig, maxEditorialVersions, maxLinkLength, parseAges, parseVersionList, validLink } from "./config.ts";

test("an empty field leaves its key out of the snapshot", () => {
  const fields = fieldsFromConfig({ PrivacyPolicyVersion: "2026-11-01", ConsentRecordRetentionYears: 5 });
  assert.deepEqual(fields, { PrivacyPolicyVersion: "2026-11-01", TermsVersion: "", PrivacyPolicyUrl: "", TermsOfUseUrl: "", ConsentRecordRetentionYears: "5", MinAccountAgeByCountry: "", PrivacyPolicyEditorialOf: "" });
  assert.deepEqual(configFromFields(fields), { PrivacyPolicyVersion: "2026-11-01", ConsentRecordRetentionYears: 5 });
  assert.deepEqual(configFromFields(fieldsFromConfig(null)), {});
});

test("versions follow the server format", () => {
  const valid = ["v", "2026-11-01", "v2.1_rc", "abcdefghijklmnopqrstuvwxyz012345"];
  for (const version of valid) {
    assert.deepEqual(badFields({ ...fieldsFromConfig(null), PrivacyPolicyVersion: version, TermsVersion: version }), [], version);
  }
  const invalid = ["two words", "-leading", ".leading", "abcdefghijklmnopqrstuvwxyz0123456", "v/2", "versión"];
  for (const version of invalid) {
    assert.deepEqual(badFields({ ...fieldsFromConfig(null), PrivacyPolicyVersion: version, TermsVersion: version }), ["PrivacyPolicyVersion", "TermsVersion"], version);
  }
});

test("legal links are https URLs with a host, like on the server", () => {
  const longest = "https://a.example/" + "x".repeat(maxLinkLength - 18);
  for (const link of ["https://hypedomino.example/privacy", "https://hypedomino.example/terms?lang=az#top", longest]) {
    assert.equal(validLink(link), true, link);
    assert.deepEqual(badFields({ ...fieldsFromConfig(null), PrivacyPolicyUrl: link, TermsOfUseUrl: link }), [], link);
  }
  const invalid = [
    "http://hypedomino.example/privacy",
    "hypedomino.example/privacy",
    "https://user:pass@hypedomino.example/privacy",
    "https://hypedomino.example/a b",
    "javascript:alert(1)",
    longest + "x",
  ];
  for (const link of invalid) {
    assert.deepEqual(badFields({ ...fieldsFromConfig(null), PrivacyPolicyUrl: link, TermsOfUseUrl: link }), ["PrivacyPolicyUrl", "TermsOfUseUrl"], link);
  }
  const fields = { ...fieldsFromConfig(null), PrivacyPolicyUrl: "https://hypedomino.example/privacy" };
  assert.deepEqual(configFromFields(fields), { PrivacyPolicyUrl: "https://hypedomino.example/privacy" });
  assert.deepEqual(fieldsFromConfig(configFromFields(fields)), fields);
});

test("the consent record retention is a whole number of years from 1 to 10", () => {
  for (const years of ["1", "3", "10"]) {
    assert.deepEqual(badFields({ ...fieldsFromConfig(null), ConsentRecordRetentionYears: years }), [], years);
  }
  for (const years of ["0", "11", "2.5", "-1", "three"]) {
    assert.deepEqual(badFields({ ...fieldsFromConfig(null), ConsentRecordRetentionYears: years }), ["ConsentRecordRetentionYears"], years);
  }
});

test("minimum account ages map a country code or default to 0 to 21 years, like on the server", () => {
  const published = { MinAccountAgeByCountry: { default: 13, DE: 16, XK: 0 } };
  const fields = fieldsFromConfig(published);
  assert.equal(fields.MinAccountAgeByCountry, '{"default":13,"DE":16,"XK":0}');
  assert.deepEqual(configFromFields(fields), published);
  assert.deepEqual(parseAges("{}"), {});
  for (const text of ['{"AZ":21}', '{"default":0}', ' {"TR": 13} ']) {
    assert.deepEqual(badFields({ ...fieldsFromConfig(null), MinAccountAgeByCountry: text }), [], text);
  }
  for (const text of ["13", "null", "[]", '{"de":16}', '{"DEU":16}', '{"Default":13}', '{"DE":22}', '{"DE":-1}', '{"DE":15.5}', '{"DE":"16"}', "{"]) {
    assert.deepEqual(badFields({ ...fieldsFromConfig(null), MinAccountAgeByCountry: text }), ["MinAccountAgeByCountry"], text);
  }
  assert.deepEqual(configFromFields({ ...fieldsFromConfig(null), MinAccountAgeByCountry: "" }), {});
});

test("only clearing a published privacy policy version stops consent recording", () => {
  const published = { PrivacyPolicyVersion: "2026-11-01", TermsVersion: "2026-10-01" };
  assert.equal(clearsPolicyVersion(published, { TermsVersion: "2026-10-01" }), true);
  assert.equal(clearsPolicyVersion(published, { PrivacyPolicyVersion: "2026-12-01" }), false);
  assert.equal(clearsPolicyVersion({ TermsVersion: "2026-10-01" }, {}), false);
  assert.equal(clearsPolicyVersion(null, {}), false);
});

test("the editorial versions are a comma separated list of versions", () => {
  const config = { PrivacyPolicyVersion: "2026-12-01", PrivacyPolicyEditorialOf: ["2026-11-01", "2026-11-15"] };
  const fields = fieldsFromConfig(config);
  assert.equal(fields.PrivacyPolicyEditorialOf, "2026-11-01, 2026-11-15");
  assert.deepEqual(configFromFields(fields), config);
  assert.deepEqual(fieldsFromConfig({ PrivacyPolicyEditorialOf: [] }).PrivacyPolicyEditorialOf, "");
  assert.deepEqual(parseVersionList("v1,v2"), ["v1", "v2"]);
  assert.deepEqual(parseVersionList(Array(maxEditorialVersions).fill("v").join(",")), Array(maxEditorialVersions).fill("v"));
  for (const text of ["v1,,v2", "v1, two words", ",v1", Array(maxEditorialVersions + 1).fill("v").join(",")]) {
    assert.equal(parseVersionList(text), null, text);
    assert.deepEqual(badFields({ ...fieldsFromConfig(null), PrivacyPolicyEditorialOf: text }), ["PrivacyPolicyEditorialOf"], text);
  }
});
