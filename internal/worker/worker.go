package worker

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/r3tech-br/r3-print/internal/config"
	"github.com/r3tech-br/r3-print/internal/devmode"
	"github.com/r3tech-br/r3-print/internal/gestao"
	"github.com/r3tech-br/r3-print/internal/print"
	"github.com/r3tech-br/r3-print/internal/printers"
	"github.com/r3tech-br/r3-print/internal/version"
)

type Hooks struct {
	Log            func(string)
	Status         func(string)
	PrinterSummary func(int)
	VersionStatus  func(VersionStatus)
	UpdateAlert    func(published, downloadURL string)
}

type Agent struct {
	mu sync.Mutex
	cfg *config.Agent

	client *gestao.Client
	hooks  Hooks

	running            bool
	lastHeartbeat      time.Time
	currentClaimedJob  int
	mon                versionMonitor
}

func New(h Hooks) *Agent {
	return &Agent{
		cfg:    &config.Agent{},
		client: gestao.NewClient(),
		hooks:  h,
		running: true,
	}
}

func (a *Agent) SetConfig(c *config.Agent) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg = c
}

func (a *Agent) Config() config.Agent {
	a.mu.Lock()
	defer a.mu.Unlock()
	return *a.cfg
}

func (a *Agent) UpdateConfig(mut func(*config.Agent)) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	mut(a.cfg)
	return config.Save(a.cfg)
}

func (a *Agent) Stop() {
	a.running = false
}

func (a *Agent) Run() {
	for a.running {
		a.tick()
	}
}

func (a *Agent) tick() {
	cfg := a.Config()
	server := config.NormalizeServer(cfg.ServerURL)
	token := strings.TrimSpace(cfg.Token)

	snapshot := config.Agent{
		ServerURL:       server,
		Token:           token,
		PendingAckJobID: cfg.PendingAckJobID,
	}

	if server == "" || token == "" {
		a.status("Aguardando pareamento")
		time.Sleep(1500 * time.Millisecond)
		return
	}

	if time.Since(a.lastHeartbeat) >= 15*time.Second {
		if err := a.heartbeat(&snapshot); err != nil {
			a.fail(err)
			return
		}
		a.lastHeartbeat = time.Now()
	}

	if snapshot.PendingAckJobID > 0 {
		if err := a.tryAck(&snapshot, snapshot.PendingAckJobID); err != nil {
			a.fail(err)
			return
		}
		time.Sleep(time.Second)
		return
	}

	if err := a.pollJob(&snapshot); err != nil {
		a.fail(err)
	}
}

func (a *Agent) heartbeat(cfg *config.Agent) error {
	list, err := printers.List()
	if err != nil {
		return err
	}
	body := map[string]interface{}{
		"machine_name": printers.MachineName(),
		"version":      version.Version,
		"printers":     list,
	}
	resp, err := a.client.Request(cfg.ServerURL+"/r3-print-agent-api/heartbeat", http.MethodPost, body, cfg.Token)
	if err != nil {
		return err
	}
	if !gestao.GetBool(resp, "success") {
		return fmt.Errorf("%s", gestao.GetString(resp, "message", "Heartbeat rejeitado."))
	}
	if a.hooks.PrinterSummary != nil {
		a.hooks.PrinterSummary(len(list))
	}
	a.status("Online")
	a.maybeCheckPublishedRelease(cfg.ServerURL)
	return nil
}

func (a *Agent) tryAck(cfg *config.Agent, jobID int) error {
	resp, err := a.client.Request(
		fmt.Sprintf("%s/r3-print-agent-api/jobs/%d/ack", cfg.ServerURL, jobID),
		http.MethodPost, map[string]interface{}{}, cfg.Token)
	if err != nil {
		return err
	}
	if !gestao.GetBool(resp, "success") {
		return fmt.Errorf("%s", gestao.GetString(resp, "message", "Falha no ACK."))
	}
	_ = a.UpdateConfig(func(c *config.Agent) {
		c.PendingAckJobID = 0
	})
	a.mu.Lock()
	a.currentClaimedJob = 0
	a.mu.Unlock()
	a.logf("Job #%d confirmado no ERP.", jobID)
	a.status("Online — impressão confirmada")
	return nil
}

func (a *Agent) pollJob(cfg *config.Agent) error {
	resp, err := a.client.Request(cfg.ServerURL+"/r3-print-agent-api/jobs/next", http.MethodGet, nil, cfg.Token)
	if err != nil {
		return err
	}
	if !gestao.GetBool(resp, "success") {
		return fmt.Errorf("%s", gestao.GetString(resp, "message", "Falha ao consultar fila."))
	}
	job := gestao.JobMap(resp)
	if job == nil {
		a.status("Online — aguardando pedidos")
		time.Sleep(2 * time.Second)
		return nil
	}

	jobID := gestao.GetInt(job, "id")
	printer := gestao.GetString(job, "printer", "")
	payloadB64 := gestao.GetString(job, "payload_base64", "")
	if printer == "" {
		return fmt.Errorf("trabalho sem impressora configurada")
	}
	if !devmode.DryRun() {
		ok, err := printers.Exists(printer)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("impressora não encontrada: %s", printer)
		}
	}
	if payloadB64 == "" {
		return fmt.Errorf("trabalho sem conteúdo de impressão")
	}

	a.mu.Lock()
	a.currentClaimedJob = jobID
	a.mu.Unlock()

	a.status(fmt.Sprintf("Imprimindo job #%d em %s", jobID, printer))
	bytes, err := base64.StdEncoding.DecodeString(payloadB64)
	if err != nil {
		return err
	}

	jobType := gestao.GetString(job, "type", "")
	switch jobType {
	case "pdv_pdf_58", "pdv_pdf_80", "pdv_pdf_a4":
		paper := 0
		if jobType == "pdv_pdf_58" {
			paper = 58
		} else if jobType == "pdv_pdf_80" {
			paper = 80
		}
		copies := gestao.GetInt(job, "copies")
		if copies < 1 {
			copies = 1
		}
		if copies > 5 {
			copies = 5
		}
		if err := print.SendPDF(printer, bytes, fmt.Sprintf("R3 PDV #%d", jobID), paper, copies); err != nil {
			return err
		}
	default:
		if err := print.SendRaw(printer, bytes, fmt.Sprintf("R3 Food #%d", jobID)); err != nil {
			return err
		}
	}

	_ = a.UpdateConfig(func(c *config.Agent) {
		c.PendingAckJobID = jobID
	})
	a.mu.Lock()
	a.currentClaimedJob = 0
	a.mu.Unlock()

	a.logf("Job #%d enviado ao spooler: %s", jobID, printer)
	return a.tryAck(cfg, jobID)
}

func (a *Agent) fail(err error) {
	if isNetwork(err) {
		a.logf("Conexão: %v", err)
		a.status("Servidor indisponível — tentando novamente")
		time.Sleep(3 * time.Second)
		return
	}
	a.logf("ERRO: %v", err)
	a.status("Erro: " + err.Error())
	a.tryFailCurrent(err.Error())
	time.Sleep(4 * time.Second)
}

func isNetwork(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "connection") ||
		strings.Contains(msg, "no such host") ||
		strings.Contains(msg, "tls:")
}

func (a *Agent) tryFailCurrent(message string) {
	cfg := a.Config()
	a.mu.Lock()
	jobID := a.currentClaimedJob
	pending := cfg.PendingAckJobID
	token := cfg.Token
	server := config.NormalizeServer(cfg.ServerURL)
	a.mu.Unlock()

	if token == "" || pending > 0 || jobID <= 0 {
		return
	}
	if strings.TrimSpace(message) == "" {
		message = "Falha local de impressão."
	}
	resp, err := a.client.Request(
		fmt.Sprintf("%s/r3-print-agent-api/jobs/%d/fail", server, jobID),
		http.MethodPost,
		map[string]interface{}{"message": message},
		token,
	)
	if err != nil {
		a.logf("Não foi possível informar a falha do job ao ERP: %v", err)
		return
	}
	if gestao.GetBool(resp, "success") {
		a.mu.Lock()
		a.currentClaimedJob = 0
		a.mu.Unlock()
		a.logf("Falha do job #%d registrada no ERP.", jobID)
	}
}

func (a *Agent) Pair(server, code string) error {
	list, err := printers.List()
	if err != nil {
		return err
	}
	body := map[string]interface{}{
		"code":         code,
		"machine_name": printers.MachineName(),
		"version":      version.Version,
		"printers":     list,
	}
	resp, err := a.client.Request(server+"/r3-print-agent-api/pair", http.MethodPost, body, "")
	if err != nil {
		return err
	}
	if !gestao.GetBool(resp, "success") {
		return fmt.Errorf("%s", gestao.GetString(resp, "message", "Falha no pareamento."))
	}
	token := gestao.GetString(resp, "token", "")
	if token == "" {
		return fmt.Errorf("servidor não retornou token do agente")
	}
	_ = a.UpdateConfig(func(c *config.Agent) {
		c.ServerURL = server
		c.Token = token
		c.PendingAckJobID = 0
	})
	a.lastHeartbeat = time.Time{}
	a.logf("Pareamento concluído com sucesso.")
	a.status("Pareado — conectando...")
	go a.checkPublishedRelease(server)
	return nil
}

func (a *Agent) logf(format string, args ...interface{}) {
	if a.hooks.Log != nil {
		a.hooks.Log(fmt.Sprintf(format, args...))
	}
}

func (a *Agent) status(text string) {
	if a.hooks.Status != nil {
		a.hooks.Status(text)
	}
}