import { after, test } from "node:test";
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { crc32, deflateSync } from "node:zlib";
import { addItem, checkItems, inspectItem, loadBudgets } from "./asset-export.mjs";
import { boardArea, decodeRgba, measureContrast, tableContrast } from "./table-contrast.mjs";

const budgets = loadBudgets();
const rule = budgets.tableContrast;
const temporaryRoots = [];
after(() => temporaryRoots.forEach((root) => rmSync(root, { recursive: true, force: true })));

function chunk(type, data) {
  const body = Buffer.concat([Buffer.from(type, "latin1"), data]);
  const length = Buffer.alloc(4);
  length.writeUInt32BE(data.length);
  const sum = Buffer.alloc(4);
  sum.writeUInt32BE(crc32(body));
  return Buffer.concat([length, body, sum]);
}

const predictors = [
  () => 0,
  (left) => left,
  (_, up) => up,
  (left, up) => (left + up) >> 1,
  (left, up, upLeft) => {
    const estimate = left + up - upLeft;
    const [toLeft, toUp, toUpLeft] = [left, up, upLeft].map((value) => Math.abs(estimate - value));
    if (toLeft <= toUp && toLeft <= toUpLeft) return left;
    return toUp <= toUpLeft ? up : upLeft;
  },
];

function encodeRgba(width, height, pixelAt, { colorType = 6, filters = [0] } = {}) {
  const header = Buffer.alloc(13);
  header.writeUInt32BE(width, 0);
  header.writeUInt32BE(height, 4);
  header[8] = 8;
  header[9] = colorType;
  const stride = width * 4;
  const raw = Buffer.alloc(stride * height);
  for (let y = 0; y < height; y++) for (let x = 0; x < width; x++) raw.set(pixelAt(x, y), y * stride + x * 4);
  const rows = [];
  for (let y = 0; y < height; y++) {
    const filter = filters[y % filters.length];
    const row = Buffer.alloc(stride + 1);
    row[0] = filter;
    for (let x = 0; x < stride; x++) {
      const at = y * stride + x;
      const left = x >= 4 ? raw[at - 4] : 0;
      const up = y > 0 ? raw[at - stride] : 0;
      const upLeft = y > 0 && x >= 4 ? raw[at - stride - 4] : 0;
      row[x + 1] = (raw[at] - predictors[filter](left, up, upLeft)) & 0xff;
    }
    rows.push(row);
  }
  const signature = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
  return { bytes: Buffer.concat([signature, chunk("IHDR", header), chunk("IDAT", deflateSync(Buffer.concat(rows))), chunk("IEND", Buffer.alloc(0))]), raw };
}

const plain = (rgba) => () => rgba;

function makeTable(files) {
  const root = mkdtempSync(join(tmpdir(), "table-contrast-"));
  temporaryRoots.push(root);
  const directory = join(root, "assets-src", "cosmetic", "table", "oak");
  mkdirSync(directory, { recursive: true });
  writeFileSync(join(directory, "provenance.md"), "# table.oak\n\n- artSource: handmade\n- Cultural review: 2026-11-29, reviewer, approved\n");
  for (const [path, bytes] of Object.entries({ "export/slice.json": '{"depth":8,"step":16}', ...files })) {
    mkdirSync(dirname(join(directory, path)), { recursive: true });
    writeFileSync(join(directory, path), bytes);
  }
  return directory;
}

test("every PNG row filter decodes to the encoded pixels", () => {
  const pixelAt = (x, y) => [(x * 37 + y * 11) & 0xff, (x * 5 + y * 93) & 0xff, (x * y * 7) & 0xff, (200 + x + y) & 0xff];
  const { bytes, raw } = encodeRgba(7, 10, pixelAt, { filters: [0, 1, 2, 3, 4] });
  const decoded = decodeRgba(bytes);
  assert.deepEqual([decoded.width, decoded.height], [7, 10]);
  assert.deepEqual(Buffer.from(decoded.pixels), raw);
  assert.match(decodeRgba(encodeRgba(2, 2, plain([0, 0, 0, 255]), { colorType: 2 }).bytes).error, /8-bit RGBA/);
});

test("the board is the centred landscape region scaled to the height, as on the server", () => {
  assert.deepEqual(boardArea(1920, 1080, rule), { left: 202, top: 280, right: 1718, bottom: 801 });
  assert.deepEqual(boardArea(1280, 720, rule), { left: 135, top: 186, right: 1146, bottom: 533 });
  assert.deepEqual(boardArea(1000, 1080, rule), { left: 0, top: 280, right: 1000, bottom: 801 });
});

test("a black table measures the ivory face against black, and only the board counts", () => {
  const black = measureContrast(decodeRgba(encodeRgba(192, 108, plain([0, 0, 0, 255])).bytes), rule);
  const want = (rule.ivoryLuminance + 0.05) / 0.05;
  assert.ok(Math.abs(black.median - want) < 1e-9 && Math.abs(black.p90 - want) < 1e-9);
  const area = boardArea(192, 108, rule);
  const framed = encodeRgba(192, 108, (x, y) => (x >= area.left && x < area.right && y >= area.top && y < area.bottom ? [0, 0, 0, 255] : [255, 255, 255, 255]));
  assert.deepEqual(measureContrast(decodeRgba(framed.bytes), rule), black);
});

test("check and add pass a dark table and refuse a pale one, a pale motion frame included", () => {
  const dark = encodeRgba(192, 108, plain([20, 20, 30, 255])).bytes;
  const pale = encodeRgba(192, 108, plain([120, 110, 100, 255])).bytes;
  const clear = encodeRgba(192, 108, plain([0, 0, 0, 0])).bytes;
  const good = makeTable({ "export/static.png": dark });
  assert.equal(checkItems([good], budgets).ok, true);
  assert.match(checkItems([good], budgets).lines[1], /table\.oak: table contrast .* needs 7:1 and 4\.5:1 .*: pass$/);
  const bad = makeTable({ "export/static.png": pale });
  const refused = checkItems([bad], budgets);
  assert.equal(refused.ok, false);
  assert.match(refused.lines[1], /: fail$/);
  assert.match(addItem(bad, {}, { schema: undefined, budgets }).errors[0], /table contrast .*: fail$/);
  const animated = makeTable({
    "export/static.png": dark,
    "export/layer/base/0001.png": dark,
    "export/layer/motion/0001.png": clear,
    "export/layer/motion/0002.png": pale,
  });
  const motion = tableContrast(inspectItem(animated), rule);
  assert.deepEqual([motion.ok, motion.scene], [false, "layer/motion/0002.png"]);
});
