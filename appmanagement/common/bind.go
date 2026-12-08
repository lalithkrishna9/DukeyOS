package common

import "os"

// HostBindIP returns the address DukeyOS should bind published container
// ports to. Docker defaults an empty HostIP to 0.0.0.0 (every interface),
// which bypasses ufw entirely (Docker inserts its own iptables rules ahead
// of ufw's) - so an app installed with a plain "8096:8096" port mapping
// would otherwise be reachable from the LAN or the open internet, not just
// the VPN, no matter what the dashboard itself binds to.
//
// This mirrors the dashboard's own DUKEYOS_BIND (the Tailscale address
// install.sh detects, or loopback - see install.sh and dashboard.env), so
// installed apps stay reachable exactly where the dashboard is reachable:
// over the VPN, and nowhere else. Falls back to loopback if DUKEYOS_BIND was
// never wired through to this process, which is the safe failure mode -
// never 0.0.0.0.
func HostBindIP() string {
	if v := os.Getenv("DUKEYOS_BIND"); v != "" && v != "0.0.0.0" && v != "::" {
		return v
	}
	return Localhost
}
