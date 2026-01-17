package logger

import (
	"fmt"
)

const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorRed    = "\033[31m"
	colorCyan   = "\033[36m"
)

type Logger struct {
	noColors bool
	verbose  bool
}

func New(noColors, verbose bool) *Logger {
	return &Logger{
		noColors: noColors,
		verbose:  verbose,
	}
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.log(colorCyan, "[gomon] "+format, args...)
}

func (l *Logger) Success(format string, args ...interface{}) {
	l.log(colorGreen, "[gomon] "+format, args...)
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.log(colorRed, "[gomon] "+format, args...)
}

func (l *Logger) Warning(format string, args ...interface{}) {
	l.log(colorYellow, "[gomon] "+format, args...)
}

func (l *Logger) Debug(format string, args ...interface{}) {
	if !l.verbose {
		return
	}
	l.log(colorBlue, "[gomon] "+format, args...)
}

func (l *Logger) log(color, format string, args ...interface{}) {
	if l.noColors {
		color = ""
	}
	msg := fmt.Sprintf(format, args...)
	if color != "" {
		fmt.Printf("%s%s%s\n", color, msg, colorReset)
	} else {
		fmt.Println(msg)
	}
}
