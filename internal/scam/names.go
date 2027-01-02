package scam

import (
	"slices"
	"strings"
)

// A name is a company that criminals like to imitate.
type name struct {
	Name  string   `json:"name"`
	Words []string `json:"words"`         // how it looks in an address, in small letters
	Own   []string `json:"own,omitempty"` // the sites that belong to it
	// Everywhere says that it has a site in many countries, like amazon.de.
	Everywhere bool `json:"everywhere,omitempty"`
	// Alone says that the word is a normal word too, or a part of one. Then only the whole word between the dots and
	// dashes counts, like in apple-id.top, and not pineapple.com.
	Alone bool `json:"alone,omitempty"`
	// Near says that no normal word is nearly the same. So one wrong letter is enough, like in netfllx.com.
	Near bool `json:"near,omitempty"`
}

// names is only for a first look. A company that isn't here can be imitated too, and then the other signs count.
var names = []name{
	{Name: "PayPal", Words: []string{"paypal"}, Own: []string{"paypal.com", "paypal.me", "paypalobjects.com", "paypal-community.com"}, Everywhere: true, Near: true},
	{Name: "Amazon", Words: []string{"amazon"}, Own: []string{"amzn.to", "amzn.eu", "a.co", "amazonaws.com", "amazon.jobs"}, Everywhere: true, Alone: true, Near: true},
	{Name: "Apple", Words: []string{"apple", "icloud", "appleid", "itunes"}, Own: []string{"apple.com", "icloud.com", "me.com", "mac.com", "apple.co", "apple.news", "itunes.com"}, Alone: true},
	{Name: "Microsoft", Words: []string{"microsoft", "office365", "outlook", "onedrive"}, Own: []string{"microsoft.com", "live.com", "outlook.com", "office.com", "office365.com", "microsoftonline.com", "windows.com", "aka.ms", "1drv.ms", "sharepoint.com", "onedrive.com", "msn.com", "hotmail.com", "azure.com", "visualstudio.com", "skype.com", "cloud.microsoft"}, Near: true},
	{Name: "Google", Words: []string{"google", "gmail", "youtube"}, Own: []string{"gmail.com", "youtube.com", "youtu.be", "goo.gl", "g.co", "forms.gle", "googleusercontent.com", "googleapis.com", "withgoogle.com", "googlemail.com", "blog.google", "about.google", "android.com"}, Everywhere: true},
	{Name: "Facebook", Words: []string{"facebook"}, Own: []string{"facebook.com", "fb.com", "fb.me", "messenger.com", "m.me", "facebookmail.com", "meta.com", "fb.watch"}, Near: true},
	{Name: "Meta", Words: []string{"meta"}, Own: []string{"meta.com", "facebook.com", "fb.com", "instagram.com", "whatsapp.com", "metamail.com", "facebookmail.com", "oculus.com"}, Alone: true},
	{Name: "Instagram", Words: []string{"instagram"}, Own: []string{"instagram.com", "ig.me", "instagr.am"}, Near: true},
	{Name: "WhatsApp", Words: []string{"whatsapp"}, Own: []string{"whatsapp.com", "wa.me", "whatsapp.net"}, Near: true},
	{Name: "Telegram", Words: []string{"telegram"}, Own: []string{"telegram.org", "t.me", "telegram.me", "telegram.dog"}, Alone: true},
	{Name: "TikTok", Words: []string{"tiktok"}, Own: []string{"tiktok.com", "tiktokv.com", "tiktokcdn.com"}, Near: true},
	{Name: "Snapchat", Words: []string{"snapchat"}, Own: []string{"snapchat.com", "snap.com"}, Near: true},
	{Name: "Discord", Words: []string{"discord", "discordapp"}, Own: []string{"discord.com", "discord.gg", "discordapp.com", "discordapp.net", "discord.media", "discord.gift", "discord.new"}, Alone: true},
	{Name: "Steam", Words: []string{"steam", "steamcommunity", "steampowered"}, Own: []string{"steampowered.com", "steamcommunity.com", "steamgames.com", "s.team", "steamstatic.com"}, Alone: true},
	{Name: "Roblox", Words: []string{"roblox"}, Own: []string{"roblox.com", "rbxcdn.com"}, Near: true},
	{Name: "Netflix", Words: []string{"netflix"}, Own: []string{"netflix.com", "netflix.net"}, Near: true},
	{Name: "Spotify", Words: []string{"spotify"}, Own: []string{"spotify.com", "spotify.link", "spotify.design", "scdn.co"}, Near: true},
	{Name: "LinkedIn", Words: []string{"linkedin"}, Own: []string{"linkedin.com", "lnkd.in"}, Near: true},
	{Name: "eBay", Words: []string{"ebay"}, Everywhere: true, Alone: true},
	{Name: "Booking.com", Words: []string{"booking"}, Own: []string{"booking.com"}, Alone: true},
	{Name: "Airbnb", Words: []string{"airbnb"}, Everywhere: true, Near: true},
	{Name: "AliExpress", Words: []string{"aliexpress"}, Own: []string{"aliexpress.com", "aliexpress.us", "aliexpress.ru"}, Near: true},
	{Name: "DHL", Words: []string{"dhl"}, Own: []string{"dhl.com", "dhlparcel.nl", "dhlparcel.co.uk", "dhlecommerce.com"}, Everywhere: true, Alone: true},
	{Name: "FedEx", Words: []string{"fedex"}, Own: []string{"fedex.com"}, Alone: true},
	{Name: "UPS", Words: []string{"ups"}, Own: []string{"ups.com"}, Alone: true},
	{Name: "USPS", Words: []string{"usps"}, Own: []string{"usps.com", "usps.gov"}, Alone: true},
	{Name: "DPD", Words: []string{"dpd"}, Own: []string{"dpd.com", "dpdgroup.com"}, Everywhere: true, Alone: true},
	{Name: "Royal Mail", Words: []string{"royalmail"}, Own: []string{"royalmail.com", "parcelforce.com"}, Near: true},
	{Name: "Evri", Words: []string{"evri"}, Own: []string{"evri.com"}, Alone: true},
	{Name: "Aramex", Words: []string{"aramex"}, Own: []string{"aramex.com", "aramex.net"}, Near: true},
	{Name: "Binance", Words: []string{"binance"}, Own: []string{"binance.com", "binance.us", "binance.org", "bnbchain.org"}},
	{Name: "Coinbase", Words: []string{"coinbase"}, Own: []string{"coinbase.com", "cb.me"}, Near: true},
	{Name: "MetaMask", Words: []string{"metamask"}, Own: []string{"metamask.io", "metamask.app.link"}, Near: true},
	{Name: "Ledger", Words: []string{"ledger"}, Own: []string{"ledger.com"}, Alone: true},
	{Name: "Trust Wallet", Words: []string{"trustwallet"}, Own: []string{"trustwallet.com"}, Near: true},
	{Name: "Visa", Words: []string{"visa"}, Own: []string{"visa.com"}, Everywhere: true, Alone: true},
	{Name: "Mastercard", Words: []string{"mastercard"}, Own: []string{"mastercard.com", "mastercard.us"}, Everywhere: true, Near: true},
	{Name: "Revolut", Words: []string{"revolut"}, Own: []string{"revolut.com", "revolut.me"}},
	{Name: "Western Union", Words: []string{"westernunion"}, Own: []string{"westernunion.com"}, Near: true},
}

// own says whether a site belongs to a company.
func (n *name) own(site string) bool {
	if slices.Contains(n.Own, site) {
		return true
	}
	first, rest, _ := strings.Cut(site, ".")
	// amazon.de, amazon.com and amazon.co.uk. But not amazon.top: nobody needs to be Amazon for that.
	return n.Everywhere && slices.Contains(n.Words, first) && (rest == "com" || len(rest) == 2 && !slices.Contains(cheap, rest) || len(rest) > 4 && rest[len(rest)-3] == '.' && len(rest) <= 6)
}

// written finds the word of a company in the host of an address. how is "" if it is written right, or says what is wrong.
func (n *name) written(host string) (found bool, how string) {
	plain := looksLike(host)
	for _, part := range strings.FieldsFunc(host, func(r rune) bool { return r == '.' || r == '-' || r == '_' }) {
		for _, word := range n.Words {
			if n.has(part, word) {
				return true, ""
			}
			if looks := looksLike(part); looks != part && n.has(looks, word) || n.has(oneLine(part), oneLine(word)) {
				return true, "letters"
			}
			if (n.Near && word == n.Words[0] || len(word) >= 10) && len(part) >= 6 && oneOff(part, word) {
				return true, "letters"
			}
		}
	}
	for _, word := range n.Words { // rn looks like m, over the whole host
		if !n.Alone && plain != host && strings.Contains(plain, word) {
			return true, "letters"
		}
	}
	return false, ""
}

// What criminals write behind the name of a company, without a dash.
var behind = []string{"login", "support", "secure", "security", "help", "verify", "account", "service", "services", "pay", "payment", "update", "center", "online", "id", "team", "gift", "nitro", "prize", "track", "tracking", "delivery", "parcel", "appeal", "business", "rebook", "redeliver"}

func (n *name) has(part, word string) bool {
	if part == word {
		return true
	}
	if !n.Alone {
		return strings.Contains(part, word)
	}
	rest, ok := strings.CutPrefix(part, word)
	return ok && (slices.Contains(behind, rest) || strings.Trim(rest, "0123456789") == "")
}

// Letters and numbers that look like another letter: the numbers, and the ones of Greek and Cyrillic.
var alikeLetters = []string{"0", "o", "1", "l", "3", "e", "5", "s", "rn", "m", "vv", "w", "|", "l",
	"а", "a", "е", "e", "о", "o", "р", "p", "с", "c", "у", "y", "х", "x", "і", "i", "ј", "j", "ѕ", "s", "ԁ", "d", "ɡ", "g", "ӏ", "l", "һ", "h", "ո", "n", "ν", "v", "ο", "o", "α", "a", "ι", "i", "κ", "k", "ρ", "p", "τ", "t", "м", "m", "т", "t", "к", "k", "в", "b", "н", "h",
	"à", "a", "á", "a", "â", "a", "ä", "a", "ã", "a", "å", "a", "ā", "a", "ạ", "a", "è", "e", "é", "e", "ê", "e", "ë", "e", "ė", "e", "ẹ", "e", "ì", "i", "í", "i", "î", "i", "ï", "i", "ı", "i", "ò", "o", "ó", "o", "ô", "o", "ö", "o", "õ", "o", "ọ", "o", "ù", "u", "ú", "u", "û", "u", "ü", "u", "ý", "y", "ñ", "n", "ç", "c", "ł", "l", "ḷ", "l"}

var alike = strings.NewReplacer(alikeLetters...)

func looksLike(host string) string { return alike.Replace(host) }

// oneLine makes i and l the same, because nobody sees the difference in dlscord.com.
func oneLine(word string) string { return strings.ReplaceAll(looksLike(word), "i", "l") }

// oneOff says that two words differ in one letter: another one, one too much, one missing, or two that changed places.
func oneOff(a, b string) bool {
	if a == b || len(a)-len(b) > 1 || len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	switch {
	case len(a) > len(b):
		return a[i+1:] == b[i:]
	case len(a) < len(b):
		return a[i:] == b[i+1:]
	}
	return a[i+1:] == b[i+1:] || i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && a[i+2:] == b[i+2:]
}
