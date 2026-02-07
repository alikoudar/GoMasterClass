package main

import "fmt"

type LogLevel int

const (
	LogTrace = iota
	LogDebug
	LogInfo
	LogWarn
	LogError
)

var levelNames = []string{"TRACE", "DEBUG", "INFO", "WARN", "ERROR"}

func (l LogLevel) string() string {
	if l < LogTrace || l > LogError {
		return "UNKNOWN"
	}
	return levelNames[l]
}

func printLog(level LogLevel, message string) {
	fmt.Printf("Log level: %s, Message: %s\n", level.string(), message)
}
func main() {
	printLog(LogTrace, "This is a trace message.")
	printLog(LogDebug, "This is a debug message.")
	printLog(LogInfo, "This is an info message.")
	printLog(LogWarn, "This is a warning message")
	printLog(LogError, "This is an error message.")
	printLog(10, "This is an unknown log level message.")
}
