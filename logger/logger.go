package logger

import (
	"errors"
	"io"
)

// StdoutLogger - os.Stdout
// FileLogger - В файл (девфолт)
type Logger interface {
	Log(level string, message string) error
	io.Closer
}

func NewLogger(typ string) (Logger, error) {
	switch typ {

	case "StdoutLogger":
		return NewStdoutLogger()

	case "FileLogger":
		return NewFileLogger()
	default:
		return nil, errors.New("Не корректное имя логгера")
	}
}
