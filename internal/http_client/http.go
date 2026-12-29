package http_client

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"sync"

	"github.com/RUSHHE/szudrcom-go/internal/config"
	"github.com/RUSHHE/szudrcom-go/tools"
)

func newResolver() *net.Resolver {
	if server := config.Settings.Basic.DNSServer; server != "" {
		return resolverFromServers([]string{ensureDNSPort(server)})
	}
	return nil
}

func resolverFromServers(servers []string) *net.Resolver {
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			dialer := net.Dialer{Timeout: config.Timeout}
			var err error
			for _, server := range servers {
				var conn net.Conn
				if conn, err = dialer.DialContext(ctx, network, server); err == nil {
					return conn, nil
				}
			}
			return nil, err
		},
	}
}

func ensureDNSPort(addr string) string {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return net.JoinHostPort(addr, "53")
	}
	return addr
}

func proxyFunc() func(*http.Request) (*url.URL, error) {
	if config.Settings != nil && config.Settings.Basic.UseProxy {
		return http.ProxyFromEnvironment
	}
	// Default: bypass system proxy env vars so SZU campus intranet endpoints
	// (172.30.255.42, www1.szu.edu.cn, net.szu.edu.cn) always go direct.
	return nil
}

type ethClient struct {
	addr   string
	client *http.Client
}

var (
	clientMu      sync.Mutex
	defaultClient *http.Client
	ethClientMap  = make(map[string]*ethClient)
)

func ClientSelect(eth *tools.Eth) *http.Client {
	clientMu.Lock()
	defer clientMu.Unlock()

	if eth == nil {
		if defaultClient == nil {
			defaultClient = CreateClientFromEth(nil)
		}
		return defaultClient
	}
	addr := eth.Addr.String()
	if c, ok := ethClientMap[eth.Name]; ok {
		if c.addr == addr {
			return c.client
		}
		c.client.CloseIdleConnections()
	}
	client := CreateClientFromEth(eth)
	ethClientMap[eth.Name] = &ethClient{addr: addr, client: client}
	return client
}
