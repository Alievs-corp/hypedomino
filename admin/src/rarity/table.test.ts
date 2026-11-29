import assert from "node:assert/strict";
import { test } from "node:test";
import { badFields, fieldsFromTable, tableFromFields, type RarityTable } from "./table.ts";

const table: RarityTable = {
  diamondMinSize: 72,
  flowPeriodMs: 2400,
  tiers: {
    rare: { ordinal: 2, nameKey: "rarity.rare.name", fill: "#5C78FF", on: "#0B0605", text: "#A3B3FF", pips: 2, glow: "soft", flow: false, active: false },
    common: { ordinal: 1, nameKey: "rarity.common.name", fill: "#A3A6BF", on: "#0B0605", text: "#C9CBDB", pips: 1, glow: "none", flow: false },
  },
};

test("tiers are listed by ordinal and a tier without a flag is active", () => {
  const fields = fieldsFromTable(table);
  assert.deepEqual(
    fields.tiers.map((tier) => [tier.id, tier.active]),
    [
      ["common", true],
      ["rare", false],
    ],
  );
  assert.equal(fields.diamondMinSize, "72");
  assert.deepEqual(badFields(fields), []);
});

test("a publish keeps every tier with its fixed fields and writes the active flag", () => {
  const fields = fieldsFromTable(table);
  fields.tiers[1] = { ...fields.tiers[1], fill: "#6070FF", active: true };
  const published = tableFromFields(fields);
  assert.deepEqual(Object.keys(published.tiers), ["common", "rare"]);
  assert.deepEqual(published.tiers.rare, { ordinal: 2, nameKey: "rarity.rare.name", fill: "#6070FF", on: "#0B0605", text: "#A3B3FF", pips: 2, glow: "soft", flow: false, active: true });
  assert.equal(published.tiers.common.active, true);
});

test("broken numbers and colours are flagged", () => {
  const fields = fieldsFromTable(table);
  fields.diamondMinSize = "0";
  fields.flowPeriodMs = "2.5";
  fields.tiers[0] = { ...fields.tiers[0], fill: "grey", text: "#FFF" };
  assert.deepEqual(badFields(fields), ["diamondMinSize", "flowPeriodMs", "common.fill", "common.text"]);
});
