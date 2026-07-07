package utils

import (
	"fmt"

	"github.com/Dasongzi1366/AutoGo/utils"
)

// Tag 常量
const (
	TagMain    = "Main"
	TagState   = "State"
	TagTask    = "Task"
	TagVision  = "Vision"
	TagRecovery= "Recovery"
	TagInput   = "Input"
	TagApp     = "App"
)

func Info(tag string, v ...any) {
	utils.LogI(tag, fmt.Sprint(v...))
}

func Infof(tag string, format string, v ...any) {
	utils.LogI(tag, fmt.Sprintf(format, v...))
}

func Error(tag string, v ...any) {
	utils.LogE(tag, fmt.Sprint(v...))
}

func Errorf(tag string, format string, v ...any) {
	utils.LogE(tag, fmt.Sprintf(format, v...))
}
