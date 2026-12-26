package utils

import (
	"log"
	"os"
)

func NewLogger() *log.Logger {
	return log.New(os.Stdout, "training-app: ", log.Ldate|log.Ltime|log.Lshortfile)
}
