import assert from "node:assert/strict";
import { test } from "node:test";
import { changedFlags, draftOf, flagChanges, invalidFlags, rulesOf, ruleText, type ConfigFlag } from "./flags.ts";

const shop: ConfigFlag = { key: "shop.enabled", type: "boolean", default: true, value: false, set: true, platforms: ["ios"], minAppVersion: "", maxAppVersion: "1.4.0" };
const ranked: ConfigFlag = { key: "ranked.enabled", type: "boolean", default: true, value: true, set: false, platforms: [], minAppVersion: "", maxAppVersion: "" };
const flags = [shop, ranked];

test("the published flags are kept as rules and defaults are left out", () => {
  assert.deepEqual(rulesOf(flags), { "shop.enabled": { value: false, platforms: ["ios"], maxAppVersion: "1.4.0" } });
});

test("a draft turns a flag off for an audience or drops its entry back to the default", () => {
  const drafts = {
    "ranked.enabled": { ...draftOf(ranked), set: true, value: false, platforms: ["ios", "android"], minAppVersion: "1.2.0" },
    "shop.enabled": { ...draftOf(shop), set: false },
  };
  assert.deepEqual(rulesOf(flags, drafts), { "ranked.enabled": { value: false, platforms: ["android", "ios"], minAppVersion: "1.2.0" } });
  assert.deepEqual(changedFlags(flags, drafts), ["shop.enabled", "ranked.enabled"]);
});

test("an untouched or unchanged draft is not a change", () => {
  assert.deepEqual(changedFlags(flags, {}), []);
  assert.deepEqual(changedFlags(flags, { "shop.enabled": draftOf(shop), "ranked.enabled": { ...draftOf(ranked), value: false } }), []);
});

test("app version bounds must be numeric and the upper one not below the lower one", () => {
  const draft = { ...draftOf(ranked), set: true };
  assert.deepEqual(invalidFlags(flags, { "ranked.enabled": { ...draft, minAppVersion: "1.2" } }), ["ranked.enabled"]);
  assert.deepEqual(invalidFlags(flags, { "ranked.enabled": { ...draft, minAppVersion: "1.10.0", maxAppVersion: "1.9.9" } }), ["ranked.enabled"]);
  assert.deepEqual(invalidFlags(flags, { "ranked.enabled": { ...draft, minAppVersion: "1.9.9", maxAppVersion: "1.10.0" } }), []);
  assert.deepEqual(invalidFlags(flags, { "ranked.enabled": { ...draftOf(ranked), minAppVersion: "beta" } }), []);
});

test("the history names each flag a version changed with its audience", () => {
  assert.equal(ruleText(undefined, true), "true");
  assert.equal(ruleText({ value: false, platforms: ["ios"], minAppVersion: "1.0.0", maxAppVersion: "1.4.0" }, true), "false (ios, ≥ 1.0.0, ≤ 1.4.0)");
  assert.deepEqual(flagChanges(flags, {}, { "shop.enabled": { value: false } }), [{ key: "shop.enabled", before: "true", after: "false" }]);
  assert.deepEqual(flagChanges(flags, { "shop.enabled": { value: false } }, { "shop.enabled": { value: false } }), []);
});
