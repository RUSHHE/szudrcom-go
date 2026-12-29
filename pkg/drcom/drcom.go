package drcom

import (
	"fmt"
	"net/http"
	"strings"

	log "github.com/sirupsen/logrus"
)

type Conf struct {
	Https        bool
	LoginInfo    LoginInfo
	Client       *http.Client
	CustomHeader map[string]any
	Logger       log.FieldLogger
}

type Client struct {
	LoginInfo LoginInfo
	Api       Api
	Logger    log.FieldLogger
}

func New(conf *Conf) *Client {
	logger := conf.Logger
	if logger == nil {
		logger = log.New()
	}
	c := &Client{
		LoginInfo: conf.LoginInfo,
		Logger:    logger,
	}
	c.Api.Init(&ApiConfig{
		Https:        conf.Https,
		PortalHost:   conf.LoginInfo.Form.PortalHost,
		LoginPort:    conf.LoginInfo.Form.LoginPort,
		Client:       conf.Client,
		CustomHeader: conf.CustomHeader,
		Logger:       logger,
	})
	return c
}

// LoginStatus checks Dr.COM chkstatus endpoint and returns online state and client IP.
func (c *Client) LoginStatus() (*StatusInfo, error) {
	return c.Api.CheckStatus()
}

// ResolveIP resolves the campus client IP according to LoginMeta.IPDetectMode.
// ethIP may be provided as a fallback from the bound Linux network interface.
func (c *Client) ResolveIP(statusIP, ethIP string) (string, string, error) {
	mode := strings.ToLower(strings.TrimSpace(c.LoginInfo.Meta.IPDetectMode))
	if mode == "" {
		mode = "auto"
	}

	if manual := strings.TrimSpace(c.LoginInfo.Form.WlanUserIP); manual != "" && (mode == "manual" || mode == "auto") {
		if isValidClientIP(manual) {
			return manual, "manual", nil
		}
		if mode == "manual" {
			return "", "manual", fmt.Errorf("%w: invalid manual IP %q", ErrIPCannotFound, manual)
		}
	}

	switch mode {
	case "manual":
		return "", "manual", fmt.Errorf("%w: wlan_user_ip is empty", ErrIPCannotFound)
	case "chkstatus":
		if isValidClientIP(statusIP) {
			return statusIP, "chkstatus", nil
		}
		st, err := c.Api.CheckStatus()
		if err == nil && isValidClientIP(st.IP) {
			return st.IP, "chkstatus", nil
		}
		return "", "chkstatus", ErrIPCannotFound
	case "speedtest":
		ip, err := c.Api.DetectIPFromSpeedtest(c.LoginInfo.Meta.SpeedtestURL)
		return ip, "speedtest", err
	case "portal":
		ip, err := c.Api.DetectIPFromPortal()
		return ip, "portal", err
	case "interface":
		if isValidClientIP(ethIP) {
			return ethIP, "interface", nil
		}
		return "", "interface", ErrIPCannotFound
	default: // auto
		if isValidClientIP(statusIP) {
			return statusIP, "chkstatus", nil
		}
		if ip, err := c.Api.DetectIPFromSpeedtest(c.LoginInfo.Meta.SpeedtestURL); err == nil && isValidClientIP(ip) {
			return ip, "speedtest", nil
		} else if err != nil {
			c.Logger.Debugf("speedtest IP 探测失败: %v", err)
		}
		if ip, err := c.Api.DetectIPFromPortal(); err == nil && isValidClientIP(ip) {
			return ip, "portal", nil
		} else if err != nil {
			c.Logger.Debugf("portal 页面 IP 探测失败: %v", err)
		}
		if isValidClientIP(ethIP) {
			return ethIP, "interface", nil
		}
		return "", "auto", ErrIPCannotFound
	}
}

// BuildAccount builds the Dr.COM user_account string, e.g. ",0,<username>" or ",0,<username>@<usertype>".
func (c *Client) BuildAccount() string {
	username := strings.TrimSpace(c.LoginInfo.Form.Username)
	if ut := strings.TrimSpace(c.LoginInfo.Form.UserType); ut != "" && !strings.Contains(username, "@") {
		username += "@" + ut
	}
	prefix := c.LoginInfo.Form.AccountPrefix
	if prefix != "" && !strings.HasPrefix(username, prefix) {
		return prefix + username
	}
	return username
}

// DoLogin performs SZU Dr.COM portal login for the resolved clientIP.
func (c *Client) DoLogin(clientIP string) (*LoginResponse, error) {
	if strings.TrimSpace(c.LoginInfo.Form.Username) == "" || c.LoginInfo.Form.Password == "" {
		return nil, ErrMissingCredential
	}
	if !isValidClientIP(clientIP) {
		return nil, fmt.Errorf("%w: %q", ErrIPCannotFound, clientIP)
	}

	account := c.BuildAccount()
	c.Logger.Debugf("发送 Dr.COM 登录请求 (account=%s, ip=%s)", account, clientIP)

	resp, err := c.Api.Login(&LoginRequest{
		UserAccount:  account,
		UserPassword: c.LoginInfo.Form.Password,
		WlanUserIP:   clientIP,
		WlanUserMAC:  c.LoginInfo.Form.WlanUserMAC,
		WlanACIP:     c.LoginInfo.Form.WlanACIP,
		WlanACName:   c.LoginInfo.Form.WlanACName,
		LoginMethod:  c.LoginInfo.Meta.LoginMethod,
		JSVersion:    c.LoginInfo.Meta.JSVersion,
		TerminalType: c.LoginInfo.Meta.TerminalType,
		Lang:         c.LoginInfo.Meta.Lang,
	})
	if err != nil {
		return nil, err
	}
	if !resp.Success {
		if resp.Message != "" {
			return resp, fmt.Errorf("Dr.COM 登录失败 (result=%d, ret_code=%d): %s", resp.Result, resp.RetCode, resp.Message)
		}
		return resp, fmt.Errorf("Dr.COM 登录失败 (result=%d, ret_code=%d): %s", resp.Result, resp.RetCode, resp.Raw)
	}
	return resp, nil
}

// DoLogout logs out the current IP session from Dr.COM.
func (c *Client) DoLogout(clientIP string) (*LoginResponse, error) {
	if !isValidClientIP(clientIP) {
		return nil, fmt.Errorf("%w: %q", ErrIPCannotFound, clientIP)
	}
	return c.Api.Logout(clientIP, c.LoginInfo.Form.WlanUserMAC, c.LoginInfo.Meta.JSVersion)
}
