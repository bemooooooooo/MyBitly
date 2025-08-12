package log

import (
	"log"
	"os"
)

// The ConfigureLog function opens a log file for writing and sets it
// as the output for the log package
// in Go.
func ConfigureLog() {
	file, err := os.OpenFile("C:\\Users\\PC\\source\\repos\\go_project\\MYbitly\\app\\app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal("Failed to open log file:", err)
	}
	log.SetOutput(file)
}

// The function Error logs a fatal error message
// from the provided error.
func Error(err string) {
	log.Panic(err)
}

// The Info function in Go logs the provided information using the log package.
func Info(inf string) {
	log.Println(inf)
}
