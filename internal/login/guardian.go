package login

import (
	"context"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/RUSHHE/szudrcom-go/internal/config"
	"github.com/RUSHHE/szudrcom-go/internal/config/keys"
)

// Guardian runs the periodic SZU Dr.COM login/keepalive loop until ctx is cancelled.
func Guardian(ctx context.Context, logger log.FieldLogger) {
	duration := time.Duration(config.Settings.Guardian.Duration) * time.Second
	logger.Infof("进入深大宿舍区 Dr.COM 守护模式，检查间隔=%s", duration)

	for {
		_ = Login(ctx, Conf{
			Logger:                      logger.WithField(keys.LogComponent, "login"),
			IsOnlineDetectLogDebugLevel: true,
		})

		timer := time.NewTimer(duration)
		select {
		case <-ctx.Done():
			timer.Stop()
			logger.Infoln("收到退出信号，守护进程已停止")
			return
		case <-timer.C:
		}
	}
}
