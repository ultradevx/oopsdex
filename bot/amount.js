// Says what somebody has to send for a tea. The last digits belong to this person only, so Oopsie
// can see later whose payment it is (tea.js).
import { ask, coins, free, remember, remembered } from "./payments.js";

const LEAST = 25, MOST = 10_000_000; // cents
const PLACES = { btc: 8, eth: 8, sol: 6, usdt: 4, usdc: 4 }; // decimals of an amount
const MINUTE = 60;

// Nobody can send less than 330 satoshis to an address like ours, and many wallets want 546. Up to 99
// go away again.
const SENDABLE = { btc: 700n };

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

// round returns what people send who don't type the last two digits: for "0.9931" that is "0.99" or "1".
export const round = (amount, coin) => {
  const least = whole(amount, PLACES[coin]) / 100n * 100n;
  return [least, least + 100n].map((units) => coins(units, PLACES[coin]));
};

// whole returns the amount in the smallest unit of something with so many decimals.
export const whole = (amount, decimals) => {
  const [before, part = ""] = amount.split(".");
  return BigInt(before + part.padEnd(decimals, "0"));
};

// tail returns the last two digits, or nothing if the amount has more digits than ours have.
export function tail(units, decimals, coin) {
  const step = 10n ** BigInt(decimals - PLACES[coin]);
  return units % step === 0n ? units / step % 100n : null;
}

// amountFor returns an amount like "0.9931" for one dollar, or nothing if there is no price. It's never
// more than what somebody chose, except for the smallest amounts of Bitcoin.
export async function amountFor(coin, dollars, env) {
  let units = BigInt(cents(dollars)) * 100n; // USDT and USDC are dollars
  if (SENSIBLE[coin]) {
    const price = await priceOf(coin, env);
    if (!price) return null;
    // Down to one that ends with 00. The price has 8 decimals here.
    const [top, bottom] = [BigInt(cents(dollars)) * 10n ** BigInt(PLACES[coin] + 8), 100n * whole(price, 8)];
    units = top / (bottom * 100n) * 100n;
    if (units < SENDABLE[coin]) units = SENDABLE[coin];
  }
  return coins(units - 100n + BigInt(1 + random(99)), PLACES[coin]);
}

// random returns a number from 0 to below n, each one as often as the others.
function random(n) {
  const [byte] = crypto.getRandomValues(new Uint8Array(1));
  return byte < 256 - 256 % n ? byte % n : random(n);
}

// The price in dollars, without a key:
//   - https://docs.cdp.coinbase.com/coinbase-app/track-apis/prices
//   - https://docs.kraken.com/api/docs/rest-api/get-ticker-information, "c" is the last trade
const PRICES = [
  async (coin) => JSON.parse(await ask(`https://api.coinbase.com/v2/prices/${coin.toUpperCase()}-USD/spot`)).data.amount,
  async (coin) => Object.values(JSON.parse(await ask(`https://api.kraken.com/0/public/Ticker?pair=${coin === "btc" ? "XBT" : coin.toUpperCase()}USD`)).result)[0].c[0],
];

async function priceOf(coin, env) {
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
