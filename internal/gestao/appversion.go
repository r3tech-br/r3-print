package gestao

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/r3tech-br/r3-print/internal/version"
)

const AppDistribSlug = "r3-print"

// PublishedAppRelease resposta de GET /api/v1/public/apps/r3-print/versao.
type PublishedAppRelease struct {
	OK          bool   `json:"ok"`
	App         string `json:"app"`
	Nome        string `json:"nome"`
	Versao      string `json:"versao"`
	PublicadoEm string `json:"publicado_em"`
	DownloadURL string `json:"download_url"`
	Message     string `json:"message"`
}

func FetchPublishedRelease(serverURL string, httpClient *http.Client) (*PublishedAppRelease, error) {
	base := strings.TrimRight(strings.TrimSpace(serverURL), "/")
	if base == "" {
		return nil, fmt.Errorf("servidor não configurado")
	}
	url := base + "/api/v1/public/apps/" + AppDistribSlug + "/versao"
	client := httpClient
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", version.UserAgent())

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var out PublishedAppRelease
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if !out.OK {
		return nil, fmt.Errorf("%s", strings.TrimSpace(out.Message))
	}
	return &out, nil
}