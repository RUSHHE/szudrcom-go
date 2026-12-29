package backoff

import (
	"context"
	"math"
	"time"

	log "github.com/sirupsen/logrus"
)

type Conf struct {
	Logger           log.FieldLogger
	InitialDuration  time.Duration
	MaxDuration      time.Duration
	MaxRetry         uint
	ExponentFactor   uint
	InterConstFactor time.Duration
	OuterConstFactor time.Duration
}

// Run executes fn with exponential backoff matching BitSrunLoginGo's BackoffCli semantics,
// while honoring context cancellation for clean daemon shutdown.
func Run(ctx context.Context, conf Conf, fn func(context.Context) error) error {
	if conf.InitialDuration <= 0 {
		conf.InitialDuration = 2 * time.Second
	}
	if conf.MaxDuration <= 0 {
		conf.MaxDuration = 300 * time.Second
	}
	if conf.ExponentFactor == 0 {
		conf.ExponentFactor = 1
	}

	var attempt uint
	for {
		err := fn(ctx)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		attempt++
		if conf.MaxRetry > 0 && attempt >= conf.MaxRetry {
			return err
		}

		delay := computeDelay(conf, attempt)
		if conf.Logger != nil {
			conf.Logger.Warnf("第 %d 次尝试失败 (%v)，将在 %s 后重试", attempt, err, delay)
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func computeDelay(conf Conf, attempt uint) time.Duration {
	// Formula: min(MaxDuration, (InitialDuration + InterConstFactor) * 2^(ExponentFactor*(attempt-1)) + OuterConstFactor)
	base := float64(conf.InitialDuration + conf.InterConstFactor)
	exp := float64(conf.ExponentFactor) * float64(attempt-1)
	if exp > 30 {
		exp = 30
	}
	d := time.Duration(base*math.Pow(2, exp)) + conf.OuterConstFactor
	if d > conf.MaxDuration || d <= 0 {
		return conf.MaxDuration
	}
	return d
}
