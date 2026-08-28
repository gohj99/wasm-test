package log

import "fmt"

type MyLogger struct{}

type logType interface {
	Log(string)
}

func (m MyLogger) Log(msg string) {
	fmt.Println(msg)
}

func log(message string) {
	var logger logType

	logger = MyLogger{}
	logger.Log(message)
}
