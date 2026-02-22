package logger

import (
	"io"
	"os"
	"uytools/pkg/config" // Import the config package

	"github.com/sirupsen/logrus"
)

var Log = logrus.New()

// SetupFromConfig pulls settings directly from pkg/config
func SetupFromConfig() {
	// 1. Get values from the global AppConfig
	conf := config.AppConfig

	// 2. Configure the Screen (Standard Output)
	Log.SetOutput(os.Stdout)
	Log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
		ForceColors:   true,
	})
	Log.SetLevel(parseLevel(conf.Loglevel.Screen))

	// 3. Configure the File Output via a custom Hook
	file, err := os.OpenFile(conf.Dirs.LogDir, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		Log.AddHook(&FileHook{
			Writer:    file,
			FileLevel: parseLevel(conf.Loglevel.File),
			Formatter: &logrus.JSONFormatter{}, // JSON is better for file logs
		})
	} else {
		Log.Errorf("Failed to open log file %s: %v", conf.Dirs.LogDir, err)
	}
}

// FileHook allows us to send logs to a file at a different level than the screen
type FileHook struct {
	Writer    io.Writer
	FileLevel logrus.Level
	Formatter logrus.Formatter
}

func (h *FileHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *FileHook) Fire(entry *logrus.Entry) error {
	// Only write if the log entry level is important enough for the file
	if entry.Level <= h.FileLevel {
		line, err := h.Formatter.Format(entry)
		if err != nil {
			return err
		}
		_, err = h.Writer.Write(line)
		return err
	}
	return nil
}

func parseLevel(lvl string) logrus.Level {
	l, err := logrus.ParseLevel(lvl)
	if err != nil {
		return logrus.InfoLevel
	}
	return l
}
