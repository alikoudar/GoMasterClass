package main

import "fmt"

// const (
//
//	Sunday = iota + 1
//	Monday
//	Tuesday
//	Wednesday
//	Thursday
//	Friday
//	Saturday
//
// )
type LogLevel int

const (
	LogError LogLevel = iota
	LogWarn
	LogInfo
	LogDebug
	LogFatal
)

var (
	num       = 5
	str       = "Hello, World!"
	isChecked = true
)

func main() {
	fmt.Println(LogError)
	fmt.Println(LogWarn)
	fmt.Println(LogInfo)
	fmt.Println(LogDebug)
	fmt.Println(LogFatal)

	fmt.Println(num)
	fmt.Println(str)
	fmt.Println(isChecked)
}
