package config

import (
	"github.com/RUSHHE/szudrcom-go/pkg/drcom"
)

var DefaultConfig = ConfFromFile{
	Form: drcom.LoginForm{
		PortalHost:    "172.30.255.42",
		LoginPort:     801,
		Username:      "",
		Password:      "",
		AccountPrefix: ",0,",
		UserType:      "",
		WlanUserIP:    "",
		WlanUserMAC:   "000000000000",
	},
	Meta: drcom.LoginMeta{
		IPDetectMode: "auto",
		SpeedtestURL: "http://www1.szu.edu.cn/nc/speedtest/",
		LoginMethod:  "1",
		JSVersion:    "4.1.3",
		TerminalType: "1",
		Lang:         "zh-cn",
		ForceLogin:   false,
	},
	Settings: SettingsConf{
		Basic: BasicConf{
			Https:          false,
			SkipCertVerify: false,
			Timeout:        5,
		},
		Guardian: GuardianConf{
			Enable:   true,
			Duration: 60,
		},
		Backoff: BackoffConf{
			Enable:          false,
			MaxRetries:      0,
			InitialDuration: 2,
			MaxDuration:     300,
			ExponentFactor:  1,
		},
		Log: LogConf{
			DebugLevel: false,
			WriteFile:  false,
			FilePath:   "./",
			FileName:   "szudrcom-go.log",
			MaxSizeKB:  256,
		},
		CustomHeader: map[string]any{
			"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/116.0.5845.141 Safari/537.36",
		},
	},
}
