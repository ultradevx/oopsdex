package gifts

// Rules is what our bot (bot/payments.js) needs to read the payments like this package does. bot/export.go
// writes it for the bot, so nobody has to change a contract or a smallest amount in two places.
type Rules struct {
	Coins     map[string]map[string]CoinRule `json:"coins"`    // by network and coin
	Datasets  map[string]string              `json:"datasets"` // of the Portal
	Addresses map[string]string              `json:"addresses"`
	IDs       map[string]string              `json:"ids"`
	Transfer  string                         `json:"transfer"`
	Nobody    string                         `json:"nobody"`
	Code      string                         `json:"code"`   // see codeOf
	Blocks    int                            `json:"blocks"` // see readBitcoin
	Behind    int                            `json:"behind"` // see readRPC
}

// A CoinRule is a coin on one network.
type CoinRule struct {
	Contract string `json:"contract"` // empty for the network's own coin
	Decimals int    `json:"decimals"`
	Smallest string `json:"smallest"` // what a payment must have at least, in the smallest unit
}

// TheRules returns the rules of this package.
func TheRules() Rules {
	r := Rules{map[string]map[string]CoinRule{}, datasets, map[string]string{}, map[string]string{}, transfer, nobody, codeOf, blocks, behind}
	for network, coins := range tokens {
		r.Coins[network] = map[string]CoinRule{}
		for coin, t := range coins {
			r.Coins[network][coin] = CoinRule{t.contract, t.decimals, smallest(coin, t.decimals).String()}
		}
	}
	for kind := range addresses {
		r.Addresses[kind], r.IDs[kind] = addresses[kind].String(), ids[kind].String()
	}
	return r
}
