package logger

import (
	"fmt"
	"log"
	"os"
)

type StdoutLogger struct {
	stdLog *log.Logger
}

func NewStdoutLogger() (Logger, error) {
	return &StdoutLogger{
		stdLog: log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile),
	}, nil
}

func (sl *StdoutLogger) Log(level string, message string) error {
	finalMsg := fmt.Sprintf("[%s] %s", level, message)
	return sl.stdLog.Output(2, finalMsg)
}

func (sl *StdoutLogger) Close() error {
	return nil
}
