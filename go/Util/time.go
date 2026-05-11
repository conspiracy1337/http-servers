package Util

import (
	"net/http"
	"time"
)

func GetCurrentTime() string {
	return time.Now().Format("15:04:05")
}

func GetHTTPDate(current time.Time) string {
	return current.Format(http.TimeFormat)
}