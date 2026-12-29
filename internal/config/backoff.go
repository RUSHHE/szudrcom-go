package config

import (
	"time"

	"github.com/RUSHHE/szudrcom-go/internal/backoff"
	"github.com/RUSHHE/szudrcom-go/internal/config/keys"
)

var BackoffConfig backoff.Conf

func initBackoff() {
	setting := Settings.Backoff
	BackoffConfig = backoff.Conf{
		Logger:           Logger.WithField(keys.LogComponent, "backoff"),
		InitialDuration:  time.Duration(setting.InitialDuration) * time.Second,
		MaxDuration:      time.Duration(setting.MaxDuration) * time.Second,
		MaxRetry:         setting.MaxRetries,
		ExponentFactor:   setting.ExponentFactor,
		InterConstFactor: time.Duration(setting.InterConstFactor) * time.Second,
		OuterConstFactor: time.Duration(setting.OuterConstFactor) * time.Second,
	}
}
