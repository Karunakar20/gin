package utils

import (
    "log"
    "os"
)

var Logger *log.Logger

func InitLogger() {
    os.MkdirAll("logs", 0755)

    file, err := os.OpenFile(
        "logs/app.log",
        os.O_CREATE|os.O_WRONLY|os.O_APPEND,
        0666,
    )

    if err != nil {
        log.Fatal("Failed to create log file:", err)
    }

    Logger = log.New(
        file,
        "APP: ",
        log.Ldate|log.Ltime|log.Lshortfile,
    )
}