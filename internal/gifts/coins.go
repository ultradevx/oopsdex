package gifts

import "math/big"

// A token is a coin on one network.
type token struct {
	contract string // empty for the network's own coin
	decimals int
}

// tokens are the only coins that count. Everybody can make a token with the name "USDT" and send
// it to us, so the contract decides, and never the name. The addresses are from the companies that
// make the coins:
//
//   - USDC: https://developers.circle.com/stablecoins/usdc-contract-addresses
//   - USDT: https://tether.to/en/supported-protocols/, for Tron also https://tron.network/usdt/,
//     for Arbitrum https://docs.usdt0.to/technical-documentation/deployments, and for Polygon
//     https://usdt0.to/ecosystem/polygon
//   - On BNB Chain, neither of the two makes a coin. People use the ones that Binance makes there,
//     with 18 decimals. BNB Chain lists them in https://github.com/bnb-chain/mpp-sdk (curated.ts),
//     and https://bscscan.com/tokens/label/binance-pegged too.
//
// Compare each letter before you change one.
var tokens = map[string]map[string]token{
	"bitcoin": {"btc": {"", 8}},
	"ethereum": {
		"eth":  {"", 18},
		"usdt": {"0xdac17f958d2ee523a2206206994597c13d831ec7", 6},
		"usdc": {"0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48", 6},
	},
	"base": {
		"eth":  {"", 18},
		"usdc": {"0x833589fcd6edb6e08f4c7c32d4f71b54bda02913", 6},
	},
	"arbitrum": {
		"eth":  {"", 18},
		"usdt": {"0xfd086bc7cd5c481dcc9c85ebe478a1c0b69fcbb9", 6},
		"usdc": {"0xaf88d065e77c8cc2239327c5edb3a432268e5831", 6},
	},
	"polygon": {
		"usdt": {"0xc2132d05d31c914a87c6611c10748aeb04b58e8f", 6},
		"usdc": {"0x3c499c542cef5e3811e1192ce70d8cc03d5c3359", 6},
	},
	"bnb": {
		"usdt": {"0x55d398326f99059ff775485246999027b3197955", 18},
		"usdc": {"0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d", 18},
	},
	"solana": {
		"sol":  {"", 9},
		"usdt": {"Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", 6},
		"usdc": {"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", 6},
	},
	"tron": {"usdt": {"TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t", 6}},
}

// Knows says whether Find can read the payments of this coin on this network.
func Knows(network, coin string) bool {
	_, ok := tokens[network][coin]
	return ok
}

// Contract returns the address of a token, or nothing if the coin is the network's own one.
func Contract(network, coin string) string { return tokens[network][coin].contract }

// Decimals says how many digits a coin has after the dot. The same coin can have others on another network.
func Decimals(network, coin string) int { return tokens[network][coin].decimals }

// least is what a payment must have at least, in millionths of a coin. A tea starts at 10 cents
// (website/donate.go), and our bot asks for a little less. The three with a price are lower, because
// their price can go up.
var least = map[string]int64{"btc": 1, "eth": 10, "sol": 200, "usdt": 80_000, "usdc": 80_000}

// smallest is the same in the smallest unit of the coin.
func smallest(coin string, decimals int) *big.Int {
	return new(big.Int).Mul(big.NewInt(least[coin]), power(decimals-6))
}

// coinOf finds the coin of a contract. Without one, it is a token that we didn't ask for.
func (s search) coinOf(contract string) (string, bool) {
	for _, c := range s.Coins {
		if t := tokens[s.Network][c]; t.contract != "" && t.contract == contract {
			return c, true
		}
	}
	return "", false
}

// contracts are those of the coins that we look for.
func (s search) contracts() []string {
	var out []string
	for _, c := range s.Coins {
		if t := tokens[s.Network][c]; t.contract != "" {
			out = append(out, t.contract)
		}
	}
	return out
}
