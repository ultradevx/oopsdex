// The QR codes for donate.js that have the amount too. The ones with only the address are in the page
// already (qr.go).

// payLink returns the link that a wallet understands, or null if there is no safe one:
//
//   - Bitcoin: https://github.com/bitcoin/bips/blob/master/bip-0021.mediawiki
//   - Solana: https://docs.solanapay.com/spec, also for tokens. A wallet writes the code into the
//     payment, so our bot knows whose it is, even with another amount (internal/gifts/solana.go).
//   - ETH: https://eips.ethereum.org/EIPS/eip-681
//
// With a token like USDT, that link of Ethereum starts with the address of the token. A wallet that
// doesn't understand it would send the money there, and it would be lost. So these have no link, and
// Tron doesn't have one because there is no standard for it. The address is always the one of the page.
export function payLink({ wallet, address, amount, chain, token, code }) {
  if (!/^\d+(\.\d+)?$/.test(amount) || !/[1-9]/.test(amount)) return null;
  if (wallet === "bitcoin") return `bitcoin:${address}?amount=${amount}`;
  if (wallet === "solana") {
    return `solana:${address}?amount=${amount}${token ? `&spl-token=${token}` : ""}${/^[1-9A-HJ-NP-Za-km-z]{43}$/.test(code) ? `&reference=${code}` : ""}`;
  }
  const [whole, part = ""] = amount.split(".");
  // This one wants the smallest unit, and 1 ETH has 10^18 of them.
  if (wallet === "ethereum" && chain && part.length <= 18) return `ethereum:${address}@${chain}?value=${BigInt(whole + part.padEnd(18, "0"))}`;
  return null;
}

// Each version is 4 squares wider than the one before. These have the error correction L, and space
// for 106 to 230 letters. repair is for each block, and lines are where the small squares are.
const VERSIONS = [
  { version: 5, blocks: 1, data: 108, repair: 26, lines: [6, 30] },
  { version: 6, blocks: 2, data: 68, repair: 18, lines: [6, 34] },
  { version: 7, blocks: 2, data: 78, repair: 20, lines: [6, 22, 38] },
  { version: 8, blocks: 2, data: 97, repair: 24, lines: [6, 24, 42] },
  { version: 9, blocks: 2, data: 116, repair: 30, lines: [6, 26, 46] },
];

// qr returns how many squares a code has on each side, and the path of an SVG with the dark ones.
export function qr(text) {
  const letters = new TextEncoder().encode(text);
  const kind = VERSIONS.find((one) => letters.length + 2 <= one.blocks * one.data);
  if (!kind) throw new RangeError(`${letters.length} letters are too many for a QR code`);
  const size = 17 + 4 * kind.version;
  const dark = Array.from({ length: size }, () => Array(size)); // [row][column], and undefined is still free
  const set = (row, column, on) => { dark[row][column] = Boolean(on); };

  for (let i = 0; i < size; i++) set(6, i, i % 2 === 0), set(i, 6, i % 2 === 0); // the dotted lines
  const square = (row, column, reach, light) => {
    for (let r = Math.max(0, row - reach); r <= Math.min(size - 1, row + reach); r++) {
      for (let c = Math.max(0, column - reach); c <= Math.min(size - 1, column + reach); c++) {
        set(r, c, !light.includes(Math.max(Math.abs(r - row), Math.abs(c - column))));
      }
    }
  };
  const last = kind.lines.at(-1); // three of the four corners have a big square
  for (const row of kind.lines) {
    for (const column of kind.lines) if (row + column !== 12 && !(Math.min(row, column) === 6 && Math.max(row, column) === last)) square(row, column, 2, [1]);
  }
  for (const [row, column] of [[3, 3], [3, size - 4], [size - 4, 3]]) square(row, column, 4, [2, 4]);

  const format = 0b111011111000100; // "error correction L, mask 0", twice
  for (let i = 0; i < 15; i++) {
    const on = format >> i & 1;
    if (i < 6) set(i, 8, on);
    else if (i < 8) set(i + 1, 8, on);
    else if (i === 8) set(8, 7, on);
    else set(8, 14 - i, on);
    if (i < 8) set(8, size - 1 - i, on);
    else set(size - 15 + i, 8, on);
  }
  set(size - 8, 8, true);
  if (kind.version >= 7) { // the larger ones also say their version
    let rest = kind.version;
    for (let i = 0; i < 12; i++) rest = rest << 1 ^ (rest >> 11) * 0x1f25;
    const bits = kind.version << 12 | rest;
    for (let i = 0; i < 18; i++) {
      const [a, b] = [Math.floor(i / 3), size - 11 + i % 3];
      set(a, b, bits >> i & 1);
      set(b, a, bits >> i & 1);
    }
  }

  // The bits go up and down in columns of two, from right to left.
  const bytes = words(letters, kind);
  let next = 0, up = true;
  for (let right = size - 1; right > 0; right -= 2, up = !up) {
    if (right === 6) right--;
    for (let i = 0; i < size; i++) {
      const row = up ? size - 1 - i : i;
      for (const column of [right, right - 1]) {
        if (dark[row][column] !== undefined) continue;
        const bit = bytes[next >> 3] >> 7 - next % 8 & 1; // after the last one, it is 0
        next++;
        set(row, column, bit !== ((row + column) % 2 === 0 ? 1 : 0)); // the mask
      }
    }
  }

  let path = "";
  dark.forEach((row, r) => {
    for (let c = 0; c < size; c++) {
      const start = c;
      while (row[c]) c++;
      if (c > start) path += `M${start} ${r}h${c - start}v1h-${c - start}z`;
    }
  });
  return { size, path };
}

// words returns the text and the bytes that repair it, in the order of the code.
function words(letters, { blocks, data, repair }) {
  const all = [0b0100 << 4 | letters.length >> 4, letters.length << 4 & 0xff]; // "bytes", and how many
  for (const letter of letters) {
    all[all.length - 1] |= letter >> 4;
    all.push(letter << 4 & 0xff);
  }
  for (let fill = 0xec; all.length < blocks * data; fill ^= 0xec ^ 0x11) all.push(fill);
  const parts = Array.from({ length: blocks }, (_, i) => all.slice(i * data, (i + 1) * data));
  const mix = (lists) => lists[0].flatMap((_, i) => lists.map((list) => list[i]));
  return [...mix(parts), ...mix(parts.map((part) => reedSolomon(part, repair)))];
}

function reedSolomon(block, length) {
  const times = (a, b) => { // in the field with 256 numbers
    let out = 0;
    for (; b > 0; b >>= 1, a = a << 1 ^ (a >> 7) * 0x11d) if (b & 1) out ^= a;
    return out;
  };
  const divisor = [...Array(length - 1).fill(0), 1];
  for (let root = 1, i = 0; i < length; i++, root = times(root, 2)) {
    for (let j = 0; j < length; j++) divisor[j] = times(divisor[j], root) ^ (divisor[j + 1] ?? 0);
  }
  const rest = Array(length).fill(0);
  for (const byte of block) {
    const factor = byte ^ rest.shift();
    rest.push(0);
    divisor.forEach((one, i) => { rest[i] ^= times(one, factor); });
  }
  return rest;
}
