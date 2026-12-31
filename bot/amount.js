// Says what somebody has to send for a tea. The last digits belong to this person only, so Oopsie
// can see later whose payment it is (tea.js).
import { ending } from "./counter.js";
import { ask, coins, decimalsOf, free, remember, remembered, smallestOf } from "./payments.js";

const LEAST = 10, MOST = 10_000_000; // cents
const PLACES = { btc: 8, eth: 9, sol: 8, usdt: 6, usdc: 6 }; // decimals of an amount
const DIGITS = { btc: 2, eth: 3, sol: 4, usdt: 4, usdc: 4 }; // so many of them, at the end, are for one person
const MINUTE = 60;

// Nobody can send less than 330 satoshis to an address like ours, and many wallets want 546. An empty
// address of Solana can't get less than 0.00089088 SOL: https://solana.com/docs/core/accounts#rent. That
// number gets lower in some steps, so this one always works.
const SENDABLE = { btc: 600n, sol: 89_088n };

// If a price isn't between these, something is wrong, and it's better to have none. Look at them again
// when a coin gets close to one.
const SENSIBLE = { btc: [5_000, 2_000_000], eth: [100, 100_000], sol: [5, 10_000] };

// cents reads a text like "0.25", or returns nothing.
export function cents(dollars) {
  if (typeof dollars !== "string" || !/^\d{1,6}(\.\d{1,2})?$/.test(dollars)) return null;
  const [whole, part = ""] = dollars.split(".");
  const n = Number(whole + part.padEnd(2, "0"));
  return n >= LEAST && n <= MOST ? n : null;
}

// isShort says whether somebody left out some of the last digits, or rounded them: for "0.993172" that is
// "0.99", "1", "0.9932" and so on. None of our amounts looks like that, because they never end with 0.
export function isShort(units, decimals, amount, coin) {
  const ours = whole(amount, decimals);
  for (let i = 1, step = 10n ** BigInt(decimals - PLACES[coin]); i <= DIGITS[coin]; i++) {
    step *= 10n;
    const least = ours / step * step;
    if (units === least || units === least + step) return true;
  }
  return false;
}

// whole returns the amount in the smallest unit of something with so many decimals.
export const whole = (amount, decimals) => {
  const [before, part = ""] = amount.split(".");
  return BigInt(before + part.padEnd(decimals, "0"));
};

// tail returns the last digits, which belong to one person. If no ticket can have this amount, it returns
// nothing.
export function tail(units, decimals, coin) {
  const step = 10n ** BigInt(decimals - PLACES[coin]);
  const ours = units / step;
  return units % step === 0n && ours % 10n !== 0n ? ours % 10n ** BigInt(DIGITS[coin]) : null;
}

// amountFor returns { amount: "0.993172" } for one dollar, or nothing if there is no price. It's never more
// than what somebody chose, except if that is too small to send or to find. Then it also has "least", so
// the page can say so.
export async function amountFor({ coin, network, dollars }, env) {
  const step = 10n ** BigInt(DIGITS[coin]);
  let units = BigInt(cents(dollars)) * 10n ** BigInt(PLACES[coin] - 2); // USDT and USDC are dollars
  if (SENSIBLE[coin]) {
    const price = await priceOf(coin, env);
    if (!price) return null;
    units = units * 10n ** 8n / whole(price, 8);
  }
  // The amounts of this base start here, and end before the next one.
  let base = units / step * step - step;
  const wanted = base;
  for (const least of [SENDABLE[coin] ?? 0n, BigInt(smallestOf(network, coin)) / 10n ** BigInt(decimalsOf(network, coin) - PLACES[coin])]) {
    if (base < least) base = (least + step - 1n) / step * step;
  }
  // 1 to 9, 11 to 19, and so on: none ends with 0.
  const n = await ending(coin, String(base), Number(step) / 10 * 9, env);
  return { amount: coins(base + BigInt(n + Math.floor(n / 9) + 1), PLACES[coin]), least: base > wanted || undefined };
}

// The price in dollars, without a key:
//   - https://docs.cdp.coinbase.com/coinbase-app/track-apis/prices
//   - https://docs.kraken.com/api/docs/rest-api/get-ticker-information, "c" is the last trade
const PRICES = [
  async (coin) => JSON.parse(await ask(`https://api.coinbase.com/v2/prices/${coin.toUpperCase()}-USD/spot`)).data.amount,
  async (coin) => Object.values(JSON.parse(await ask(`https://api.kraken.com/0/public/Ticker?pair=${coin === "btc" ? "XBT" : coin.toUpperCase()}USD`)).result)[0].c[0],
];

// priceOf returns a text like "94123.456", or nothing if there is no sensible price.
export async function priceOf(coin, env) {
  const now = Math.floor(Date.now() / 1000);
  const known = await remembered(`price/${coin}`);
  if (known?.time > now - MINUTE) return known.price;
  if (!(await free("price", env))) return null;
  for (const read of PRICES) {
    try {
      const price = /^\d{1,8}(\.\d{1,8})?/.exec(await read(coin))?.[0]; // more decimals don't matter
      const [least, most] = SENSIBLE[coin];
      if (!(price >= least && price <= most)) throw new Error("the price isn't sensible");
      await remember(`price/${coin}`, { price, time: now }, MINUTE);
      return price;
    } catch (error) {
      console.error(`No price for ${coin}:`, error.message);
    }
  }
  return null;
}
