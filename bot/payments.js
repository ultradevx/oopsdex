// Finds the payments for the thank-you list, right when somebody sends a name (tea.js). The website
// finds them too, in Go (internal/gifts), and both follow the same rules: handbook.json has the
// contracts and the smallest amounts from there, and the tests of both read the same answers.
//
// A payment only counts when it is final. All sources are public, and none of them needs a key:
//   - portal.sqd.dev: https://docs.sqd.dev/en/portal/overview, for Solana and all networks like Ethereum
//   - api.trongrid.io: https://developers.tron.network/reference/get-trc20-transaction-info-by-account-address
//   - mempool.space: https://mempool.space/docs/api/rest, and blockstream.info is the same by Blockstream
import handbook from "./handbook.json" with { type: "json" };

const RULES = handbook.payments;
const CODE = new RegExp(RULES.code); // the "reference" of our QR code, see internal/gifts/solana.go
const WAIT = 8000; // milliseconds for one answer
const TOGETHER = 20_000; // for all answers of one search
const PAUSE = 10; // seconds until the next search for the same coin and network
const HOUR = 60 * 60, KEEP = 3 * 24 * HOUR; // seconds, like all times here
const PAGES = 12; // answers in one search
const SPAN = 500_000; // blocks in one question
const CACHE = "https://oopsdex-mcp.ultradevx.dev/tea/"; // nobody gets an answer at these addresses
const TRON_PAGE = 200; // the most that TronGrid gives at once

// Our addresses, the same as in website/donate.go. A test there compares them.
const WALLETS = {
  bitcoin: "bc1pc5zwwn6hna0wfe34m56gr77y5ww0hmdn9vt49kl0s0dpzfrl23ks3q4dgf",
  ethereum: "0xa99daea41a930b3bc5ca6846b8c79a12cfb799a5", // and all networks like it
  solana: "DVR8Wcfn3scPsPriXoZqadn3KU76WSdzQezAojXAgdcE",
  tron: "TFXz9hV2fpSLMAeroogTn6ShrgNkNWAVgS",
};

const kind = (network) => (RULES.datasets[network] ? "ethereum" : network);
const now = () => Math.floor(Date.now() / 1000);
const fail = (text) => { throw new Error(text); };

// payments returns { list, done }: the payments with this coin on this network since a time, the
// oldest first. done is false if the source is busy, or if there is more to read.
//
// Cloudflare keeps what we found for some days, at each of its locations. So the next search goes on
// from there, and somebody who asks again and again gets the same answer for ten seconds.
export async function payments(coin, network, since, env) {
  const address = WALLETS[kind(network)];
  const key = `${coin}/${network}/${address}`;
  let known = await remembered(key);
  if (known && known.since > since) known = null; // it starts too late
  if (known && known.time > now() - PAUSE) return known;

  if (!(await free(["bitcoin", "tron"].includes(network) ? network : "portal", env))) return { list: known?.list ?? [], done: false };

  const s = { network, address, coins: [coin], since: known?.since ?? since, now: now(), own: Object.values(WALLETS), next: known?.next ?? 0, list: [] };
  let done = true;
  try {
    await search(s);
  } catch (error) {
    console.error(`Failed to look for ${coin} on ${network}:`, error.message);
    done = false;
  }
  // Also after an error, everything before it is right.
  const list = (known?.list ?? []).filter((old) => !s.list.some(({ id }) => id === old.id)).concat(s.list)
    .filter((one) => one.time > s.now - KEEP - HOUR).sort((a, b) => a.time - b.time);
  const found = { list, done, next: s.next, since: s.since, time: s.now };
  await remember(key, found, KEEP);
  return found;
}

// remember keeps something in the cache of Cloudflare. It is no storage: it can go away at any time.
export async function remember(key, value, time) {
  const cache = await globalThis.caches?.open("tea");
  await cache?.put(CACHE + key, Response.json(value, { headers: { "Cache-Control": `max-age=${time}` } }));
}

export async function remembered(key) {
  const cache = await globalThis.caches?.open("tea");
  return (await cache?.match(CACHE + key))?.json();
}

// free says whether Oopsie may ask this source now. Only the settings of Cloudflare have this limit,
// so it is missing in the tests.
export const free = async (source, env) => !env.SOURCE_LIMIT || (await env.SOURCE_LIMIT.limit({ key: source })).success;

// search puts the payments into s.list, and into s.next where the next search goes on.
export async function search(s) {
  if (s.network === "tron") return readTron(s);
  if (s.network !== "bitcoin") return readPortal(s);
  try {
    await readBitcoin(s, "https://mempool.space/api/");
  } catch {
    await readBitcoin(s, "https://blockstream.info/api/");
  }
}

export async function ask(address, question) {
  const response = await fetch(address, {
    method: question ? "POST" : "GET",
    headers: { "User-Agent": "oopsdex-discord-bot", ...(question && { "Content-Type": "application/json" }) },
    body: question && JSON.stringify(question),
    signal: AbortSignal.timeout(WAIT),
  });
  if (response.status === 204) return null; // nothing new
  if (response.status !== 200) fail(`${new URL(address).host} said ${response.status}`);
  return response.text();
}

// A number is one in full. JavaScript can't read larger ones than 9007199254740991 exactly.
function number(value) {
  if (typeof value === "number" ? !Number.isSafeInteger(value) || value < 0 : !/^\d{1,80}$/.test(value)) fail("a payment has a wrong amount");
  return BigInt(value);
}

function hexNumber(text) {
  return /^0x[0-9a-f]{1,64}$/.test(text) ? BigInt(text) : fail("a payment has a wrong amount");
}

const rule = (s, coin) => RULES.coins[s.network][coin];
export const decimalsOf = (network, coin) => RULES.coins[network][coin].decimals;
export const smallestOf = (network, coin) => RULES.coins[network][coin].smallest;
const contracts = (s) => s.coins.map((coin) => rule(s, coin).contract).filter(Boolean);
const coinOf = (s, contract) => s.coins.find((coin) => contract && rule(s, coin).contract === contract);

// gifts checks the payments of one moment. One transaction can pay the same coin several times: that
// is one gift. Very small ones aren't gifts, but mostly spam.
function gifts(s, paid, time) {
  const sums = new Map();
  for (const one of paid) {
    const same = sums.get(`${one.id} ${one.coin}`);
    if (same) same.amount += one.amount;
    else sums.set(`${one.id} ${one.coin}`, { ...one });
  }
  if (sums.size === 0) return [];
  // A time in milliseconds is found here too.
  if (!Number.isSafeInteger(time) || time > s.now + 2 * HOUR || time < s.since - 365 * 24 * HOUR) fail(`a payment has a wrong time: ${time}`);
  if (time < s.since) return [];
  const [id, address] = [RULES.ids, RULES.addresses].map((patterns) => new RegExp(patterns[kind(s.network)]));
  return [...sums.values()].flatMap((one) => {
    if (!id.test(one.id)) fail("a transaction has a wrong id");
    const { decimals, smallest } = rule(s, one.coin);
    if (one.amount < BigInt(smallest)) return [];
    return [{ id: one.id, coin: one.coin, network: s.network, amount: coins(one.amount, decimals, 6), units: String(one.amount), from: address.test(one.from) && one.from !== RULES.nobody ? one.from : "", time, ...(one.code && { code: one.code }) }];
  });
}

// coins writes a number of the smallest units as coins, with at most so many decimals, and cuts the others.
export function coins(amount, decimals, most = decimals) {
  const digits = String(amount).padStart(decimals + 1, "0");
  const part = digits.slice(-decimals).slice(0, most).replace(/0+$/, "");
  return digits.slice(0, -decimals) + (part && `.${part}`);
}

// readBitcoin reads the payments from the newest to the last one that we know.
async function readBitcoin(s, source) {
  const newest = Number(/^\d{1,9}$/.exec((await ask(`${source}blocks/tip/height`)).trim())?.[0]);
  if (!(newest > RULES.blocks)) fail("the newest block has no number");
  const next = newest - RULES.blocks + 2; // the newest block itself is the first one that confirms a payment
  const found = [];
  const end = () => { s.list.push(...found); s.next = next; };
  let path = `address/${s.address}/txs/chain`;
  for (let page = 0, last = Infinity; page < PAGES; page++) {
    const list = JSON.parse(await ask(source + path));
    if (!Array.isArray(list)) fail("no list");
    for (const { txid, vin, vout, status } of list) {
      if (!status?.confirmed || !(status.block_height > 0) || status.block_height > last) fail("the payments have a wrong order");
      last = status.block_height;
      // The time of a block can be up to two hours wrong.
      if (last < s.next || status.block_time < s.since - 3 * HOUR) return end();
      if (last < next) found.push(...gifts(s, bitcoinPayments(s, txid, vin, vout), status.block_time));
    }
    if (list.length === 0) return end();
    path = `address/${s.address}/txs/chain/${list.at(-1).txid}`;
  }
  fail("too many payments at once");
}

// When we send something, the change comes back to us: that is no gift.
function bitcoinPayments(s, id, inputs, outputs) {
  if (!inputs?.length || inputs.some((one) => !one.prevout && !one.is_coinbase)) fail("a payment without a sender");
  if (inputs.some((one) => s.own.includes(one.prevout?.scriptpubkey_address))) return [];
  const from = inputs[0].prevout?.scriptpubkey_address;
  const paid = outputs.map((one) => ({ id, coin: "btc", from, to: one.scriptpubkey_address, amount: number(one.value) })).filter((one) => one.to === s.address);
  return paid.length > 0 ? paid : fail("a payment to somebody else");
}

// readTron reads the payments with USDT from the oldest to the newest. s.next is the time of the
// newest one in milliseconds. A search starts an hour before that, because TronGrid can write one down late.
async function readTron(s) {
  const [contract] = contracts(s);
  let first = s.since * 1000;
  if (s.next > 0) first = Math.max(first, s.next - HOUR * 1000);
  for (let page = 0; page < PAGES; page++) {
    const question = new URLSearchParams({ only_confirmed: true, only_to: true, contract_address: contract, limit: TRON_PAGE, order_by: "block_timestamp,asc", min_timestamp: first });
    const { success, data } = JSON.parse(await ask(`https://api.trongrid.io/v1/accounts/${s.address}/transactions/trc20?${question}`)) ?? {};
    if (!success || !Array.isArray(data)) fail("no list");
    let last = first;
    const found = [];
    for (const one of data) {
      if (!(one.block_timestamp >= last)) fail("the payments have a wrong order");
      last = one.block_timestamp;
      const coin = coinOf(s, one.token_info?.address);
      if (!coin || one.to !== s.address || one.token_info.decimals !== rule(s, coin).decimals) fail("a payment with another token, or to somebody else");
      if (one.type !== "Transfer" || s.own.includes(one.from)) continue; // an "Approval" only allows a payment
      found.push(...gifts(s, [{ id: one.transaction_id, coin, from: one.from, amount: number(one.value) }], Math.floor(last / 1000)));
    }
    // The next page has the last moment once more.
    s.list.push(...found.filter((one) => !s.list.some(({ id }) => id === one.id)));
    if (data.length > 0) s.next = last;
    if (data.length < TRON_PAGE) return;
    if (last === first) fail("too many payments at once");
    first = last;
  }
  fail("there is more to read");
}

// readPortal reads the blocks of a network. The Portal only gives final ones, and of those only the
// ones that fit the question, and the last one that it looked at.
async function readPortal(s) {
  const portal = `https://portal.sqd.dev/datasets/${s.network === "solana" ? "solana-mainnet" : RULES.datasets[s.network]}`;
  const [query, read] = s.network === "solana" ? [solanaQuery(s), readSolana] : [ethereumQuery(s), readEthereum];
  const end = Date.now() + TOGETHER;
  if (s.next === 0) {
    const first = JSON.parse(await ask(`${portal}/timestamps/${s.since}/block`))?.block_number;
    if (!(first > 0)) fail("no block to start with");
    s.next = first;
  }
  const newest = JSON.parse(await ask(`${portal}/finalized-head`))?.number;
  if (!(newest > 0)) fail("the newest block has no number");
  for (let page = 0; s.next <= newest; page++) {
    if (page === PAGES || Date.now() > end) fail("there is more to read");
    const text = await ask(`${portal}/finalized-stream`, { ...query, fromBlock: s.next, toBlock: Math.min(newest, s.next + SPAN - 1) });
    if (text === null) return;
    const found = [];
    let last = s.next - 1;
    for (const line of text.split("\n").filter((one) => one.trim())) {
      const block = JSON.parse(line);
      const height = block.header?.number;
      if (!(height > last && height <= newest)) fail(`block ${height} comes after block ${last}, and the newest one is ${newest}`);
      last = height;
      found.push(...read(block, s));
    }
    if (last < s.next) fail("an answer without a block");
    s.list.push(...found);
    s.next = last + 1;
  }
}

const yes = (...names) => Object.fromEntries(names.map((name) => [name, true]));
const topic = (address) => `0x${"0".repeat(24)}${address.slice(2)}`; // an address with 32 bytes

// ethereumQuery asks for the payments with tokens to our address. For ETH, it asks for the direct
// payments, and for those that come out of a contract, like a smart wallet.
function ethereumQuery(s) {
  const list = contracts(s);
  return {
    type: "evm",
    fields: {
      block: yes("number", "timestamp"),
      transaction: yes("transactionIndex", "hash", "from", "to", "value", "status"),
      log: yes("transactionIndex", "transactionHash", "address", "topics", "data"),
      trace: yes("transactionIndex", "traceAddress", "type", "error", "callCallType", "callFrom", "callTo", "callValue"),
    },
    ...(list.length > 0 && { logs: [{ address: list, topic0: [RULES.transfer], topic2: [topic(s.address)], transaction: true }] }),
    ...(s.coins.includes("eth") && {
      transactions: [{ to: [s.address] }],
      traces: [{ type: ["call"], callTo: [s.address], transaction: true, parents: true }],
    }),
  };
}

export function readEthereum(block, s) {
  const { transactions = [], logs = [], traces = [] } = block;
  // Without its transaction, nothing can be a gift. If we sent the transaction ourselves, for
  // example to change one coin into another, it isn't one either.
  const all = new Map();
  for (const one of transactions) {
    if (one.transactionIndex == null || one.status == null || !one.from) fail("a transaction isn't complete");
    all.set(one.transactionIndex, one);
  }
  const transaction = (index) => all.get(index) ?? fail("a payment without its transaction");
  const good = (one) => one.status === 1 && !s.own.includes(one.from);

  const paid = [];
  for (const { transactionIndex, transactionHash, address, topics, data } of logs) {
    const one = transaction(transactionIndex);
    const coin = coinOf(s, address);
    if (!coin || topics?.length !== 3 || topics[0] !== RULES.transfer || topics[2] !== topic(s.address) || transactionHash !== one.hash || !topics[1].startsWith(topic("0x"))) {
      fail("a payment with another token, or to somebody else");
    }
    const amount = hexNumber(data);
    const from = `0x${topics[1].slice(26)}`;
    if (good(one) && !s.own.includes(from)) paid.push({ id: one.hash, coin, from, amount });
  }
  if (s.coins.includes("eth")) {
    for (const one of transactions) {
      if (one.to !== s.address) continue;
      const amount = hexNumber(one.value);
      if (good(one) && amount > 0n) paid.push({ id: one.hash, coin: "eth", from: one.from, amount });
    }
    for (const call of traces) {
      if (call.transactionIndex == null || !call.traceAddress) fail("a call isn't complete");
      const { callType, from, to, value } = call.action ?? {};
      // The direct payment is there too, with an empty place. We have it already.
      if (call.traceAddress.length === 0 || call.type !== "call" || callType !== "call" || to !== s.address) continue;
      const one = transaction(call.transactionIndex);
      const amount = hexNumber(value);
      if (good(one) && amount > 0n && !s.own.includes(from) && worked(call, traces)) paid.push({ id: one.hash, coin: "eth", from, amount });
    }
  }
  return gifts(s, paid, block.header.timestamp);
}

// worked says whether neither this call nor one around it failed. If one of them fails, the money
// goes back, also when the transaction itself is good.
function worked(call, all) {
  if (call.error != null) return false;
  for (let i = 0; i < call.traceAddress.length; i++) {
    const place = String(call.traceAddress.slice(0, i));
    const around = all.find((one) => one.transactionIndex === call.transactionIndex && one.traceAddress && String(one.traceAddress) === place);
    if (!around) fail("a call without the ones around it");
    if (around.error != null) return false;
  }
  return true;
}

// solanaQuery asks for each transaction that changes how much we have. Tokens aren't at our address
// itself, but in accounts that belong to it, so the owner of the account counts.
function solanaQuery(s) {
  const list = contracts(s);
  return {
    type: "solana",
    fields: {
      block: yes("number", "timestamp"),
      transaction: yes("transactionIndex", "signatures", "accountKeys", "numRequiredSignatures", "err"),
      balance: yes("transactionIndex", "account", "pre", "post"),
      tokenBalance: yes("transactionIndex", "account", "preMint", "postMint", "preOwner", "postOwner", "preAmount", "postAmount", "postDecimals"),
    },
    ...(list.length > 0 && { tokenBalances: [{ postOwner: [s.address], postMint: list, transaction: true }] }),
    ...(s.coins.includes("sol") && { balances: [{ account: [s.address], transaction: true }] }),
  };
}

export function readSolana({ header, transactions = [], balances = [], tokenBalances = [] }, s) {
  const all = new Map();
  for (const one of transactions) {
    const { transactionIndex, signatures, accountKeys, numRequiredSignatures: signers, err } = one;
    if (transactionIndex == null || !signatures?.length || !(signers >= 1) || !(accountKeys?.length >= signers) || err === undefined) fail("a transaction isn't complete");
    all.set(transactionIndex, one);
  }
  const paid = [];
  const add = (index, coin, before, after) => {
    const { signatures, accountKeys, numRequiredSignatures: signers, err } = all.get(index) ?? fail("a payment without its transaction");
    // What we signed ourselves is no gift, for example when we change one coin into another.
    if (err !== null || accountKeys.slice(0, signers).some((one) => s.own.includes(one))) return;
    // If more people signed it, we can't be sure whose money it is.
    paid.push({ id: signatures[0], coin, from: signers === 1 ? accountKeys[0] : "", amount: number(after) - number(before), code: accountKeys.slice(signers).find((one) => CODE.test(one)) });
  };
  for (const one of balances) {
    if (one.account !== s.address || !s.coins.includes("sol")) fail("a payment to somebody else");
    add(one.transactionIndex, "sol", one.pre, one.post);
  }
  for (const one of tokenBalances) {
    const coin = coinOf(s, one.postMint);
    if (!coin || one.postOwner !== s.address || one.postAmount == null || one.postDecimals !== rule(s, coin).decimals) fail("a payment with another token, or to somebody else");
    if (one.preAmount != null) {
      if (one.preMint !== one.postMint) fail("an account changed its token");
      if (one.preOwner !== s.address) continue; // somebody gave us a whole account. That is no normal payment
    }
    add(one.transactionIndex, coin, one.preAmount ?? 0, one.postAmount);
  }
  return gifts(s, paid, header.timestamp);
}
