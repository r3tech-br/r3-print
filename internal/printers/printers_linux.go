//go:build !windows

package printers

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/r3tech-br/r3-print/internal/devmode"
)

func List() ([]string, error) {
	if out, err := exec.Command("lpstat", "-p").Output(); err == nil {
		names := parseLpstatP(out)
		if len(names) > 0 {
			return names, nil
		}
	}
	if out, err := exec.Command("lpstat", "-a").Output(); err == nil {
		names := parseLpstatA(out)
		if len(names) > 0 {
			return names, nil
		}
	}
	if devmode.DryRun() {
		return []string{"DRY-RUN"}, nil
	}
	return nil, fmt.Errorf("CUPS indisponível: instale cups, configure lpstat ou use R3_PRINT_DRY_RUN=1")
}

func parseLpstatP(out []byte) []string {
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "printer ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			names = append(names, fields[1])
		}
	}
	return names
}

func parseLpstatA(out []byte) []string {
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if i := strings.Index(line, " "); i > 0 {
			names = append(names, line[:i])
		}
	}
	return names
}

func Exists(name string) (bool, error) {
	if devmode.DryRun() {
		return true, nil
	}
	list, err := List()
	if err != nil {
		return false, err
	}
	for _, p := range list {
		if strings.EqualFold(p, name) {
			return true, nil
		}
	}
	return false, nil
}

func MachineName() string {
	host, err := os.Hostname()
	if err != nil {
		return "linux-agent"
	}
	return host
}