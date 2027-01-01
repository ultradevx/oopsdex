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
	Explorers map[string]string              `json:"explorers"`
	Drinks    []Drink                        `json:"drinks"`
}

// A CoinRule is a coin on one network.
type CoinRule struct {
	Contract string `json:"contract"` // empty for the network's own coin
	Decimals int    `json:"decimals"`
	Smallest string `json:"smallest"` // what a payment must have at least, in the smallest unit
}

// Explorers are public pages that show each payment of a network, by its ID. The one of Solana is from Solana
// itself, and the others are the best known ones. The page donate/ and our bot link to them.
var Explorers = map[string]string{
	"bitcoin":  "https://mempool.space/tx/",
	"ethereum": "https://etherscan.io/tx/",
	"base":     "https://basescan.org/tx/",
	"arbitrum": "https://arbiscan.io/tx/",
	"polygon":  "https://polygonscan.com/tx/",
	"bnb":      "https://bscscan.com/tx/",
	"solana":   "https://explorer.solana.com/tx/",
	"tron":     "https://tronscan.org/#/transaction/",
}

// A Drink is one of the teas to choose on the page donate/. People can also type another amount.
type Drink struct {
	Price string `json:"price"` // in dollars
	Cup   string `json:"cup"`   // its drawing. The names are in donate.html, for the translations, and in bot/thanks.js
}

// Drinks are the choices, the cheapest one first.
var Drinks = []Drink{{"2.50", "cup"}, {"5", "tray"}, {"7.50", "mug"}, {"10", "teapot"}}

// TheRules returns the rules of this package.
func TheRules() Rules {
	r := Rules{map[string]map[string]CoinRule{}, datasets, map[string]string{}, map[string]string{}, transfer, nobody, codeOf, blocks, behind, Explorers, Drinks}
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
