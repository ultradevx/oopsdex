// What an amount looks like, and which tea it buys. The page donate/ (static/teas.js) and our bot
// (thanks.js) use it. website/thanks.go has the same rules for the build, and tests compare them.
export const stable = (coin) => coin === "usdt" || coin === "usdc"; // always worth about one dollar

// much is an amount without the last digits that belong to one person: 2.493172 USDT was a tea for 2.5.
export const much = (coin, amount) => (stable(coin) && amount.includes(".") ? String(Math.ceil(Number(amount) * 100 - 1e-6) / 100) : amount);

// cupOf returns the largest tea that somebody can buy for these dollars. An exact amount is up to one cent
// below the price. drinks are like { price: "2.50", cup: "cup" }, the cheapest one first.
export const cupOf = (dollars, drinks) => (drinks.findLast(({ price }) => dollars > Number(price) - 0.01) ?? drinks[0]).cup;
