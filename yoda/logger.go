package yoda

import (
	"fmt"
	"os"

	"github.com/kyokomi/emoji"

	"cosmossdk.io/log"
)

type Logger struct {
	logger log.Logger
}

func NewLogger(level log.FilterFunc) *Logger {
	return &Logger{log.NewLogger(os.Stdout, log.FilterOption(level))}
}

func (l *Logger) Debug(format string, args ...interface{}) {
	l.logger.Debug(fmt.Sprintf(emoji.Sprint(format), args...))
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.logger.Info(fmt.Sprintf(emoji.Sprint(format), args...))
}

func (l *Logger) Error(format string, c *Context, args ...interface{}) {
	l.logger.Error(fmt.Sprintf(emoji.Sprint(format), args...))
	c.updateErrorCount(1)
}

func (l *Logger) With(keyvals ...interface{}) *Logger {
	return &Logger{logger: l.logger.With(keyvals...)}
}
