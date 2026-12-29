package config

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	nested "github.com/antonfisher/nested-logrus-formatter"
	log "github.com/sirupsen/logrus"
	"github.com/RUSHHE/szudrcom-go/internal/config/keys"
)

var Logger *log.Logger

func newLogFormatter(noColors bool) log.Formatter {
	return &nested.Formatter{
		NoColors:        noColors,
		TimestampFormat: "2006-01-02 15:04:05",
	}
}

func initLogPre() {
	initLocalTimezone()
	Logger = log.New()
	Logger.SetFormatter(newLogFormatter(false))
}

// cappedFileWriter keeps log files bounded on router tmpfs/overlay filesystems.
type cappedFileWriter struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	file     *os.File
	size     int64
}

func newCappedFileWriter(filePath string, maxKB uint) (*cappedFileWriter, error) {
	if maxKB == 0 {
		maxKB = 256
	}
	f, err := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	var sz int64
	if err == nil {
		sz = st.Size()
	}
	return &cappedFileWriter{
		path:     filePath,
		maxBytes: int64(maxKB) * 1024,
		file:     f,
		size:     sz,
	}, nil
}

func (w *cappedFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.size+int64(len(p)) > w.maxBytes {
		w.trimLocked()
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *cappedFileWriter) trimLocked() {
	_ = w.file.Close()
	data, err := os.ReadFile(w.path)
	if err == nil && int64(len(data)) > w.maxBytes/2 {
		keep := data[len(data)-int(w.maxBytes/2):]
		if nl := bytes.IndexByte(keep, '\n'); nl >= 0 && nl+1 < len(keep) {
			keep = keep[nl+1:]
		}
		_ = os.WriteFile(w.path, keep, 0644)
		w.size = int64(len(keep))
	} else {
		_ = os.Truncate(w.path, 0)
		w.size = 0
	}
	f, err := os.OpenFile(w.path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err == nil {
		w.file = f
	}
}

func initLogFinal() {
	if Settings.Log.DebugLevel {
		Logger.SetLevel(log.DebugLevel)
	}

	logger := Logger.WithField(keys.LogComponent, "init-log")

	if Settings.Log.WriteFile {
		logDir := Settings.Log.FilePath
		if logDir == "" {
			logDir = "./"
		}
		if err := os.MkdirAll(logDir, 0755); err != nil {
			logger.Fatalln("创建日志目录失败:", err)
		}
		fileName := Settings.Log.FileName
		if fileName == "" {
			fileName = time.Now().Format("2006.01.02-15.04.05") + ".log"
		}
		fullPath := filepath.Join(logDir, fileName)
		writer, err := newCappedFileWriter(fullPath, Settings.Log.MaxSizeKB)
		if err != nil {
			logger.Fatalln("打开日志文件失败:", err)
		}
		Logger.SetFormatter(newLogFormatter(true))
		Logger.SetOutput(io.MultiWriter(os.Stdout, writer))
	}
}
