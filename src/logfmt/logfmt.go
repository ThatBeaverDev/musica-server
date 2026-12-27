package logfmt

import (
	"fmt"
	"strings"
	"time"
)

func Now() string {
	now := time.Now()
	return now.Format("2006-01-02 15:04:05")
}

func asStrings(values []any) []string {
	result := make([]string, len(values))

	for i, value := range values {
		result[i] = fmt.Sprint(value)
	}

	return result
}

func FormatLog(name string, values []any) string {
	strs := asStrings(values)

	pre := "[" + Now() + "] " + name + ": "
	msg := pre + strings.Join(strs, " ")

	return msg
}
