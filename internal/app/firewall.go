package app

import (
	"mygo/internal/locales"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

// firewallSettingsURL opens Windows Security's Firewall & network
// protection page, where a service that accepts connections is let
// through.
const firewallSettingsURL = "windowsdefender://network"

// firewallNoticeFile marks that the first-run firewall notice was shown.
const firewallNoticeFile = "firewall-notice"

// firewallNoticeSeen reports whether the notice was shown before.
func (a *App) firewallNoticeSeen() bool {
	if a.dataDir == "" {
		return true // no data directory to remember it in
	}
	_, err := os.Stat(filepath.Join(a.dataDir, firewallNoticeFile))
	return err == nil
}

// rememberFirewallNotice keeps the notice from showing again.
func (a *App) rememberFirewallNotice() {
	if a.dataDir == "" {
		return
	}
	_ = os.WriteFile(filepath.Join(a.dataDir, firewallNoticeFile), nil, 0o644)
}

// firewallNoticeAlert tells the user on first launch that a service that
// accepts connections needs a rule in Windows Firewall.
func (a *App) firewallNoticeAlert() {
	c := ui.Current()
	ui.AlertDialog(a.firewallNotice,
		locales.FirewallNoticeTitle(),
		locales.FirewallNoticeMessage(),
		ui.AlertButton{Label: locales.GotIt()},
		ui.AlertButton{Label: locales.FirewallNoticeAction(), OnClick: func() {
			c.OpenURL(firewallSettingsURL)
		}},
	)
	// Closing the alert, by a button or Escape, marks it shown.
	ui.Watch(a.firewallNotice.Get, func(open, prev bool) {
		if prev && !open {
			a.rememberFirewallNotice()
		}
	})
}
