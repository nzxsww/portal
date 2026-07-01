package session

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

func closeCaller() string {
	pcs := make([]uintptr, 8)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		if frame.Function == "" {
			break
		}
		if shouldSkipCloseFrame(frame.Function) {
			if !more {
				break
			}
			continue
		}
		return fmt.Sprintf("%s (%s:%d)", frame.Function, filepath.Base(frame.File), frame.Line)
	}
	return "unknown"
}

func shouldSkipCloseFrame(fn string) bool {
	switch {
	case strings.HasPrefix(fn, "runtime."),
		strings.HasPrefix(fn, "sync.(*Once)."),
		strings.Contains(fn, "session.(*Session).Close"),
		strings.Contains(fn, "session.closeCaller"):
		return true
	default:
		return false
	}
}
