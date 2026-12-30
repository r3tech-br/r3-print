package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Agent struct {
	ServerURL        string `json:"ServerUrl"`
	Token            string `json:"Token"`
	AgentID          int    `json:"AgentId"`
	AgentName        string `json:"AgentName"`
	SelectedPrinter  string `json:"SelectedPrinter"`
	PendingAckJobID  int    `json:"PendingAckJobId"`
}

func Dir() (string, error) {
	// Mesmo caminho do agente C#: %LocalAppData%\R3Tech\PrintAgent
	base, err := os.UserCacheDir()
	if err != nil {
		base, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}
	dir := filepath.Join(base, "R3Tech", "PrintAgent")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func Load() (*Agent, error) {
	path, err := Path()
	if err != nil {
		return &Agent{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Agent{}, nil
		}
		return &Agent{}, err
	}
	var c Agent
	if err := json.Unmarshal(data, &c); err != nil {
		return &Agent{}, nil
	}
	return &c, nil
}

func Save(c *Agent) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "config.json")
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		if err := os.Rename(tmp, path); err != nil {
			_ = os.Remove(path)
			return os.Rename(tmp, path)
		}
		return nil
	}
	return os.Rename(tmp, path)
}

func NormalizeServer(value string) string {
	v := stringsTrim(value)
	return trimTrailingSlash(v)
}

func stringsTrim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 {
		c := s[len(s)-1]
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			break
		}
		s = s[:len(s)-1]
	}
	return s
}

func trimTrailingSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}