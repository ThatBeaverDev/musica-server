package logging

import (
	"fmt"
	"musica-server/src/config"
	"musica-server/src/logfmt"
	"os"
	"sync"
)

type Logger struct {
	DebugMode bool
	file      *os.File
	mutex     sync.Mutex
}

func New(config *config.Config) (*Logger, error) {
	logFile, err := os.OpenFile(config.LogFile, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	logFile.WriteString("\nNew instance at " + logfmt.Now() + "\n")

	return &Logger{
		DebugMode: config.DebugMode,
		file:      logFile,
		mutex:     sync.Mutex{},
	}, nil
}

func (logger *Logger) Debug(values ...any) {
	if !logger.DebugMode {
		return
	}

	logger.mutex.Lock()
	defer logger.mutex.Unlock()

	msg := logfmt.FormatLog("DEBUG", values)

	logger.file.WriteString(msg + "\n")
	fmt.Println(msg)
}

func (logger *Logger) Log(values ...any) {
	logger.mutex.Lock()
	defer logger.mutex.Unlock()

	msg := logfmt.FormatLog("INFO", values)

	logger.file.WriteString(msg + "\n")
	fmt.Println(msg)
}

func (logger *Logger) Warn(values ...any) {
	logger.mutex.Lock()
	defer logger.mutex.Unlock()

	msg := logfmt.FormatLog("WARNING", values)

	logger.file.WriteString(msg + "\n")
	fmt.Fprintln(os.Stderr, msg)
}

func (logger *Logger) Error(values ...any) {
	logger.mutex.Lock()
	defer logger.mutex.Unlock()

	msg := logfmt.FormatLog("ERROR", values)

	logger.file.WriteString(msg + "\n")
	fmt.Fprintln(os.Stderr, msg)
}
