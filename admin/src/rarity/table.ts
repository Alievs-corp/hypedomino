export type RarityTier = { ordinal: number; nameKey: string; fill: string; on: string; text: string; pips: number; glow: string; flow: boolean; active?: boolean };

export type RarityTable = { diamondMinSize: number; flowPeriodMs: number; tiers: Record<string, RarityTier> };

export type TierFields = { id: string; ordinal: number; fill: string; on: string; text: string; pips: number; glow: string; flow: boolean; active: boolean };

export type TableFields = { diamondMinSize: string; flowPeriodMs: string; tiers: TierFields[] };

export const shades = ["fill", "on", "text"] as const;

const positiveInteger = /^[1-9]\d*$/;
const hexColor = /^#[0-9A-Fa-f]{6}$/;

export function fieldsFromTable(table: RarityTable): TableFields {
  const tiers = Object.entries(table.tiers)
    .sort(([, a], [, b]) => a.ordinal - b.ordinal)
    .map(([id, tier]) => ({ id, ordinal: tier.ordinal, fill: tier.fill, on: tier.on, text: tier.text, pips: tier.pips, glow: tier.glow, flow: tier.flow, active: tier.active !== false }));
  return { diamondMinSize: String(table.diamondMinSize), flowPeriodMs: String(table.flowPeriodMs), tiers };
}

export function tableFromFields(fields: TableFields): RarityTable {
  const tiers: Record<string, RarityTier> = {};
  for (const tier of fields.tiers) {
    tiers[tier.id] = { ordinal: tier.ordinal, nameKey: `rarity.${tier.id}.name`, fill: tier.fill, on: tier.on, text: tier.text, pips: tier.pips, glow: tier.glow, flow: tier.flow, active: tier.active };
  }
  return { diamondMinSize: Number(fields.diamondMinSize), flowPeriodMs: Number(fields.flowPeriodMs), tiers };
}

export function badFields(fields: TableFields): string[] {
  const bad: string[] = (["diamondMinSize", "flowPeriodMs"] as const).filter((name) => !positiveInteger.test(fields[name]));
  for (const tier of fields.tiers) {
    for (const shade of shades) if (!hexColor.test(tier[shade])) bad.push(`${tier.id}.${shade}`);
  }
  return bad;
}
