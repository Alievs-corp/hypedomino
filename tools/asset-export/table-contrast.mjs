import { readFileSync } from "node:fs";
import { join } from "node:path";
import { inflateSync } from "node:zlib";

const channels = 4;
const linear = Array.from({ length: 256 }, (_, level) => {
  const channel = level / 255;
  return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
});

export function decodeRgba(bytes) {
  const width = bytes.readUInt32BE(16);
  const height = bytes.readUInt32BE(20);
  if (bytes[24] !== 8 || bytes[25] !== 6 || bytes[28] !== 0) return { error: "is not an 8-bit RGBA PNG without interlacing, so its contrast cannot be measured" };
  const data = [];
  for (let at = 8; at < bytes.length; ) {
    const length = bytes.readUInt32BE(at);
    const type = bytes.toString("latin1", at + 4, at + 8);
    if (type === "IDAT") data.push(bytes.subarray(at + 8, at + 8 + length));
    at += 12 + length;
  }
  const filtered = inflateSync(Buffer.concat(data));
  const stride = width * channels;
  const pixels = new Uint8Array(stride * height);
  for (let y = 0; y < height; y++) {
    const filter = filtered[y * (stride + 1)];
    const row = filtered.subarray(y * (stride + 1) + 1, (y + 1) * (stride + 1));
    unfilterRow(filter, row, pixels, y * stride, stride);
  }
  return { width, height, pixels };
}

function paeth(left, up, upLeft) {
  const estimate = left + up - upLeft;
  const toLeft = Math.abs(estimate - left);
  const toUp = Math.abs(estimate - up);
  const toUpLeft = Math.abs(estimate - upLeft);
  if (toLeft <= toUp && toLeft <= toUpLeft) return left;
  return toUp <= toUpLeft ? up : upLeft;
}

function unfilterRow(filter, row, pixels, start, stride) {
  for (let x = 0; x < stride; x++) {
    const left = x >= channels ? pixels[start + x - channels] : 0;
    const up = start > 0 ? pixels[start + x - stride] : 0;
    const upLeft = start > 0 && x >= channels ? pixels[start + x - stride - channels] : 0;
    const predicted = [0, left, up, (left + up) >> 1, paeth(left, up, upLeft)][filter];
    pixels[start + x] = (row[x] + predicted) & 0xff;
  }
}

function overComposite(back, front) {
  const pixels = new Uint8Array(back.pixels.length);
  for (let at = 0; at < pixels.length; at += channels) {
    const frontAlpha = front.pixels[at + 3] / 255;
    const backAlpha = (back.pixels[at + 3] / 255) * (1 - frontAlpha);
    const alpha = frontAlpha + backAlpha;
    for (let channel = 0; channel < 3; channel++) {
      pixels[at + channel] = alpha === 0 ? 0 : Math.round((front.pixels[at + channel] * frontAlpha + back.pixels[at + channel] * backAlpha) / alpha);
    }
    pixels[at + 3] = Math.round(alpha * 255);
  }
  return { ...back, pixels };
}

function roundHalfEven(value) {
  const floor = Math.floor(value);
  const rest = value - floor;
  if (rest !== 0.5) return Math.round(value);
  return floor % 2 === 0 ? floor : floor + 1;
}

export function boardArea(width, height, rule) {
  const boxWidth = (rule.board[0] * height) / rule.boardUnits;
  const boxHeight = (rule.board[1] * height) / rule.boardUnits;
  const left = roundHalfEven((width - boxWidth) / 2);
  const top = roundHalfEven((height - boxHeight) / 2);
  return {
    left: Math.max(0, left),
    top: Math.max(0, top),
    right: Math.min(width, left + roundHalfEven(boxWidth)),
    bottom: Math.min(height, top + roundHalfEven(boxHeight)),
  };
}

function percentile(sorted, rank) {
  const position = rank * (sorted.length - 1);
  const low = Math.floor(position);
  const high = Math.min(low + 1, sorted.length - 1);
  return sorted[low] + (sorted[high] - sorted[low]) * (position - low);
}

export function measureContrast(image, rule) {
  const area = boardArea(image.width, image.height, rule);
  const levels = new Float64Array(Math.max(0, area.right - area.left) * Math.max(0, area.bottom - area.top));
  let next = 0;
  for (let y = area.top; y < area.bottom; y++) {
    for (let at = (y * image.width + area.left) * channels; at < (y * image.width + area.right) * channels; at += channels) {
      levels[next++] = 0.2126 * linear[image.pixels[at]] + 0.7152 * linear[image.pixels[at + 1]] + 0.0722 * linear[image.pixels[at + 2]];
    }
  }
  if (levels.length === 0) return { median: 0, p90: 0 };
  levels.sort();
  const againstIvory = (background) => (rule.ivoryLuminance + 0.05) / (background + 0.05);
  return { median: againstIvory(percentile(levels, 0.5)), p90: againstIvory(percentile(levels, 0.9)) };
}

function scenes(item) {
  const read = (path) => decodeRgba(readFileSync(join(item.directory, path)));
  const list = [{ name: "static", image: read("export/static.png") }];
  const layers = item.loops.filter(({ slot }) => slot.startsWith("layer/"));
  const backLayers = layers.filter(({ frames }) => frames.length === 1);
  const animated = layers.filter(({ frames }) => frames.length > 1);
  if (animated.length === 0) return list;
  const backs = backLayers.map(({ slot, frames }) => read(`export/${slot}/${frames[0].name}`));
  for (const { slot, frames } of animated) {
    for (const { name } of frames) {
      const front = read(`export/${slot}/${name}`);
      const back = backs.reduce((under, layer) => (under ? overComposite(under, layer) : layer), undefined);
      list.push({ name: `${slot}/${name}`, image: back ? overComposite(back, front) : front });
    }
  }
  return list;
}

export function tableContrast(item, rule) {
  let worst;
  let ok = true;
  for (const scene of scenes(item)) {
    if (scene.image.error) return { id: item.id, ok: false, error: `export/${scene.name === "static" ? "static.png" : scene.name} ${scene.image.error}` };
    const ratios = measureContrast(scene.image, rule);
    const meets = ratios.median >= rule.minimum.median && ratios.p90 >= rule.minimum.p90;
    if (!worst || (ok && !meets) || (meets === ok && (ratios.median < worst.median || (ratios.median === worst.median && ratios.p90 < worst.p90)))) worst = { ...ratios, scene: scene.name };
    ok &&= meets;
  }
  return { id: item.id, ...worst, minimum: rule.minimum, ok };
}

export function contrastLine(result) {
  if (result.error) return `${result.id}: ${result.error}: fail`;
  const measured = `${result.id}: table contrast of the ivory face on the board, worst scene ${result.scene}: ${result.median.toFixed(2)}:1 against the median, ${result.p90.toFixed(2)}:1 against the 90th percentile`;
  return `${measured}, needs ${result.minimum.median}:1 and ${result.minimum.p90}:1 (the liveops defaults; the admin check uses the published values): ${result.ok ? "pass" : "fail"}`;
}
