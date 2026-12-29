package flags

import (
	"flag"
)

var (
	Path        string
	Interface   string
	Debug       bool
	Once        bool
	CheckStatus bool
	Logout      bool
	ShowVersion bool
)

func Parse() {
	flag.StringVar(&Path, "config", "Config.yaml", "config file path (.yaml or .json)")
	flag.StringVar(&Interface, "interface", "", "specify network interface name (e.g. wan)")
	flag.BoolVar(&Debug, "debug", false, "enable debug logging")
	flag.BoolVar(&Once, "once", false, "run login check once and exit (overrides guardian.enable)")
	flag.BoolVar(&CheckStatus, "status", false, "query current SZU Dr.COM status and exit without logging in")
	flag.BoolVar(&Logout, "logout", false, "send Dr.COM logout request and exit")
	flag.BoolVar(&ShowVersion, "version", false, "print version and exit")
	flag.Parse()
}
