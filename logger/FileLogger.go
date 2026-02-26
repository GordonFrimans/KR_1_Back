package logger

import (
	"fmt"
	"log"
	"os"
)

type FileLogger struct {
	FileLog *log.Logger
	file    *os.File
}

func NewFileLogger() (Logger, error) {
	file, err := os.OpenFile("logs.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o666)
	if err != nil {
		return nil, err
	}

	return &FileLogger{
		FileLog: log.New(file, "", log.LstdFlags|log.Lshortfile),
		file:    file, // Сохраняем файл
	}, nil
}

func (fl *FileLogger) Log(level string, message string) error {
	finalMsg := fmt.Sprintf("[%s] %s", level, message)
	return fl.FileLog.Output(2, finalMsg)
}

func (fl *FileLogger) Close() error {
	return fl.file.Close()
}
