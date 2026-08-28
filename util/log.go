package util

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

var mu sync.Mutex

func logf(level byte, format string, args ...any) {
	now := time.Now()
	pc, file, line, ok := runtime.Caller(2)
	fn := "???"
	if ok {
		if f := runtime.FuncForPC(pc); f != nil {
			name := f.Name()
			if i := strings.LastIndexByte(name, '.'); i >= 0 {
				file = file[i+len("microps-go/"):]
			}
			fn = name
		}
	}
	msg := fmt.Sprintf(format, args...)
	mu.Lock()
	defer mu.Unlock()

	color := levelColor(level)
	reset := "\x1b[0m"
	fmt.Fprintf(os.Stderr,
		"%s.%03d %s[%c]%s %s: %s (%s:%d)\n",
		now.Format("15:04:05"), now.Nanosecond()/1e6,
		color, level, reset, fn, msg, file, line)
}

func Errorf(format string, args ...any) { logf('E', format, args...) }
func Warnf(format string, args ...any)  { logf('W', format, args...) }
func Infof(format string, args ...any)  { logf('I', format, args...) }
func Debugf(format string, args ...any) { logf('D', format, args...) }

// levelColor 書籍にはないが、色付けした方がわかりやすいため追加した
func levelColor(level byte) string {
	switch level {
	case 'E':
		return "\x1b[31m" // 赤
	case 'W':
		return "\x1b[33m" // 黄
	case 'I':
		return "\x1b[32m" // 緑
	case 'D':
		return "\x1b[36m" // シアン
	default:
		return ""
	}
}
