package watch

import (
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// Network has the proxies and the DNS servers of the computer, for the page Connections. Like Ports, Oopsdex only looks at
// them while somebody has this page open.
type Network struct {
	Settings []NetworkSetting `json:"settings"`
	NoProxy  bool             `json:"noProxy"` // there is none. False if nobody knows it
	Hidden   string           `json:"hidden"`  // what nobody could see, in one sentence, or ""
}

// NetworkSetting is a proxy or a DNS server.
type NetworkSetting struct {
	Kind    string `json:"kind"` // see guard.NetworkKind
	Address string `json:"address"`
	For     string `json:"for"`
	Hand    bool   `json:"hand"`    // somebody or a program set it
	Maker   string `json:"maker"`   // who runs it, or ""
	Near    bool   `json:"near"`    // in the same network
	Here    bool   `json:"here"`    // on this computer
	Program string `json:"program"` // the one on this computer that is the proxy, or ""
	File    string `json:"file"`
	Strange bool   `json:"strange"` // this program is in an unusual folder
}

// Network looks at the settings right now. It asks no server.
func (w *Watch) Network() Network {
	out := Network{Settings: []NetworkSetting{}, NoProxy: true}
	if w.o.Computer.Network == nil {
		return out
	}
	list, unread := w.o.Computer.Network()
	for _, s := range list {
		out.Settings = append(out.Settings, NetworkSetting{Kind: string(s.Kind), Address: w.clean(s.Address, maxText), For: w.clean(s.For, maxName), Hand: s.ByHand, Maker: s.Maker(), Near: s.Near(), Here: s.Here(),
			Program: w.clean(s.Program.Name, maxName), File: w.clean(s.Program.Program, maxText), Strange: s.Strange()})
		out.NoProxy = out.NoProxy && s.Kind == guard.NetworkDNS
	}
	var hidden []string
	for _, u := range unread {
		hidden = append(hidden, w.clean(u, maxText))
		out.NoProxy = out.NoProxy && !strings.Contains(u, "proxy")
	}
	if hidden = slices.Compact(hidden); len(hidden) > 0 {
		out.Hidden = "Oopsdex couldn't read " + strings.Join(hidden, ", and ") + "."
	}
	return out
}
