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
	fmt.Fprintf(os.Stderr, "%s.%03d [%c] %s: %s (%s:%d)\n", now.Format("15:04:05"), now.Nanosecond()/1e6, level, fn, msg, file, line)
}

func Errorf(format string, args ...any) { logf('E', format, args...) }
func Warnf(format string, args ...any)  { logf('W', format, args...) }
func Infof(format string, args ...any)  { logf('I', format, args...) }
func Debugf(format string, args ...any) { logf('D', format, args...) }
