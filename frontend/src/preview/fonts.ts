// The engine draws chat, the kill feed, center text and player names from bitmap fonts
// (font0/1/2_<charset>.fnt). The ones the xash-cs-demo library installs are Valve's wide
// outlined Half-Life face, while the real game draws these texts with a clean Tahoma. These
// fonts are made from the Tahoma the library ships, in the same format (a QFONT: header,
// per-character width and offset, 8 bit bitmap, palette), so the text looks like the game's.

const BITMAP = 256;
const HEADER_BYTES = 16 + 256 * 4;
const PALETTE_BYTES = 768;
const TAIL_BYTES = 64;
const BODY = 192;
const OUTLINE = 32;
const CLEAR = 255;
const ALPHA_CUT = 110;

// rowheight is the line height the engine uses; px is the Tahoma size drawn in it.
const SIZES = [
  { rowHeight: 14, px: 11 },
  { rowHeight: 16, px: 12 },
  { rowHeight: 20, px: 15 },
];

// con_charset is cp1251 by default, so the index of a character is its windows-1251 code.
const CODEPAGE = "windows-1251";
const FAMILY = "CsTahoma";

export type GeneratedFont = { fsPath: string; bytes: Uint8Array };

export async function tahomaFonts(ttfUrl: string): Promise<GeneratedFont[]> {
  try {
    const res = await fetch(ttfUrl);
    if (!res.ok) return [];
    const face = new FontFace(FAMILY, await res.arrayBuffer());
    await face.load();
    document.fonts.add(face);
    const chars = codepageChars();
    return SIZES.map((s, n) => ({
      fsPath: `cstrike/font${n}_cp1251.fnt`,
      bytes: buildFnt(chars, s.rowHeight, s.px),
    }));
  } catch {
    return [];
  }
}

function codepageChars(): string[] {
  const dec = new TextDecoder(CODEPAGE);
  const out: string[] = [];
  for (let i = 0; i < 256; i++) out.push(i < 32 ? "" : dec.decode(new Uint8Array([i])));
  return out;
}

function buildFnt(chars: string[], rowHeight: number, px: number): Uint8Array {
  const measure = document.createElement("canvas").getContext("2d")!;
  measure.font = `${px}px ${FAMILY}`;

  const cells: { x: number; y: number; w: number }[] = [];
  let x = 0;
  let y = 0;
  for (let i = 0; i < 256; i++) {
    const ch = chars[i];
    const w = ch ? Math.max(2, Math.round(measure.measureText(ch).width) + 2) : 0;
    if (x + w > BITMAP) {
      x = 0;
      y += rowHeight;
    }
    cells.push({ x, y, w });
    x += w;
  }
  const rows = Math.ceil((y + rowHeight) / rowHeight);

  const body = document.createElement("canvas");
  body.width = BITMAP;
  body.height = BITMAP;
  const ctx = body.getContext("2d", { willReadFrequently: true })!;
  ctx.font = `${px}px ${FAMILY}`;
  ctx.textBaseline = "alphabetic";
  ctx.fillStyle = "#fff";
  const baseline = Math.round(rowHeight * 0.76);
  for (let i = 32; i < 256; i++) {
    if (chars[i] && chars[i] !== " ") ctx.fillText(chars[i], cells[i].x + 1, cells[i].y + baseline);
  }
  const alpha = ctx.getImageData(0, 0, BITMAP, BITMAP).data;
  const isBody = (px_: number, py: number) =>
    px_ >= 0 && py >= 0 && px_ < BITMAP && py < BITMAP && alpha[(py * BITMAP + px_) * 4 + 3] >= ALPHA_CUT;

  const out = new Uint8Array(HEADER_BYTES + BITMAP * BITMAP + 2 + PALETTE_BYTES + TAIL_BYTES);
  const view = new DataView(out.buffer);
  view.setInt32(0, 16, true);
  view.setInt32(4, BITMAP, true);
  view.setInt32(8, rows, true);
  view.setInt32(12, rowHeight, true);
  for (let i = 0; i < 256; i++) {
    view.setUint16(16 + i * 4, cells[i].y * BITMAP + cells[i].x, true);
    view.setUint16(16 + i * 4 + 2, cells[i].w, true);
  }
  for (let py = 0; py < BITMAP; py++) {
    for (let pxl = 0; pxl < BITMAP; pxl++) {
      let v = CLEAR;
      if (isBody(pxl, py)) v = BODY;
      // A one pixel shadow down and right, as the game draws chat, instead of a full outline.
      else if (isBody(pxl - 1, py - 1)) {
        v = OUTLINE;
      }
      out[HEADER_BYTES + py * BITMAP + pxl] = v;
    }
  }
  const palAt = HEADER_BYTES + BITMAP * BITMAP;
  view.setInt16(palAt, PALETTE_BYTES, true);
  for (let i = 0; i < 256; i++) out.fill(i, palAt + 2 + i * 3, palAt + 5 + i * 3);
  return out;
}
