// Finds the payments for the thank-you list, right when somebody sends a name (tea.js). The website
// finds them too, in Go (internal/gifts), and both follow the same rules: handbook.json has the
// contracts and the smallest amounts from there, and the tests of both read the same answers.
//
// A payment only counts when it is final. All sources are public, and none of them needs a key:
//   - api.mainnet-beta.solana.com: https://solana.com/docs/rpc/http, for Solana, and its limits are in
//     https://solana.com/docs/references/clusters. solana-rpc.publicnode.com is the same by PublicNode:
//     https://solana.publicnode.com
//   - portal.sqd.dev: https://docs.sqd.dev/en/portal/overview, for all networks like Ethereum, and for
//     Solana when both don't work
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
const BUSY = [429, 503, 529]; // the Portal is overloaded, and the next try often works
const TRIES = 4; // for each question
const AGAIN = 750; // milliseconds before the second try, and more before the next ones
const RPC = ["https://api.mainnet-beta.solana.com", "https://solana-rpc.publicnode.com"]; // the second one if the first one refuses Cloudflare
const RPC_PAUSE = 100; // milliseconds between two questions
const RPC_PAGE = 1000; // the most that getSignaturesForAddress gives at once
const RPC_MOST = 10; // transactions in one search
const QUESTIONS = 36; // in one search with several sources, because Cloudflare allows a worker 50 in all, and tea.js needs up to 10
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
const sleep = (time) => new Promise((done) => { setTimeout(done, time); });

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

  if (!(await free(["bitcoin", "tron", "solana"].includes(network) ? network : "portal", env))) return { list: known?.list ?? [], done: false };

  const s = { network, address, coins: [coin], since: known?.since ?? since, now: now(), own: Object.values(WALLETS), next: known?.next ?? 0, list: [], free: (source) => free(source, env) };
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
  Object.assign(s, { end: Date.now() + TOGETHER, asked: 0 });
  if (s.network === "tron") return readTron(s);
  if (s.network === "solana") return readSolanas(s);
  if (s.network !== "bitcoin") return readPortal(s);
  try {
    await readBitcoin(s, "https://mempool.space/api/");
  } catch {
    await readBitcoin(s, "https://blockstream.info/api/");
  }
}

const MORE = new Error("there is more to read"); // no problem of the source: the next search goes on there

// left counts a question, and returns how many milliseconds are left for its answer.
function left(s) {
  const time = s.end - Date.now();
  if (time <= 0 || s.asked++ >= QUESTIONS) throw MORE;
  return time;
}

// readSolanas asks one source after the other. Each one goes on where the last one stopped.
async function readSolanas(s) {
  const problems = [];
  for (const source of RPC) {
    try {
      await readRpc(s, source);
      return;
    } catch (error) {
      if (error === MORE) throw error;
      problems.push(error.message);
    }
  }
  try {
    if (s.free && !(await s.free("portal"))) fail("portal.sqd.dev has too many questions");
    await readPortal(s);
  } catch (error) {
    fail([...problems, error.message].join(", "));
  }
}

// add leaves out what another source or the last search found already.
const add = (s, found) => s.list.push(...found.filter((one) => !s.list.some(({ id, coin }) => id === one.id && coin === one.coin)));

// ask returns the answer as a text. With blocks, one that takes too long is good too: the Portal writes one
// block in each line, the oldest first, so the lines that are complete count.
export async function ask(address, question, wait = WAIT, blocks = false) {
  const response = await fetch(address, {
    method: question ? "POST" : "GET",
    headers: { "User-Agent": "oopsdex-discord-bot", ...(question && { "Content-Type": "application/json" }) },
    body: question && JSON.stringify(question),
    signal: AbortSignal.timeout(wait),
  });
  if (response.status === 204) return null; // nothing new
  if (response.status !== 200) throw Object.assign(new Error(`${new URL(address).host} said ${response.status}`), { status: response.status });
  if (!blocks) return response.text();
  let text = "";
  const decoder = new TextDecoder();
  try {
    for await (const part of response.body) text += decoder.decode(part, { stream: true });
  } catch (error) {
    text = text.slice(0, text.lastIndexOf("\n") + 1);
    if (!text) throw error;
  }
  return text;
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
    add(s, found); // the next page has the last moment once more
    if (data.length > 0) s.next = last;
    if (data.length < TRON_PAGE) return;
    if (last === first) fail("too many payments at once");
    first = last;
  }
  fail("there is more to read");
}

// readRpc reads the payments with Solana's own JSON-RPC, like readRPC in internal/gifts/rpc.go: see there
// why each step is needed. s.next means the same as for the Portal, a slot, and every slot before it is done.
//
// It doesn't look for an account that we closed after a payment. Only the website does that.
export async function readRpc(s, source) {
  let first = true;
  const call = async (method, ...params) => {
    if (!first) await sleep(RPC_PAUSE);
    first = false;
    const { result, error } = JSON.parse(await ask(source, { jsonrpc: "2.0", id: 1, method, params }, Math.min(WAIT, left(s)))) ?? {};
    if (error || result == null) fail(`${new URL(source).host} said ${error ? `error ${error.code}` : "nothing"} to ${method}`);
    return result;
  };
  const newest = await call("getSlot", { commitment: "finalized" });
  if (!(Number.isSafeInteger(newest) && newest > RULES.behind)) fail("the newest slot has no number");
  const known = newest - RULES.behind; // every computer of this source must know so much
  const from = s.next; // where this search starts

  const addresses = s.coins.includes("sol") ? [s.address] : [];
  for (const mint of contracts(s)) {
    const { context, value } = await call("getTokenAccountsByOwner", s.address, { mint }, { encoding: "jsonParsed", commitment: "finalized", minContextSlot: known });
    if (!Array.isArray(value) || !(context?.slot >= known)) fail("the list of our accounts isn't complete");
    for (const { pubkey, account } of value) {
      const info = account?.data?.parsed?.info;
      if (info?.mint !== mint || info.owner !== s.address || !new RegExp(RULES.addresses.solana).test(pubkey)) fail("an account with another token, or of somebody else");
      addresses.push(pubkey);
    }
  }

  // complete makes sure that a history ends because there was nothing before, and not because this
  // server forgot it.
  let whole = false;
  const complete = async () => {
    if (whole) return;
    const slot = await call("getFirstAvailableBlock");
    if (!(Number.isSafeInteger(slot) && slot >= 0)) fail("the first slot has no number");
    if (slot > 0 && from === 0) {
      const time = await call("getBlockTime", slot);
      whole = time > 0 && time < s.since;
    } else whole = slot <= from;
    if (!whole) fail(`${new URL(source).host} knows nothing before slot ${slot}`);
  };

  const all = new Map(); // the slots of the transactions, by ID
  const done = new Set();
  // read asks for one transaction, and returns our account if it made one: that has nothing before.
  const read = async (signature, slot) => {
    if (done.has(signature)) return null;
    // Without version 1, the answer is only an error for some transactions since September 2026.
    const one = await call("getTransaction", signature, { commitment: "finalized", encoding: "jsonParsed", maxSupportedTransactionVersion: 1 });
    const { made, ...block } = blockOf(one, signature, slot, s);
    add(s, readSolana(block, s));
    done.add(signature);
    return made;
  };
  const id = new RegExp(RULES.ids.solana);
  const history = async (address) => {
    let before, last = Infinity;
    for (let page = 0; page < PAGES; page++) {
      const list = await call("getSignaturesForAddress", address, { commitment: "finalized", limit: Math.min(2 ** Math.max(page - 1, 0), RPC_PAGE), minContextSlot: known, ...(before && { before }) });
      if (!Array.isArray(list)) fail("no list");
      for (const { signature, slot, blockTime, err, confirmationStatus } of list) {
        if (!id.test(signature) || !(Number.isSafeInteger(slot) && slot > 0) || err === undefined || confirmationStatus !== "finalized") fail("a transaction in the history isn't complete");
        if (slot > last) fail("the history has a wrong order");
        last = slot;
        if (slot < from || (blockTime != null && blockTime < s.since)) return;
        if (err === null) all.set(signature, slot); // a failed one is no gift
      }
      if (list.length === 0) return complete(); // a page can have less than the limit
      const oldest = list.at(-1);
      if (page < 3 && oldest.err === null && (await read(oldest.signature, oldest.slot)) === address) return;
      before = oldest.signature;
    }
    fail("too many payments at once");
  };
  for (const address of addresses) await history(address);

  // From the oldest to the newest, so that everything before a problem is done.
  const end = Math.max(from, known + 1);
  for (const [signature, slot] of [...all].sort((a, b) => a[1] - b[1])) {
    s.next = Math.max(from, Math.min(end, slot));
    if (done.size === RPC_MOST && !done.has(signature)) throw MORE;
    await read(signature, slot);
  }
  s.next = end;
}

// blockOf writes a transaction of the RPC like the Portal does, so that both follow the same rules.
function blockOf({ slot, blockTime, meta, transaction }, id, wanted, s) {
  const { signatures, message } = transaction ?? {};
  const keys = message?.accountKeys, { err, preBalances, postBalances, preTokenBalances, postTokenBalances } = meta ?? {};
  if (slot !== wanted || blockTime == null || signatures?.[0] !== id || !Array.isArray(keys) || preBalances?.length !== keys.length || postBalances?.length !== keys.length
    || !Array.isArray(preTokenBalances) || !Array.isArray(postTokenBalances)) fail("a transaction isn't complete");
  const signers = keys.filter((one) => one.signer).length;
  if (!keys.slice(0, signers).every((one) => one.signer)) fail("those who sign a transaction don't come first");
  for (const { accountIndex, mint, owner, uiTokenAmount } of [...preTokenBalances, ...postTokenBalances]) {
    if (!keys[accountIndex] || !mint || !owner || uiTokenAmount?.amount == null) fail("a token isn't complete");
  }
  // Like in solanaQuery: only our tokens, in our accounts.
  const ours = postTokenBalances.filter((one) => coinOf(s, one.mint) && one.owner === s.address);
  const before = ({ accountIndex }) => preTokenBalances.find((one) => one.accountIndex === accountIndex);
  const made = err === null && ours.find((one) => !before(one) && preBalances[one.accountIndex] === 0);
  return {
    made: made ? keys[made.accountIndex].pubkey : null,
    header: { timestamp: blockTime },
    transactions: [{ transactionIndex: 0, signatures, accountKeys: keys.map((one) => one.pubkey), numRequiredSignatures: signers, err }],
    balances: s.coins.includes("sol") ? keys.flatMap(({ pubkey }, i) => (pubkey === s.address ? [{ transactionIndex: 0, account: pubkey, pre: preBalances[i], post: postBalances[i] }] : [])) : [],
    tokenBalances: ours.map((one) => {
      const was = before(one), { mint, owner, uiTokenAmount } = one;
      return { transactionIndex: 0, preMint: was?.mint, postMint: mint, preOwner: was?.owner, postOwner: owner, preAmount: was?.uiTokenAmount.amount, postAmount: uiTokenAmount.amount, postDecimals: uiTokenAmount.decimals };
    }),
  };
}

// readPortal reads the blocks of a network. The Portal only gives final ones, and of those only the
// ones that fit the question, and the last one that it looked at. What the good answers said stays, also
// when a later one is an error.
async function readPortal(s) {
  const portal = `https://portal.sqd.dev/datasets/${s.network === "solana" ? "solana-mainnet" : RULES.datasets[s.network]}`;
  const [query, read] = s.network === "solana" ? [solanaQuery(s), readSolana] : [ethereumQuery(s), readEthereum];
  const ask = (path, question) => askAgain(s, portal + path, question);
  if (s.next === 0) {
    const first = JSON.parse(await ask(`/timestamps/${s.since}/block`))?.block_number;
    if (!(first > 0)) fail("no block to start with");
    s.next = first;
  }
  const newest = JSON.parse(await ask("/finalized-head"))?.number;
  if (!(newest > 0)) fail("the newest block has no number");
  for (let page = 0; s.next <= newest; page++) {
    if (page === PAGES || Date.now() > s.end) throw MORE;
    const text = await ask("/finalized-stream", { ...query, fromBlock: s.next, toBlock: Math.min(newest, s.next + SPAN - 1) });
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
    add(s, found);
    s.next = last + 1;
  }
}

// askAgain asks the Portal, and tries it again when it is busy, if there is time.
async function askAgain(s, address, question) {
  for (let attempt = 1; ; attempt++) {
    const time = Math.min(WAIT, left(s));
    try {
      return await ask(address, question, time, Boolean(question));
    } catch (error) {
      if (!(BUSY.includes(error.status) || error.name === "TimeoutError") || attempt === TRIES || Date.now() + attempt * AGAIN > s.end) throw error;
      await sleep(attempt * AGAIN);
    }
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
