package drcom

// LoginForm holds credentials and endpoint parameters for SZU Dr.COM portal login.
type LoginForm struct {
	PortalHost    string `json:"portal_host" yaml:"portal_host"`
	LoginPort     int    `json:"login_port" yaml:"login_port"`
	Username      string `json:"username" yaml:"username"`
	Password      string `json:"password" yaml:"password"`
	AccountPrefix string `json:"account_prefix" yaml:"account_prefix"`
	UserType      string `json:"user_type" yaml:"user_type"`
	WlanUserIP    string `json:"wlan_user_ip" yaml:"wlan_user_ip"`
	WlanUserMAC   string `json:"wlan_user_mac" yaml:"wlan_user_mac"`
	WlanACIP      string `json:"wlan_ac_ip" yaml:"wlan_ac_ip"`
	WlanACName    string `json:"wlan_ac_name" yaml:"wlan_ac_name"`
}

// LoginFormOverride allows per-interface form overrides in multi-interface mode.
type LoginFormOverride struct {
	PortalHost    *string `json:"portal_host,omitempty" yaml:"portal_host,omitempty"`
	LoginPort     *int    `json:"login_port,omitempty" yaml:"login_port,omitempty"`
	Username      *string `json:"username,omitempty" yaml:"username,omitempty"`
	Password      *string `json:"password,omitempty" yaml:"password,omitempty"`
	AccountPrefix *string `json:"account_prefix,omitempty" yaml:"account_prefix,omitempty"`
	UserType      *string `json:"user_type,omitempty" yaml:"user_type,omitempty"`
	WlanUserIP    *string `json:"wlan_user_ip,omitempty" yaml:"wlan_user_ip,omitempty"`
	WlanUserMAC   *string `json:"wlan_user_mac,omitempty" yaml:"wlan_user_mac,omitempty"`
}

func (o LoginFormOverride) Apply(form LoginForm) LoginForm {
	if o.PortalHost != nil {
		form.PortalHost = *o.PortalHost
	}
	if o.LoginPort != nil {
		form.LoginPort = *o.LoginPort
	}
	if o.Username != nil {
		form.Username = *o.Username
	}
	if o.Password != nil {
		form.Password = *o.Password
	}
	if o.AccountPrefix != nil {
		form.AccountPrefix = *o.AccountPrefix
	}
	if o.UserType != nil {
		form.UserType = *o.UserType
	}
	if o.WlanUserIP != nil {
		form.WlanUserIP = *o.WlanUserIP
	}
	if o.WlanUserMAC != nil {
		form.WlanUserMAC = *o.WlanUserMAC
	}
	return form
}

// LoginMeta holds SZU Dr.COM protocol metadata and IP detection preferences.
type LoginMeta struct {
	// IPDetectMode: "auto" (chkstatus -> speedtest -> portal -> interface),
	// "speedtest" (keep_dom.py), "chkstatus", "portal", "interface", "manual".
	IPDetectMode string `json:"ip_detect_mode" yaml:"ip_detect_mode"`
	SpeedtestURL string `json:"speedtest_url" yaml:"speedtest_url"`
	LoginMethod  string `json:"login_method" yaml:"login_method"`
	JSVersion    string `json:"js_version" yaml:"js_version"`
	TerminalType string `json:"terminal_type" yaml:"terminal_type"`
	Lang         string `json:"lang" yaml:"lang"`
	// ForceLogin sends login request on every check interval even if chkstatus reports online
	// (matching keep_dom.py unconditional heartbeat behavior).
	ForceLogin bool `json:"force_login" yaml:"force_login"`
}

// LoginInfo bundles form and meta parameters for a Dr.COM client.
type LoginInfo struct {
	Form LoginForm
	Meta LoginMeta
}

// StatusInfo represents the parsed online state returned by Dr.COM chkstatus.
type StatusInfo struct {
	Online bool
	IP     string
	UID    string
	NID    string
	Time   int64
	Flow   int64
	Raw    string
}

// LoginResponse represents the parsed response from /eportal/portal/login.
type LoginResponse struct {
	Success       bool
	AlreadyOnline bool
	Result        int
	RetCode       int
	Message       string
	Raw           string
}
