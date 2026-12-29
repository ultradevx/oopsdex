// bytes reads a signature or a key that is written like "8ced64". null if it isn't.
export function bytes(hex) {
  if (!/^([0-9a-f]{2})+$/i.test(hex ?? "")) return null;
  return Uint8Array.from(hex.match(/../g), (pair) => parseInt(pair, 16));
}
