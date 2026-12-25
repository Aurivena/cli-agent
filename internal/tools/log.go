package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type msgTypeLog string

const (
	ERROR msgTypeLog = "ERROR"
	WARN  msgTypeLog = "WARN"
	INFO  msgTypeLog = "INFO"
)

type Log struct {
	path string
}

func NewLog(path string) *Log {
	return &Log{
		path: path,
	}
}

func (l *Log) Write(msg string, typeMsg msgTypeLog) error {
	if err := l.Append(msg, typeMsg); err != nil {
		return err
	}
	_, err := fmt.Fprintln(os.Stderr, msg)
	return err
}

// Append writes only to the log file.
func (l *Log) Append(msg string, typeMsg msgTypeLog) error {
	if err := os.MkdirAll(filepath.Dir(l.path), 0o700); err != nil {
		return err
	}

	file, err := os.OpenFile(l.path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}

	defer file.Close()

	newLog := fmt.Sprintf("[TIME] - %s: [%s] %s\n", time.Now().UTC().String(), typeMsg, msg)

	_, err = file.Write([]byte(newLog))
	if err != nil {
		return err
	}

	return nil
}
