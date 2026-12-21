// Package leaktest fails a package's tests when a goroutine started by this module outlives them.
package leaktest

import (
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	modulePath    = "github.com/SyntaxNyah/AsyncAO/internal/"
	selfPath      = modulePath + "leaktest"
	stackBytes    = 8 << 20
	settleTimeout = 5 * time.Second
	settlePoll    = 100 * time.Millisecond
	stackSplit    = "\n\n"
)

// Main is a package's TestMain: it runs the tests, then exits non-zero and prints the stack of every goroutine of this
// module still running once every cleanup has run. A goroutine whose stack contains an entry of allowed is ignored.
func Main(m *testing.M, allowed ...string) {
	code := m.Run()
	if leaks := settle(allowed); len(leaks) > 0 {
		os.Stderr.WriteString("leaked goroutines after all cleanups:\n")
		for _, stack := range leaks {
			os.Stderr.WriteString(stack + "\n----\n")
		}
		code = 1
	}
	os.Exit(code)
}

// settle waits briefly for goroutines winding down on a close handshake, then returns what is left.
func settle(allowed []string) []string {
	deadline := time.Now().Add(settleTimeout)
	for {
		leaks := running(allowed)
		if len(leaks) == 0 || time.Now().After(deadline) {
			return leaks
		}
		time.Sleep(settlePoll)
	}
}

func running(allowed []string) []string {
	buf := make([]byte, stackBytes)
	n := runtime.Stack(buf, true)
	var leaks []string
	for _, stack := range strings.Split(string(buf[:n]), stackSplit) {
		if !strings.Contains(stack, modulePath) || strings.Contains(stack, selfPath) || isAllowed(stack, allowed) {
			continue
		}
		leaks = append(leaks, stack)
	}
	return leaks
}

func isAllowed(stack string, allowed []string) bool {
	for _, entry := range allowed {
		if strings.Contains(stack, entry) {
			return true
		}
	}
	return false
}
