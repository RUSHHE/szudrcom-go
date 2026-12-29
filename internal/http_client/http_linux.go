//go:build linux

package http_client

import (
	"crypto/tls"
	"net"
	"net/http"
	"syscall"

	"github.com/RUSHHE/szudrcom-go/internal/config"
	"github.com/RUSHHE/szudrcom-go/tools"
)

func CreateClientFromEth(eth *tools.Eth) *http.Client {
	dialer := net.Dialer{
		Timeout:  config.Timeout,
		Resolver: newResolver(),
	}
	if eth != nil {
		dialer.LocalAddr = eth.Addr
		ethName := eth.Name
		dialer.Control = func(network, address string, c syscall.RawConn) error {
			var opErr error
			fn := func(fd uintptr) {
				opErr = syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, ethName)
			}
			if err := c.Control(fn); err != nil {
				return err
			}
			return opErr
		}
	}

	return &http.Client{
		Transport: &http.Transport{
			DialContext:         dialer.DialContext,
			TLSHandshakeTimeout: config.Timeout,
			TLSClientConfig:     &tls.Config{InsecureSkipVerify: config.Settings.Basic.SkipCertVerify},
			Proxy:               proxyFunc(),
			DisableKeepAlives:   true,
		},
		Timeout: config.Timeout,
	}
}
