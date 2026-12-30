//go:build windows

package startup

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var bootLog sync.Mutex

// BootLog appenda linha em %LocalAppData%\R3Tech\PrintAgent\startup.log (sempre, mesmo com -H windowsgui).
func BootLog(format string, args ...any) {
	bootLog.Lock()
	defer bootLog.Unlock()
	line := fmt.Sprintf("%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
	base, err := os.UserCacheDir()
	if err != nil {
		return
	}
	dir := filepath.Join(base, "R3Tech", "PrintAgent")
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.OpenFile(filepath.Join(dir, "startup.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	_, _ = f.WriteString(line)
	_ = f.Close()
}