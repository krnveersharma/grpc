package logger

import (
	"log"
	"os"
	"time"
)

type Logger struct {
	log *log.Logger
}

func InitializeLogger() *Logger {
	return &Logger{
		log: log.New(os.Stdout, "", log.LstdFlags),
	}
}

func (l *Logger) WriteLog(msg string) {
	l.log.Println("TimeStamp: " + time.Now().String() + " Message: \n" + msg)
}

func (l *Logger) ErrorLog(msg string) {
	l.log.Println("TimeStamp: " + time.Now().String() + " ERROR: \n" + msg)
}
