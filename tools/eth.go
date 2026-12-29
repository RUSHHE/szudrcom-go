package tools

import (
	"net"
	"regexp"
	"strings"

	log "github.com/sirupsen/logrus"
)

type Eth struct {
	Name string
	Addr net.Addr
	IP   string
}

// ConvertInterface resolves the first IPv4 address on an interface.
func ConvertInterface(logger log.FieldLogger, eth net.Interface) (*Eth, error) {
	addresses, err := eth.Addrs()
	if err != nil {
		return nil, err
	}
	for _, addr := range addresses {
		if strings.Contains(addr.String(), ".") {
			ipStr := strings.Split(addr.String(), "/")[0]
			ip, err := net.ResolveTCPAddr("tcp", ipStr+":0")
			if err != nil {
				logger.Warnln(eth.Name+" ip解析失败：", err)
				continue
			}
			return &Eth{
				Name: eth.Name,
				Addr: ip,
				IP:   ipStr,
			}, nil
		}
	}
	return nil, nil
}

// GetInterfaceAddr returns all network interfaces matching regexpStr that have an IPv4 address.
func GetInterfaceAddr(logger log.FieldLogger, regexpStr string) ([]Eth, error) {
	var result []Eth

	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	reg, err := regexp.Compile(regexpStr)
	if err != nil {
		return nil, err
	}
	for _, eth := range interfaces {
		if reg.MatchString(eth.Name) {
			cEth, err := ConvertInterface(logger, eth)
			if err != nil {
				logger.Warnln(eth.Name+" 网卡地址获取失败: ", err)
				continue
			}
			if cEth != nil {
				result = append(result, *cEth)
			}
		} else {
			logger.Debugf("网卡 %s 不匹配", eth.Name)
		}
	}

	logger.Debugln("有效匹配网卡：", result)
	if len(result) == 0 {
		logger.Warnln("没有扫描到有效匹配网卡")
	}
	return result, nil
}
