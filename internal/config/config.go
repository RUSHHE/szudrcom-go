package config

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/RUSHHE/szudrcom-go/internal/config/flags"
	"github.com/RUSHHE/szudrcom-go/internal/config/keys"
	"github.com/RUSHHE/szudrcom-go/pkg/drcom"
)

type ConfFromFile struct {
	Form     drcom.LoginForm `json:"form" yaml:"form"`
	Meta     drcom.LoginMeta `json:"meta" yaml:"meta"`
	Settings SettingsConf    `json:"settings" yaml:"settings"`
}

type (
	GuardianConf struct {
		Enable   bool `json:"enable" yaml:"enable"`
		Duration uint `json:"duration" yaml:"duration"`
	}

	BackoffConf struct {
		Enable           bool `json:"enable" yaml:"enable"`
		MaxRetries       uint `json:"max_retries" yaml:"max_retries"`
		InitialDuration  uint `json:"initial_duration" yaml:"initial_duration"`
		MaxDuration      uint `json:"max_duration" yaml:"max_duration"`
		ExponentFactor   uint `json:"exponent_factor" yaml:"exponent_factor"`
		InterConstFactor uint `json:"inter_const_factor" yaml:"inter_const_factor"`
		OuterConstFactor uint `json:"outer_const_factor" yaml:"outer_const_factor"`
	}

	BasicConf struct {
		Https              bool   `json:"https" yaml:"https"`
		SkipCertVerify     bool   `json:"skip_cert_verify" yaml:"skip_cert_verify"`
		UseProxy           bool   `json:"use_proxy" yaml:"use_proxy"`
		Timeout            uint   `json:"timeout" yaml:"timeout"`
		Interfaces         string `json:"interfaces" yaml:"interfaces"`
		InterfacesInterval uint   `json:"interfaces_interval" yaml:"interfaces_interval"`
		DNSServer          string `json:"dns_server" yaml:"dns_server"`
	}

	LogConf struct {
		DebugLevel bool   `json:"debug_level" yaml:"debug_level"`
		WriteFile  bool   `json:"write_file" yaml:"write_file"`
		FilePath   string `json:"log_path" yaml:"log_path"`
		FileName   string `json:"log_name" yaml:"log_name"`
		StatusFile string `json:"status_file,omitempty" yaml:"status_file,omitempty"`
		MaxSizeKB  uint   `json:"max_size_kb,omitempty" yaml:"max_size_kb,omitempty"`
	}

	SettingsConf struct {
		Basic          BasicConf                          `json:"basic" yaml:"basic"`
		Guardian       GuardianConf                       `json:"guardian" yaml:"guardian"`
		Backoff        BackoffConf                        `json:"backoff" yaml:"backoff"`
		Log            LogConf                            `json:"log" yaml:"log"`
		CustomHeader   map[string]any                     `json:"custom_header" yaml:"custom_header"`
		InterfaceForms map[string]drcom.LoginFormOverride `json:"interface_forms,omitempty" yaml:"interface_forms,omitempty"`
	}
)

var (
	Form     *drcom.LoginForm
	Meta     *drcom.LoginMeta
	Settings *SettingsConf
	Timeout  time.Duration
)

func Init() {
	initLogPre()
	logger := Logger.WithField(keys.LogComponent, "init")
	reader := newReaderFromPath(flags.Path)

	fileConf := DefaultConfig
	_, err := os.Stat(flags.Path)
	if errors.Is(err, os.ErrNotExist) {
		if flags.CheckStatus || flags.Logout {
			logger.Debugf("配置文件 %s 不存在，使用深大宿舍区 Dr.COM 默认配置执行", flags.Path)
		} else {
			data, mErr := reader.Marshal(&DefaultConfig)
			if mErr != nil {
				logger.Fatalln("生成配置文件失败：", mErr)
			}
			if wErr := os.WriteFile(flags.Path, data, 0600); wErr != nil {
				logger.Fatalln("写入配置文件失败：", wErr)
			}
			logger.Infof("已生成默认配置文件，请编辑 '%s' 填入深大校园网账号密码后重试", flags.Path)
			os.Exit(0)
		}
	} else if err != nil {
		logger.Fatalln("读取配置文件状态失败：", err)
	} else {
		data, rErr := os.ReadFile(flags.Path)
		if rErr != nil {
			logger.Fatalln("读取配置失败：", rErr)
		}
		if uErr := reader.Unmarshal(data, &fileConf); uErr != nil {
			logger.Fatalln("解析配置失败：", uErr)
		}
	}

	applyDefaults(&fileConf)

	Form = &fileConf.Form
	Meta = &fileConf.Meta
	Settings = &fileConf.Settings
	Timeout = time.Duration(Settings.Basic.Timeout) * time.Second

	if flags.Debug {
		Settings.Log.DebugLevel = true
	}

	initLogFinal()
	initBackoff()
}

func applyDefaults(c *ConfFromFile) {
	if strings.TrimSpace(c.Form.PortalHost) == "" {
		c.Form.PortalHost = DefaultConfig.Form.PortalHost
	}
	if c.Form.LoginPort <= 0 {
		c.Form.LoginPort = DefaultConfig.Form.LoginPort
	}
	if strings.TrimSpace(c.Form.WlanUserMAC) == "" {
		c.Form.WlanUserMAC = DefaultConfig.Form.WlanUserMAC
	}
	if strings.TrimSpace(c.Meta.IPDetectMode) == "" {
		c.Meta.IPDetectMode = DefaultConfig.Meta.IPDetectMode
	}
	if strings.TrimSpace(c.Meta.SpeedtestURL) == "" {
		c.Meta.SpeedtestURL = DefaultConfig.Meta.SpeedtestURL
	}
	if strings.TrimSpace(c.Meta.LoginMethod) == "" {
		c.Meta.LoginMethod = DefaultConfig.Meta.LoginMethod
	}
	if strings.TrimSpace(c.Meta.JSVersion) == "" {
		c.Meta.JSVersion = DefaultConfig.Meta.JSVersion
	}
	if strings.TrimSpace(c.Meta.TerminalType) == "" {
		c.Meta.TerminalType = DefaultConfig.Meta.TerminalType
	}
	if strings.TrimSpace(c.Meta.Lang) == "" {
		c.Meta.Lang = DefaultConfig.Meta.Lang
	}
	if c.Settings.Basic.Timeout == 0 {
		c.Settings.Basic.Timeout = DefaultConfig.Settings.Basic.Timeout
	}
	if c.Settings.Guardian.Duration == 0 {
		c.Settings.Guardian.Duration = DefaultConfig.Settings.Guardian.Duration
	}
	if c.Settings.Log.MaxSizeKB == 0 {
		c.Settings.Log.MaxSizeKB = DefaultConfig.Settings.Log.MaxSizeKB
	}
}
