package guard

import (
	"context"
	"os"
	"time"
)

func protectionLooks() ([]look, []string) {
	// what gives everything that a program of macOS prints. "" means that it isn't there.
	what := func(ctx context.Context, program string, args ...string) string {
		out, _ := askSystem(ctx, program, args...)
		return out
	}
	settings := func(ctx context.Context, name string) map[string]string {
		return readSettings([]byte(what(ctx, "/usr/bin/plutil", "-convert", "xml1", "-o", "-", "/Library/Preferences/"+name+".plist")))
	}
	return []look{
		{"antivirus", "XProtect", func(ctx context.Context) answer {
			var changed time.Time
			if info, err := os.Stat("/Library/Apple/System/Library/CoreServices/XProtect.bundle/Contents/Info.plist"); err == nil {
				changed = info.ModTime()
			}
			return macAntivirus(what(ctx, "/usr/bin/xprotect", "version"), changed, time.Now())
		}},
		{"apps", "Gatekeeper", func(ctx context.Context) answer {
			return macApps(what(ctx, "/usr/sbin/spctl", "--status"))
		}},
		{"firewall", "Firewall", func(ctx context.Context) answer {
			return macFirewall(what(ctx, "/usr/libexec/ApplicationFirewall/socketfilterfw", "--getglobalstate"))
		}},
		{"updates", "macOS updates", func(ctx context.Context) answer {
			return macUpdates(settings(ctx, "com.apple.SoftwareUpdate"), time.Now())
		}},
		{"disk", "FileVault", func(ctx context.Context) answer {
			return macDisk(what(ctx, "/usr/bin/fdesetup", "status"))
		}},
		{"login", "Login", func(ctx context.Context) answer {
			return macLogin(settings(ctx, "com.apple.loginwindow"), what(ctx, "/usr/sbin/sysadminctl", "-screenLock", "status"))
		}},
		{"system", "System Integrity Protection", func(ctx context.Context) answer {
			return macSystem(what(ctx, "/usr/bin/csrutil", "status"))
		}},
	}, []string{"macos"}
}
