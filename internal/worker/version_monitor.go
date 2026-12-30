package worker

import (
	"strings"
	"sync"

	"github.com/r3tech-br/r3-print/internal/gestao"
	"github.com/r3tech-br/r3-print/internal/version"
)

// VersionStatus resumo para a UI (agente local × versão publicada no Gestão).
type VersionStatus struct {
	Local           string
	Published       string
	DownloadURL     string
	UpdateAvailable bool
}

type versionMonitor struct {
	mu              sync.Mutex
	tick            int
	alertedFor      string
	lastStatus      VersionStatus
}

func (a *Agent) maybeCheckPublishedRelease(serverURL string) {
	a.mon.mu.Lock()
	a.mon.tick++
	do := a.mon.tick == 1 || a.mon.tick%8 == 0
	a.mon.mu.Unlock()
	if !do || strings.TrimSpace(serverURL) == "" {
		return
	}
	go a.checkPublishedRelease(serverURL)
}

func (a *Agent) checkPublishedRelease(serverURL string) {
	rel, err := gestao.FetchPublishedRelease(serverURL, a.client.HTTP)
	if err != nil {
		a.logf("Versão publicada: %v", err)
		return
	}
	pub := rel.Versao
	st := VersionStatus{
		Local:           version.Version,
		Published:       pub,
		DownloadURL:     rel.DownloadURL,
		UpdateAvailable: version.IsOlderThan(version.Version, pub),
	}
	a.mon.mu.Lock()
	a.mon.lastStatus = st
	shouldAlert := st.UpdateAvailable && a.mon.alertedFor != pub
	if shouldAlert {
		a.mon.alertedFor = pub
	}
	a.mon.mu.Unlock()

	if a.hooks.VersionStatus != nil {
		a.hooks.VersionStatus(st)
	}
	if shouldAlert && a.hooks.UpdateAlert != nil {
		a.hooks.UpdateAlert(pub, rel.DownloadURL)
	}
}