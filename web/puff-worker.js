// Works out the puffy material for the loading picture (loading.js), in a
// thread of its own, so the page never stops while a part is being puffed.
// The recipes are the game's, in internal/material. In a metal (f0), as
// MetalPixels in satin.go: each stroke rounded from its edge, smoothed, and
// mirroring a studio. Without one, as PuffPixels in puffpixels.go: blown up
// like a balloon, round over every stroke, smoothed, and lit from the top
// left; puffpixels_test.go holds the two to the same picture.
//
// In: the shape's coverage (alpha, one byte a pixel), its size, how deep
// the cushion goes (in metal only: a balloon is as high as the stroke is
// wide) and how wide the smoothing is (in pixels), the ink and
// whether the theme is dark. Out: the lit picture, four bytes a pixel.

// balloon solves ∇²u = −1 inside the mask, u = 0 outside it (2√u is the
// height), by Gauss–Seidel from the answer on a grid half as fine: as
// balloon in internal/material/cushion.go.
const BALLOON_LIFT = 0.7;
function balloon(mask, w, h) {
  const u = new Float64Array(w * h);
  if (w > 48 && h > 48) {
    const cw = w >> 1, ch = h >> 1, coarse = new Uint8Array(cw * ch);
    for (let y = 0; y < ch; y++) for (let x = 0; x < cw; x++)
      coarse[y * cw + x] = (mask[2 * y * w + 2 * x] + mask[2 * y * w + 2 * x + 1] + mask[(2 * y + 1) * w + 2 * x] + mask[(2 * y + 1) * w + 2 * x + 1]) >= 2;
    const cu = balloon(coarse, cw, ch);
    for (let y = 0; y < h; y++) for (let x = 0; x < w; x++)
      if (mask[y * w + x]) u[y * w + x] = 4 * cu[Math.min(ch - 1, y >> 1) * cw + Math.min(cw - 1, x >> 1)];
  }
  const rounds = (w <= 48 || h <= 48) ? 400 : 40;
  for (let r = 0; r < rounds; r++) for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) {
    const i = y * w + x;
    if (!mask[i]) continue;
    const a = x > 0 ? u[i - 1] : 0, b = x < w - 1 ? u[i + 1] : 0, c = y > 0 ? u[i - w] : 0, d = y < h - 1 ? u[i + w] : 0;
    u[i] = (a + b + c + d + 1) / 4;
  }
  return u;
}

// insideDistance: for each pixel in the mask, how far it lies from the
// edge, in pixels (0 outside): Felzenszwalb and Huttenlocher, down the
// columns, then along the rows. As internal/material/pute.go (Sak 167).
function insideDistance(mask, w, h) {
  const g = new Float64Array(w * h);
  for (let i = 0; i < g.length; i++) g[i] = mask[i] ? 1e12 : 0;
  const n = Math.max(w, h);
  const f = new Float64Array(n), d = new Float64Array(n);
  const v = new Int32Array(n), z = new Float64Array(n + 1);
  for (let x = 0; x < w; x++) {
    for (let y = 0; y < h; y++) f[y] = g[y * w + x];
    edt1(f, d, v, z, h);
    for (let y = 0; y < h; y++) g[y * w + x] = d[y];
  }
  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) f[x] = g[y * w + x];
    edt1(f, d, v, z, w);
    for (let x = 0; x < w; x++) g[y * w + x] = Math.sqrt(d[x]);
  }
  return g;
}

// edt1: the squared distance along one line of n
function edt1(f, d, v, z, n) {
  let k = 0;
  v[0] = 0; z[0] = -Infinity; z[1] = Infinity;
  for (let q = 1; q < n; q++) {
    let s;
    for (;;) {
      const p = v[k];
      s = ((f[q] + q * q) - (f[p] + p * p)) / (2 * q - 2 * p);
      if (s <= z[k] && k > 0) { k--; continue; }
      if (s <= z[k]) k--;
      break;
    }
    k++;
    v[k] = q; z[k] = s; z[k + 1] = Infinity;
  }
  k = 0;
  for (let q = 0; q < n; q++) {
    while (z[k + 1] < q) k++;
    d[q] = (q - v[k]) * (q - v[k]) + f[v[k]];
  }
}

// blur is a box blur of radius r, across and then down.
function blur(a, w, h, r) {
  const tmp = new Float64Array(a.length), out = new Float64Array(a.length);
  for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) {
    let s = 0, n = 0;
    for (let k = -r; k <= r; k++) { const xx = x + k; if (xx >= 0 && xx < w) { s += a[y * w + xx]; n++; } }
    tmp[y * w + x] = s / n;
  }
  for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) {
    let s = 0, n = 0;
    for (let k = -r; k <= r; k++) { const yy = y + k; if (yy >= 0 && yy < h) { s += tmp[yy * w + x]; n++; } }
    out[y * w + x] = s / n;
  }
  return out;
}

function shades(ink, darkTheme) {
  const light = (k) => ink.map((v) => v / 255 + (1 - v / 255) * k);
  const dark = (k) => ink.map((v) => v / 255 * (1 - k));
  // black has no darker page, so its lit page is lifted (the puffy name);
  // the grey of the dark theme is shaded both ways, as the sugar is
  // (internal/game/candy.go)
  return {
    flat: light(0),
    ramp: darkTheme ? [dark(0.42), dark(0.12), light(0), light(0.3)] : [light(0), light(0.04), light(0.16), light(0.34)],
  };
}

const STOPS = [0, 0.35, 0.75, 1];
function ramp(cols, t) {
  t = Math.max(0, Math.min(1, t));
  for (let i = 1; i < STOPS.length; i++) {
    if (t <= STOPS[i]) {
      const u = (t - STOPS[i - 1]) / (STOPS[i] - STOPS[i - 1]);
      return cols[i - 1].map((a, c) => a + (cols[i][c] - a) * u);
    }
  }
  return cols[cols.length - 1];
}

// ---- metal, as internal/material/metal.go (Sak 165) ----
// The surface mirrors a studio: bright sky, dark floor, a dark line at
// the horizon, a light box up to the left; lamps give a GGX gloss;
// Fresnel turns every metal white towards the edge; a film curve last.
// Satin finish as the game's (satinRoughness in internal/material/satin.go),
// the eye 2.2 picture sides away; no brushing and nothing struck in.
// Keep in step with metal.go and satin.go in internal/material:
// web_test.go there fails when these two numbers are not the game's.
const ROUGH = 0.72, KAMERA = 2.2;
const norm3 = (x, y, z) => {
  const l = Math.hypot(x, y, z);
  return [x / l, y / l, z / l];
};
// soft: a soft step from 0 at a to 1 at b
const soft = (a, b, v) => {
  const t = Math.max(0, Math.min(1, (v - a) / (b - a)));
  return t * t * (3 - 2 * t);
};
const dot = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
const LIGHT_BOX = norm3(-0.45, -0.6, 0.66), KASSE_H = norm3(0.66, 0, 0.45);
const LIGHT_BOX_DOWN = norm3(-0.27, 0.8, 0.54), MOTLYS = norm3(0.7, 0.62, 0.2);
const LAMPS = [
  [LIGHT_BOX, [1.5, 1.45, 1.35]],
  [norm3(0.6, -0.45, 0.66), [0.3, 0.33, 0.4]],
];
const ROOM_SIN = Math.sin(14 * Math.PI / 180);
const ROOM_COS = Math.cos(14 * Math.PI / 180);

// room: the light (linear) coming from (x, y, z) in the studio
function room(x, y, z, ru) {
  y = y * ROOM_COS - z * ROOM_SIN;
  const deg = Math.asin(Math.max(-1, Math.min(1, -y))) * 180 / Math.PI;
  const sky = (0.42 + 0.7 * soft(0, 70, deg)) * (1 - 0.22 * x);
  const ground = 0.11 + 0.3 * Math.exp(Math.min(deg, 0) / 22);
  const b = 1 + 60 * ru, t = soft(-b, b, deg);
  const c = [
    ground * (1 - t) + sky * 0.93 * t,
    ground * 0.88 * (1 - t) + sky * 0.96 * t,
    ground * 0.74 * (1 - t) + sky * t,
  ];
  const d = (deg + 7) / (5 + 45 * ru);
  const line = 1 - 0.78 / (1 + 8 * ru) * Math.exp(-d * d);
  const r = [x, y, z];
  let box = 0;
  const dl = dot(r, LIGHT_BOX);
  if (dl > 0.05) { // the light box, long to the right
    const a = dot(r, KASSE_H) / dl, bb = dot(r, LIGHT_BOX_DOWN) / dl;
    const s = 0.035 + 0.9 * ru;
    const strip = soft(-0.36 - s, -0.36 + s, a) *
      (1 - soft(1.3 - s, 1.3 + s, a));
    box = 7 / (1 + 6 * ru) * strip * soft(-0.24 - s, -0.24 + s, bb) *
      (1 - soft(0.14 - s, 0.14 + s, bb));
  }
  const vm = 0.99 - 0.1 * ru;
  const rim = 0.9 / (1 + 3 * ru) *
    soft(vm - 0.02 - 0.5 * ru, vm + 0.01, dot(r, MOTLYS));
  const L = [1, 0.97, 0.92], M = [0.8, 0.9, 1];
  return c.map((v, k) => v * line + box * L[k] + rim * M[k]);
}

// ggx: a lamp's gloss in direction l on normal n, seen from v
function ggx(n, v, l, nv, ru) {
  const nl = dot(n, l);
  if (nl <= 0) return 0;
  const h = norm3(v[0] + l[0], v[1] + l[1], v[2] + l[2]);
  const nh = Math.max(0, dot(n, h));
  const a = Math.max(0.06, ru * ru), a2 = a * a;
  const d = nh * nh * (a2 - 1) + 1;
  const vis = 0.5 / (nl * Math.sqrt(nv * nv * (1 - a2) + a2) +
    nv * Math.sqrt(nl * nl * (1 - a2) + a2));
  return a2 / (Math.PI * d * d) * vis * nl;
}

// film: linear light pressed into 0–1 (ACES, Narkowicz)
const film = (v) => {
  v *= 0.8;
  return Math.max(0, Math.min(1,
    v * (2.51 * v + 0.03) / (v * (2.43 * v + 0.59) + 0.14)));
};
const srgb = (v) =>
  v <= 0.0031308 ? 12.92 * v : 1.055 * Math.pow(v, 1 / 2.4) - 0.055;

// metal is the colour (0–1, sRGB) at (x, y) where the height climbs by
// (gx, gy), in the metal f0, the picture w × h, its height there hgt.
function metal(gx, gy, x, y, w, h, hgt, f0) {
  const n = norm3(-gx, -gy, 1);
  const v = norm3(w / 2 - x, h / 2 - y, KAMERA * Math.max(w, h) - hgt);
  const nv = Math.max(0.02, dot(n, v));
  const e = room(2 * nv * n[0] - v[0], 2 * nv * n[1] - v[1],
    2 * nv * n[2] - v[2], ROUGH);
  for (const [l, ljos] of LAMPS) {
    const g = ggx(n, v, l, nv, ROUGH);
    for (let k = 0; k < 3; k++) e[k] += g * ljos[k];
  }
  const fr = Math.pow(1 - nv, 5); // Fresnel: white towards the edge
  // deeper colour in the dark, where light mirrored many times
  const deep = 1 + 0.9 * (1 - soft(0.15, 1.1, (e[0] + e[1] + e[2]) / 3));
  return e.map((ev, k) => {
    const f = Math.pow(f0[k], deep);
    return srgb(film(ev * (f + (1 - f) * fr)));
  });
}

onmessage = ({ data: { id, alpha, w, h, depth, r, ink, darkTheme, f0 } }) => {
  const n = w * h, cover = new Float64Array(n), mask = new Uint8Array(n);
  for (let i = 0; i < n; i++) { cover[i] = alpha[i] / 255; mask[i] = cover[i] >= 0.5; }

  // in metal rounded off depth deep; else blown up like a balloon, at 0.7
  // of its full height, whatever depth is (PuffPixels does the same)
  let height = new Float64Array(n);
  if (f0) {
    // metal as the game's (pute, profile Kule): a quarter circle from the
    // edge up to a flat top depth in (Sak 167)
    const dist = insideDistance(mask, w, h), djupn = Math.max(depth, 0.5);
    for (let i = 0; i < n; i++) if (mask[i]) {
      const u = Math.min(dist[i], djupn) / djupn;
      height[i] = djupn * Math.sqrt(1 - (1 - u) * (1 - u));
    }
  } else {
    const u = balloon(mask, w, h);
    for (let i = 0; i < n; i++)
      if (mask[i]) height[i] = 2 * Math.sqrt(u[i]) * BALLOON_LIFT;
  }
  height = blur(blur(height, w, h, r), w, h, r);
  const at = (x, y) => height[Math.max(0, Math.min(h - 1, y)) * w + Math.max(0, Math.min(w - 1, x))];

  let [lx, ly, lz] = [-0.45, -0.6, 0.66];
  const ll = Math.hypot(lx, ly, lz); lx /= ll; ly /= ll; lz /= ll;
  let [hx, hy, hz] = [lx, ly, lz + 1];
  const hl = Math.hypot(hx, hy, hz); hx /= hl; hy /= hl; hz /= hl;
  const { flat, ramp: cols } = shades(ink, darkTheme);

  const px = new Uint8ClampedArray(4 * n);
  for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) {
    const i = y * w + x;
    if (cover[i] <= 0) continue;
    let col = flat;
    if (f0) { // in metal, the soft rim too (Sak 165)
      const gx = (at(x + 1, y) - at(x - 1, y)) / 2;
      const gy = (at(x, y + 1) - at(x, y - 1)) / 2;
      col = metal(gx, gy, x, y, w, h, at(x, y), f0);
    } else if (mask[i]) {
      const gx = (at(x + 1, y) - at(x - 1, y)) / 2, gy = (at(x, y + 1) - at(x, y - 1)) / 2;
      let nx = -gx, ny = -gy, nz = 1;
      const nl = Math.hypot(nx, ny, nz); nx /= nl; ny /= nl; nz /= nl;
      const diffuse = Math.max(0, nx * lx + ny * ly + nz * lz);
      const spec = Math.pow(Math.max(0, nx * hx + ny * hy + nz * hz), 50);
      const back = Math.max(0, ny) * (1 - nz) * 0.18;
      col = ramp(cols, diffuse).map((c) => c + (1 - c) * (spec * 0.8 + back));
    }
    px[4 * i] = col[0] * 255 + 0.5; px[4 * i + 1] = col[1] * 255 + 0.5; px[4 * i + 2] = col[2] * 255 + 0.5;
    px[4 * i + 3] = cover[i] * 255 + 0.5;
  }
  postMessage({ id, px }, [px.buffer]);
};
