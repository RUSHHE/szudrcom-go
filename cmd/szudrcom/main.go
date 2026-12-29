package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/RUSHHE/szudrcom-go/internal/config"
	"github.com/RUSHHE/szudrcom-go/internal/config/flags"
	"github.com/RUSHHE/szudrcom-go/internal/config/keys"
	"github.com/RUSHHE/szudrcom-go/internal/login"
)

var Version = "1.0.0"

func main() {
	flags.Parse()

	if flags.ShowVersion {
		fmt.Printf("szudrcom-go %s\n", Version)
		return
	}

	config.Init()
	logger := config.Logger

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if config.Settings.Basic.Interfaces != "" {
		logger.Infoln("[多网卡模式]")
	}

	if flags.Logout {
		if err := login.Login(ctx, login.Conf{
			Logger:     logger.WithField(keys.LogComponent, "logout"),
			LogoutOnly: true,
		}); err != nil {
			logger.Fatalln("logout failed:", err)
		}
		return
	}

	if flags.CheckStatus {
		if err := login.Login(ctx, login.Conf{
			Logger:     logger.WithField(keys.LogComponent, "status"),
			StatusOnly: true,
		}); err != nil {
			logger.Fatalln("status check failed:", err)
		}
		return
	}

	if config.Settings.Guardian.Enable && !flags.Once {
		login.Guardian(ctx, logger.WithField(keys.LogComponent, "guard"))
		return
	}

	if err := login.Login(ctx, login.Conf{
		Logger:                      logger.WithField(keys.LogComponent, "login"),
		IsOnlineDetectLogDebugLevel: false,
	}); err != nil {
		logger.Fatalln("login failed:", err)
	}
}
