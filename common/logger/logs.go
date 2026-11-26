package logger

import (
	"io"
	"log"
	"os"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/go-co-op/gocron"
)

var (
	logFilename *string

	logger *log.Logger
)

func InitLog() {
	logFilename = new(string)

	s := gocron.NewScheduler(time.Local)
	s.CronWithSeconds("0 0 0 * * *").Do(func() {
		openLogFile()
	})
	s.StartAsync()

	openLogFile()
}

func openLogFile() {
	filename := time.Now().Format("log_20060102.txt")
	if !strings.EqualFold(*logFilename, filename) {
		logDir := "./logs"
		if _, err := os.Stat(logDir); os.IsNotExist(err) {
			os.MkdirAll(logDir, os.ModePerm)
		}

		if logfile, err := os.OpenFile(path.Join(logDir, filename), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666); err == nil {
			logger = log.New(logfile, "", log.Ldate|log.Ltime)
			multiWriter := io.MultiWriter(logfile, os.Stdout)

			logger.SetOutput(multiWriter)

			logFilename = &filename
		}
	}
}

func WriteLogMessage(message ...any) {
	pc, _, line, _ := runtime.Caller(1)
	f := runtime.FuncForPC(pc)
	logger.Println(f.Name(), line, message)
}
