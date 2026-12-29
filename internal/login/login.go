package login

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/RUSHHE/szudrcom-go/internal/backoff"
	"github.com/RUSHHE/szudrcom-go/internal/config"
	"github.com/RUSHHE/szudrcom-go/internal/config/flags"
	"github.com/RUSHHE/szudrcom-go/internal/config/keys"
	"github.com/RUSHHE/szudrcom-go/internal/http_client"
	"github.com/RUSHHE/szudrcom-go/pkg/drcom"
	"github.com/RUSHHE/szudrcom-go/tools"
)

var debugTip sync.Once

type Conf struct {
	Logger                      log.FieldLogger
	IsOnlineDetectLogDebugLevel bool
	StatusOnly                  bool
	LogoutOnly                  bool
}

type SingleConf struct {
	Conf
	Eth  *tools.Eth
	Form *drcom.LoginForm
	Meta *drcom.LoginMeta
}

func resolveInterface(logger log.FieldLogger, name string) *tools.Eth {
	netEth, err := net.InterfaceByName(name)
	if err != nil {
		logger.Warnf("获取指定网卡 %s 失败，使用默认路由: %v", name, err)
		return nil
	}
	eth, err := tools.ConvertInterface(logger, *netEth)
	if err != nil {
		logger.Warnf("获取指定网卡 %s IP 地址失败，使用默认路由: %v", name, err)
		return nil
	}
	if eth == nil {
		logger.Warnf("指定网卡 %s 无可用 IPv4 地址，使用默认路由", name)
		return nil
	}
	logger.Debugf("绑定网卡 %s (IP: %s)", eth.Name, eth.IP)
	return eth
}

func formForInterface(logger log.FieldLogger, eth *tools.Eth) *drcom.LoginForm {
	form := *config.Form
	if eth == nil {
		return &form
	}
	if override, ok := config.Settings.InterfaceForms[eth.Name]; ok {
		form = override.Apply(form)
		logger.Debugf("网卡 %s 应用登录参数覆盖", eth.Name)
	}
	return &form
}

func Login(ctx context.Context, conf Conf) error {
	logger := conf.Logger
	if config.Settings.Basic.Interfaces == "" {
		var eth *tools.Eth
		if flags.Interface != "" {
			eth = resolveInterface(logger, flags.Interface)
		}
		err := Single(ctx, SingleConf{
			Conf: conf,
			Eth:  eth,
			Form: formForInterface(logger, eth),
			Meta: config.Meta,
		})
		if err != nil {
			logger.Errorln("操作失败:", err)
			debugTip.Do(func() {
				if !config.Settings.Log.DebugLevel {
					logger.Infoln("可开启调试日志 (debug_level 或 --debug) 查看详细信息")
				}
			})
		}
		return err
	}
	return Interfaces(ctx, conf)
}

func Interfaces(ctx context.Context, conf Conf) error {
	logger := conf.Logger
	interfaces, err := tools.GetInterfaceAddr(logger, config.Settings.Basic.Interfaces)
	if err != nil {
		return fmt.Errorf("解析多网卡正则失败: %w", err)
	}
	interval := time.Duration(config.Settings.Basic.InterfacesInterval) * time.Second
	var errCount int
	for i, eth := range interfaces {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		logger.Infof("使用网卡: %s (%s)", eth.Name, eth.IP)
		e := eth
		if err := Single(ctx, SingleConf{
			Conf: conf,
			Eth:  &e,
			Form: formForInterface(logger, &e),
			Meta: config.Meta,
		}); err != nil {
			logger.Errorf("网卡 %s 登录出错: %v", eth.Name, err)
			errCount++
		}
		if i != len(interfaces)-1 && interval > 0 {
			timer := time.NewTimer(interval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	if errCount > 0 {
		return errors.New("多网卡登录未全部成功")
	}
	return nil
}

func Single(ctx context.Context, conf SingleConf) error {
	if config.Settings.Backoff.Enable && !conf.StatusOnly && !conf.LogoutOnly {
		return backoff.Run(ctx, config.BackoffConfig, func(_ context.Context) error {
			return doLogin(conf)
		})
	}
	return doLogin(conf)
}

func doLogin(conf SingleConf) error {
	logger := conf.Logger
	httpClient := http_client.ClientSelect(conf.Eth)
	client := drcom.New(&drcom.Conf{
		Https: config.Settings.Basic.Https,
		LoginInfo: drcom.LoginInfo{
			Form: *conf.Form,
			Meta: *conf.Meta,
		},
		Client:       httpClient,
		CustomHeader: config.Settings.CustomHeader,
		Logger:       logger.WithField(keys.LogLoginModule, "drcom"),
	})

	ethName := ""
	ethIP := ""
	if conf.Eth != nil {
		ethName = conf.Eth.Name
		ethIP = conf.Eth.IP
	}

	printRoutine := logger.Infoln
	if conf.IsOnlineDetectLogDebugLevel {
		printRoutine = logger.Debugln
	}

	printRoutine("正在检测深大宿舍区 Dr.COM 在线状态...")
	st, statusErr := client.LoginStatus()
	var statusIP, uid, nid string
	var online bool
	if statusErr != nil {
		logger.Warnf("查询 Dr.COM 状态失败 (%v)，将尝试自动探测 IP", statusErr)
	} else {
		online = st.Online
		statusIP = st.IP
		uid = st.UID
		nid = st.NID
	}

	clientIP, ipSrc, ipErr := client.ResolveIP(statusIP, ethIP)
	if ipErr != nil {
		saveRuntimeStatus(RuntimeStatus{
			Online:    online,
			UID:       uid,
			NID:       nid,
			Interface: ethName,
			LastError: ipErr.Error(),
			Message:   "无法获取校园网 IP",
		}, false)
		return fmt.Errorf("自动获取校园网 IP 失败: %w", ipErr)
	}
	logger.Debugf("校园网 IP: %s (来源: %s)", clientIP, ipSrc)

	if conf.LogoutOnly {
		logger.Infof("正在发送 Dr.COM 注销请求 (IP: %s)...", clientIP)
		resp, err := client.DoLogout(clientIP)
		if err != nil {
			return err
		}
		logger.Infof("注销响应: %s", resp.Raw)
		saveRuntimeStatus(RuntimeStatus{
			Online:    false,
			IP:        clientIP,
			IPSource:  ipSrc,
			Interface: ethName,
			Message:   "已手动注销",
		}, false)
		return nil
	}

	if conf.StatusOnly {
		if statusErr != nil {
			logger.Warnf("状态查询失败: %v | 探测到 IP: %s (%s)", statusErr, clientIP, ipSrc)
			return statusErr
		}
		if online {
			logger.Infof("当前状态: 已在线 | IP: %s (%s) | 账号: %s", clientIP, ipSrc, uid)
		} else {
			logger.Infof("当前状态: 未在线 | IP: %s (%s)", clientIP, ipSrc)
		}
		saveRuntimeStatus(RuntimeStatus{
			Online:    online,
			IP:        clientIP,
			IPSource:  ipSrc,
			UID:       uid,
			NID:       nid,
			Interface: ethName,
			Message:   statusText(online),
		}, false)
		return nil
	}

	if online && !conf.Meta.ForceLogin {
		if lastOnlineState == nil || !*lastOnlineState {
			logger.Infof("校园网已在线 (IP: %s, 账号: %s)", clientIP, uid)
		} else {
			logger.Debugf("校园网保持在线 (IP: %s, 账号: %s)", clientIP, uid)
		}
		v := true
		lastOnlineState = &v
		saveRuntimeStatus(RuntimeStatus{
			Online:    true,
			IP:        clientIP,
			IPSource:  ipSrc,
			UID:       uid,
			NID:       nid,
			Interface: ethName,
			Message:   "已在线",
		}, false)
		return nil
	}

	if online && conf.Meta.ForceLogin {
		logger.Debugf("强制保活模式：发送 Dr.COM 登录请求 (IP: %s)", clientIP)
	} else {
		logger.Infof("检测到校园网离线，正在登录深大 Dr.COM (IP: %s, 来源: %s)...", clientIP, ipSrc)
	}

	resp, err := client.DoLogin(clientIP)
	if err != nil {
		v := false
		lastOnlineState = &v
		saveRuntimeStatus(RuntimeStatus{
			Online:    false,
			IP:        clientIP,
			IPSource:  ipSrc,
			UID:       uid,
			NID:       nid,
			Interface: ethName,
			LastError: err.Error(),
			Message:   "登录失败",
		}, false)
		return err
	}

	v := true
	lastOnlineState = &v
	msg := resp.Message
	if msg == "" {
		msg = "登录成功"
	}
	if resp.AlreadyOnline {
		logger.Debugf("Dr.COM 返回已在线 (IP: %s): %s", clientIP, msg)
	} else {
		logger.Infof("深大 Dr.COM 登录成功 (IP: %s): %s", clientIP, msg)
	}
	saveRuntimeStatus(RuntimeStatus{
		Online:    true,
		IP:        clientIP,
		IPSource:  ipSrc,
		UID:       firstNonEmpty(uid, conf.Form.Username),
		NID:       nid,
		Interface: ethName,
		Message:   msg,
	}, !resp.AlreadyOnline)
	return nil
}

func statusText(online bool) string {
	if online {
		return "已在线"
	}
	return "未在线"
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
