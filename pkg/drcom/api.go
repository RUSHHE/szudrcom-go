package drcom

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	log "github.com/sirupsen/logrus"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

var (
	// Matches SZU speedtest page: <font color="#D00000">172.30.x.x</font>
	// (same anchor as MattDong123/tools4szu/keepdrcom/keep_dom.py).
	speedtestIPRe = regexp.MustCompile(`(?i)<font\s+color=["']?#D00000["']?\s*>\s*([0-9]{1,3}(?:\.[0-9]{1,3}){3})\s*</font>`)
	// Matches Dr.COM portal page JS variables: v46ip='...', v4ip='...', lip='...'.
	portalIPRe = regexp.MustCompile(`(?:v46ip|v4ip|lip)\s*=\s*'([0-9]{1,3}(?:\.[0-9]{1,3}){3})'`)
)

type ApiConfig struct {
	Https        bool
	PortalHost   string
	LoginPort    int
	Client       *http.Client
	CustomHeader map[string]any
	Logger       log.FieldLogger
}

type Api struct {
	Scheme       string
	PortalHost   string
	LoginPort    int
	Client       *http.Client
	CustomHeader map[string]any
	Logger       log.FieldLogger
}

func (a *Api) Init(conf *ApiConfig) {
	a.Scheme = "http"
	if conf.Https {
		a.Scheme = "https"
	}
	a.PortalHost = strings.TrimSpace(conf.PortalHost)
	if a.PortalHost == "" {
		a.PortalHost = "172.30.255.42"
	}
	a.LoginPort = conf.LoginPort
	if a.LoginPort <= 0 {
		a.LoginPort = 801
	}
	if conf.Client == nil {
		a.Client = &http.Client{Timeout: 5 * time.Second}
	} else {
		a.Client = conf.Client
	}
	a.CustomHeader = conf.CustomHeader
	if conf.Logger == nil {
		a.Logger = log.New()
	} else {
		a.Logger = conf.Logger
	}
}

func (a *Api) portalBaseURL() string {
	return fmt.Sprintf("%s://%s", a.Scheme, a.PortalHost)
}

func (a *Api) loginBaseURL() string {
	if strings.Contains(a.PortalHost, ":") {
		return fmt.Sprintf("%s://%s", a.Scheme, a.PortalHost)
	}
	return fmt.Sprintf("%s://%s:%d", a.Scheme, a.PortalHost, a.LoginPort)
}

func (a *Api) doGET(rawURL string) (string, error) {
	a.Logger.Debugln("HTTP GET", rawURL)
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.5845.141 Safari/537.36")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Referer", a.portalBaseURL()+"/")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("Connection", "close")
	for k, v := range a.CustomHeader {
		if v != nil {
			req.Header.Set(k, fmt.Sprint(v))
		}
	}

	resp, err := a.Client.Do(req)
	if err != nil {
		a.Logger.Debugln("HTTP error:", err)
		return "", err
	}
	defer resp.Body.Close()

	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d from %s", resp.StatusCode, rawURL)
	}

	text := decodeGBKIfNeeded(rawBytes)
	a.Logger.Debugln("HTTP response:", strings.TrimSpace(text))
	return text, nil
}

// decodeGBKIfNeeded converts GB18030/GBK responses (common on SZU Dr.COM portals) to UTF-8.
func decodeGBKIfNeeded(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	decoded, err := io.ReadAll(transform.NewReader(bytes.NewReader(b), simplifiedchinese.GB18030.NewDecoder()))
	if err != nil {
		return string(b)
	}
	return string(decoded)
}

// unwrapJSONP extracts the JSON object inside a JSONP wrapper like "  dr1002({...})  ".
func unwrapJSONP(body string) (string, error) {
	trimmed := strings.TrimSpace(body)
	if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") {
		return trimmed, nil
	}
	start := strings.IndexByte(trimmed, '(')
	end := strings.LastIndexByte(trimmed, ')')
	if start == -1 || end == -1 || end <= start+1 {
		return "", fmt.Errorf("%w: %s", ErrResultCannotFound, truncateForLog(trimmed, 200))
	}
	inner := strings.TrimSpace(trimmed[start+1 : end])
	return inner, nil
}

func truncateForLog(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "..."
}

func parseJSONObject(body string) (map[string]any, error) {
	inner, err := unwrapJSONP(body)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(strings.NewReader(inner))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrResultCannotFound, err)
	}
	return m, nil
}

func toInt(v any) (int, bool) {
	switch x := v.(type) {
	case json.Number:
		i, err := x.Int64()
		if err == nil {
			return int(i), true
		}
		f, err := x.Float64()
		if err == nil {
			return int(f), true
		}
	case float64:
		return int(x), true
	case int:
		return x, true
	case int64:
		return int(x), true
	case string:
		i, err := strconv.Atoi(strings.TrimSpace(x))
		if err == nil {
			return i, true
		}
	}
	return 0, false
}

func toInt64(v any) (int64, bool) {
	switch x := v.(type) {
	case json.Number:
		i, err := x.Int64()
		if err == nil {
			return i, true
		}
	case float64:
		return int64(x), true
	case int64:
		return x, true
	case string:
		i, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		if err == nil {
			return i, true
		}
	}
	return 0, false
}

func toString(v any) string {
	if v == nil {
		return ""
	}
	s, ok := v.(string)
	if ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func isValidClientIP(ip string) bool {
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed == nil {
		return false
	}
	v4 := parsed.To4()
	if v4 == nil {
		return false
	}
	return !v4.IsUnspecified() && !v4.IsLoopback()
}

// CheckStatus calls http://<portal_host>/drcom/chkstatus?callback=dr1002.
func (a *Api) CheckStatus() (*StatusInfo, error) {
	endpoint := fmt.Sprintf("%s/drcom/chkstatus?callback=dr1002&_=%d", a.portalBaseURL(), time.Now().UnixMilli())
	body, err := a.doGET(endpoint)
	if err != nil {
		return nil, err
	}
	obj, err := parseJSONObject(body)
	if err != nil {
		return nil, err
	}
	resVal, ok := toInt(obj["result"])
	if !ok {
		return nil, fmt.Errorf("%w: missing result field", ErrResultCannotFound)
	}

	info := &StatusInfo{
		Online: resVal == 1,
		UID:    toString(obj["uid"]),
		NID:    toString(obj["NID"]),
		Raw:    strings.TrimSpace(body),
	}
	if t, ok := toInt64(obj["time"]); ok {
		info.Time = t
	}
	if f, ok := toInt64(obj["flow"]); ok {
		info.Flow = f
	}
	for _, key := range []string{"v46ip", "v4ip", "lip", "ss5"} {
		candidate := toString(obj[key])
		if isValidClientIP(candidate) {
			info.IP = candidate
			break
		}
	}
	return info, nil
}

// DetectIPFromSpeedtest fetches SZU's speedtest page (http://www1.szu.edu.cn/nc/speedtest/)
// and parses the client IP using the same mechanism as tools4szu/keepdrcom/keep_dom.py.
func (a *Api) DetectIPFromSpeedtest(speedtestURL string) (string, error) {
	if strings.TrimSpace(speedtestURL) == "" {
		speedtestURL = "http://www1.szu.edu.cn/nc/speedtest/"
	}
	body, err := a.doGET(speedtestURL)
	if err != nil {
		return "", err
	}
	matches := speedtestIPRe.FindAllStringSubmatch(body, -1)
	for _, m := range matches {
		if len(m) >= 2 && isValidClientIP(m[1]) {
			return m[1], nil
		}
	}
	return "", ErrIPCannotFound
}

// DetectIPFromPortal fetches http://<portal_host>/ and extracts v46ip/v4ip/lip.
func (a *Api) DetectIPFromPortal() (string, error) {
	body, err := a.doGET(a.portalBaseURL() + "/")
	if err != nil {
		return "", err
	}
	matches := portalIPRe.FindAllStringSubmatch(body, -1)
	for _, m := range matches {
		if len(m) >= 2 && isValidClientIP(m[1]) {
			return m[1], nil
		}
	}
	return "", ErrIPCannotFound
}

type LoginRequest struct {
	UserAccount  string
	UserPassword string
	WlanUserIP   string
	WlanUserIPv6 string
	WlanUserMAC  string
	WlanACIP     string
	WlanACName   string
	LoginMethod  string
	JSVersion    string
	TerminalType string
	Lang         string
}

// Login sends the SZU Dorm Dr.COM ePortal login request matching tools4szu/keepdrcom/keep_dom.py.
func (a *Api) Login(req *LoginRequest) (*LoginResponse, error) {
	loginMethod := req.LoginMethod
	if loginMethod == "" {
		loginMethod = "1"
	}
	jsVersion := req.JSVersion
	if jsVersion == "" {
		jsVersion = "4.1.3"
	}
	terminalType := req.TerminalType
	if terminalType == "" {
		terminalType = "1"
	}
	lang := req.Lang
	if lang == "" {
		lang = "zh-cn"
	}
	mac := req.WlanUserMAC
	if mac == "" {
		mac = "000000000000"
	}
	vParam := strconv.Itoa(1000 + rand.Intn(9000))

	// Preserve exact parameter order from keep_dom.py while properly URL-encoding credentials.
	rawQuery := fmt.Sprintf(
		"callback=dr1003&login_method=%s&user_account=%s&user_password=%s&wlan_user_ip=%s&wlan_user_ipv6=%s&wlan_user_mac=%s&wlan_ac_ip=%s&wlan_ac_name=%s&jsVersion=%s&terminal_type=%s&lang=%s&v=%s&lang=zh",
		url.QueryEscape(loginMethod),
		url.QueryEscape(req.UserAccount),
		url.QueryEscape(req.UserPassword),
		url.QueryEscape(req.WlanUserIP),
		url.QueryEscape(req.WlanUserIPv6),
		url.QueryEscape(mac),
		url.QueryEscape(req.WlanACIP),
		url.QueryEscape(req.WlanACName),
		url.QueryEscape(jsVersion),
		url.QueryEscape(terminalType),
		url.QueryEscape(lang),
		vParam,
	)

	endpoint := fmt.Sprintf("%s/eportal/portal/login?%s", a.loginBaseURL(), rawQuery)
	body, err := a.doGET(endpoint)
	if err != nil {
		return nil, err
	}
	return parseLoginResponse(body)
}

// Logout sends a Dr.COM ePortal logout request for the given IP.
func (a *Api) Logout(clientIP, mac, jsVersion string) (*LoginResponse, error) {
	if mac == "" {
		mac = "000000000000"
	}
	if jsVersion == "" {
		jsVersion = "4.1.3"
	}
	vParam := strconv.Itoa(1000 + rand.Intn(9000))
	rawQuery := fmt.Sprintf(
		"callback=dr1004&login_method=1&user_account=drcom&user_password=123&ac_logout=1&register_mode=1&wlan_user_ip=%s&wlan_user_ipv6=&wlan_vlan_id=0&wlan_user_mac=%s&wlan_ac_ip=&wlan_ac_name=&jsVersion=%s&v=%s&lang=zh",
		url.QueryEscape(clientIP),
		url.QueryEscape(mac),
		url.QueryEscape(jsVersion),
		vParam,
	)
	endpoint := fmt.Sprintf("%s/eportal/portal/logout?%s", a.loginBaseURL(), rawQuery)
	body, err := a.doGET(endpoint)
	if err != nil {
		return nil, err
	}
	return parseLoginResponse(body)
}

func parseLoginResponse(body string) (*LoginResponse, error) {
	obj, err := parseJSONObject(body)
	if err != nil {
		return nil, err
	}
	resVal, ok := toInt(obj["result"])
	if !ok {
		return nil, fmt.Errorf("%w: missing result field", ErrResultCannotFound)
	}
	retCode, _ := toInt(obj["ret_code"])
	msg := toString(obj["msg"])

	resp := &LoginResponse{
		Result:  resVal,
		RetCode: retCode,
		Message: msg,
		Raw:     strings.TrimSpace(body),
	}
	if resVal == 1 {
		resp.Success = true
		return resp, nil
	}
	// Dr.COM ePortal returns result=0, ret_code=2 when IP is already online.
	lowerMsg := strings.ToLower(msg)
	if retCode == 2 || strings.Contains(msg, "已在线") || strings.Contains(msg, "已经在线") || strings.Contains(lowerMsg, "already online") {
		resp.Success = true
		resp.AlreadyOnline = true
		return resp, nil
	}
	return resp, nil
}
