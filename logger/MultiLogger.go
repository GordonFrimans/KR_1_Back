package logger

import (
	"errors"
	"sync"
)

type MultiLogger struct {
	loggers []Logger
	wg      sync.WaitGroup
	mu      sync.RWMutex // ← Добавляем мьютекс
	closed  bool         // ← Флаг закрытия
}

func NewMultiLogger(loggers ...Logger) Logger {
	return &MultiLogger{
		loggers: loggers,
	}
}

func (ml *MultiLogger) Log(level string, message string) error {
	ml.mu.RLock() // ← Читающий лок (не блокирует других Log())
	if ml.closed {
		ml.mu.RUnlock()
		return errors.New("logger is closed") // ← Возвращаем ошибку
	}
	ml.mu.RUnlock()

	// Теперь безопасно добавлять в WaitGroup
	for _, l := range ml.loggers {
		ml.wg.Add(1)
		go func(logger Logger) {
			defer ml.wg.Done()
			_ = logger.Log(level, message)
		}(l)
	}

	return nil
}

func (ml *MultiLogger) Close() error {
	ml.mu.Lock() // ← Полный лок (блокирует Log())
	if ml.closed {
		ml.mu.Unlock()
		return nil // Уже закрыт, ничего не делаем
	}
	ml.closed = true
	ml.mu.Unlock()

	// Ждем завершения всех горутин
	ml.wg.Wait()

	// Закрываем вложенные логгеры
	var firstErr error
	for _, l := range ml.loggers {
		if err := l.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}
