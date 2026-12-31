// How the page pay/ asks a wallet for one payment, and the link that opens a page inside of OKX.

// okxLink opens a page in the browser of the OKX app. Without the app, it shows where to get it. Each address
// is a part of the next one, so both need encodeURIComponent:
// https://web3.okx.com/build/docs/waas/app-universal-link
export const okxLink = (page) => `https://web3.okx.com/download?deeplink=${encodeURIComponent(`okx://wallet/dapp/url?dappUrl=${encodeURIComponent(page)}`)}`;

// The page asks for nothing below or above these. For USDT and USDC, they are dollars.
export const LIMITS = { usdt: ["0.08", "1000"], usdc: ["0.08", "1000"], eth: ["0.00001", "1"] };

// units turns "0.25" into the smallest units of a coin. It never rounds: if the text isn't exactly such a
// number, or has more digits than the coin, it returns null.
function units(text, decimals) {
  const [, whole, part = ""] = /^(0|[1-9]\d{0,3})(?:\.(\d+))?$/.exec(text) ?? [];
  return whole && part.length <= decimals ? BigInt(whole + part.padEnd(decimals, "0")) : null;
}

// allowed returns the units of an amount, or null if the page may not ask for it.
export function allowed(coin, amount, decimals) {
  const [least, most] = LIMITS[coin].map((limit) => units(limit, decimals));
  const wanted = units(amount, decimals);
  return wanted !== null && wanted >= least && wanted <= most ? wanted : null;
}

const hex = (number) => `0x${number.toString(16)}`;
const ADDRESS = /^0x[0-9a-f]{40}$/i;

// transaction is the payment for the wallet. A token like USDT moves when its contract gets
// transfer(address,uint256): https://eips.ethereum.org/EIPS/eip-20#transfer. Those are the first 4 bytes, and then
// 32 bytes for each of the two. The contract itself gets no money. Only ETH has null in place of a contract.
function transaction({ to, token, units }, from) {
  if (!ADDRESS.test(to) || (token !== null && !ADDRESS.test(token))) throw new Error("this isn't an address");
  if (token === null) return { from, to, value: hex(units), data: "0x" };
  const word = (digits) => digits.padStart(64, "0");
  return { from, to: token, value: "0x0", data: `0xa9059cbb${word(to.slice(2))}${word(units.toString(16))}` };
}

// ask asks the wallet for one payment, and says how it went:
//
//   - "sent": the wallet sent it
//   - "no": somebody said no
//   - "waits": the wallet still has another question open
//   - "network": the wallet didn't change to the right network
//   - "money": there isn't enough of it
//   - "failed": something else, and nothing was sent
//   - "unsure": something else, but maybe it was sent
//
// The methods in here are the only ones that this page uses. None of them signs a message, or allows
// somebody to take money later. It calls asking right before the payment itself.
export async function ask(wallet, pay, asking = () => {}) {
  const call = (method, ...params) => wallet.request({ method, params }); // https://eips.ethereum.org/EIPS/eip-1193
  const right = async () => BigInt(await call("eth_chainId")) === BigInt(pay.chain);
  let otherwise = "failed";
  try {
    const [from] = await call("eth_requestAccounts");
    if (!ADDRESS.test(from)) return "failed";
    const payment = transaction(pay, from);
    if (!(await right())) {
      otherwise = "network";
      await call("wallet_switchEthereumChain", { chainId: hex(BigInt(pay.chain)) });
      if (!(await right())) return "network"; // some wallets say yes and stay where they are
    }
    otherwise = "unsure";
    asking();
    return /^0x[0-9a-f]{64}$/i.test(await call("eth_sendTransaction", payment)) ? "sent" : "unsure";
  } catch (error) {
    return reason(error) ?? otherwise;
  }
}

// reason knows the errors that all wallets have. Some put the real one into another one.
function reason(error) {
  const all = [error, error?.data, error?.data?.originalError];
  const text = all.map((one) => (typeof one === "string" ? one : one?.message)).join("\n");
  const code = (number) => all.some((one) => one?.code === number);
  if (code(4001) || /user (rejected|denied|cancel)/i.test(text)) return "no";
  if (code(-32002)) return "waits";
  if (/insufficient|not enough|exceeds (the )?balance/i.test(text)) return "money";
}
