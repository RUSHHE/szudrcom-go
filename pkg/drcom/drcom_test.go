package drcom

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newMockClient(fn roundTripFunc) *http.Client {
	return &http.Client{Transport: fn}
}

func mockResp(status int, body []byte) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(bytes.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestCheckStatusGBKAndWhitespace(t *testing.T) {
	gbkName, err := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("张三"))
	if err != nil {
		t.Fatal(err)
	}
	payload := append([]byte(`     dr1002({"result":1,"time":52407,"flow":895893917,"v46ip":"172.30.10.100","uid":"20230001","NID":"`), gbkName...)
	payload = append(payload, []byte(`"})   `)...)

	client := New(&Conf{
		LoginInfo: LoginInfo{
			Form: LoginForm{PortalHost: "172.30.255.42"},
		},
		Client: newMockClient(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/drcom/chkstatus" {
				t.Fatalf("unexpected path: %s", r.URL.Path)
			}
			return mockResp(200, payload), nil
		}),
	})

	st, err := client.LoginStatus()
	if err != nil {
		t.Fatalf("LoginStatus error: %v", err)
	}
	if !st.Online {
		t.Fatalf("expected online=true")
	}
	if st.IP != "172.30.10.100" {
		t.Fatalf("unexpected ip: %q", st.IP)
	}
	if st.UID != "20230001" {
		t.Fatalf("unexpected uid: %q", st.UID)
	}
	if st.NID != "张三" {
		t.Fatalf("unexpected decoded NID: %q", st.NID)
	}
}

func TestDetectIPFromSpeedtestAndPortal(t *testing.T) {
	client := New(&Conf{
		LoginInfo: LoginInfo{
			Form: LoginForm{PortalHost: "172.30.255.42"},
			Meta: LoginMeta{IPDetectMode: "auto", SpeedtestURL: "http://www1.szu.edu.cn/nc/speedtest/"},
		},
		Client: newMockClient(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Host {
			case "www1.szu.edu.cn":
				return mockResp(200, []byte(`<p>IP:<font color="#D00000">172.30.10.100</font></p>`)), nil
			case "172.30.255.42":
				return mockResp(200, []byte(`<script>v4ip='172.30.10.101';</script>`)), nil
			default:
				return mockResp(404, nil), nil
			}
		}),
	})

	ip, err := client.Api.DetectIPFromSpeedtest("http://www1.szu.edu.cn/nc/speedtest/")
	if err != nil || ip != "172.30.10.100" {
		t.Fatalf("DetectIPFromSpeedtest got (%q, %v)", ip, err)
	}

	portalIP, err := client.Api.DetectIPFromPortal()
	if err != nil || portalIP != "172.30.10.101" {
		t.Fatalf("DetectIPFromPortal got (%q, %v)", portalIP, err)
	}

	resolved, src, err := client.ResolveIP("", "172.30.10.199")
	if err != nil || resolved != "172.30.10.100" || src != "speedtest" {
		t.Fatalf("ResolveIP auto got (%q, %q, %v)", resolved, src, err)
	}
}

func TestDoLoginSuccessAlreadyOnlineAndError(t *testing.T) {
	var gotQuery string
	var gotHost string
	var gotReferer string
	client := New(&Conf{
		LoginInfo: LoginInfo{
			Form: LoginForm{
				PortalHost:    "172.30.255.42",
				LoginPort:     801,
				Username:      "20230001",
				Password:      "p@ss&word=1",
				AccountPrefix: ",0,",
				WlanUserMAC:   "000000000000",
			},
			Meta: LoginMeta{
				LoginMethod:  "1",
				JSVersion:    "4.1.3",
				TerminalType: "1",
				Lang:         "zh-cn",
			},
		},
		Client: newMockClient(func(r *http.Request) (*http.Response, error) {
			gotHost = r.URL.Host
			gotQuery = r.URL.RawQuery
			gotReferer = r.Header.Get("Referer")
			if strings.Contains(gotQuery, "already") {
				return mockResp(200, []byte(`dr1003({"result":0,"msg":"已在线","ret_code":2})`)), nil
			}
			if strings.Contains(gotQuery, "badpass") {
				gbkErr, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte(`dr1003({"result":0,"msg":"账号或密码错误","ret_code":1})`))
				return mockResp(200, gbkErr), nil
			}
			return mockResp(200, []byte(`dr1003({"result":1,"msg":"Portal协议认证成功！"})`)), nil
		}),
	})

	resp, err := client.DoLogin("172.30.10.100")
	if err != nil {
		t.Fatalf("DoLogin error: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success")
	}
	if gotHost != "172.30.255.42:801" {
		t.Fatalf("unexpected host: %s", gotHost)
	}
	if gotReferer != "http://172.30.255.42/" {
		t.Fatalf("unexpected referer: %s", gotReferer)
	}
	if !strings.Contains(gotQuery, "user_account=%2C0%2C20230001") {
		t.Fatalf("expected encoded prefix in query, got: %s", gotQuery)
	}
	if !strings.Contains(gotQuery, "user_password=p%40ss%26word%3D1") {
		t.Fatalf("expected URL-encoded password in query, got: %s", gotQuery)
	}

	client.LoginInfo.Form.Username = "already"
	resp, err = client.DoLogin("172.30.10.100")
	if err != nil || !resp.AlreadyOnline {
		t.Fatalf("expected already-online success, got (%+v, %v)", resp, err)
	}

	client.LoginInfo.Form.Username = "badpass"
	_, err = client.DoLogin("172.30.10.100")
	if err == nil || !strings.Contains(err.Error(), "账号或密码错误") {
		t.Fatalf("expected decoded GBK error message, got: %v", err)
	}
}
