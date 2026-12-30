//go:build !windows

package localui

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/r3tech-br/r3-print/internal/config"
	"github.com/r3tech-br/r3-print/internal/printers"
	"github.com/r3tech-br/r3-print/internal/version"
	"github.com/r3tech-br/r3-print/internal/worker"
)

const defaultAddr = "127.0.0.1:8769"

// Run inicia UI web local + worker (Linux / desenvolvimento).
func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	state := &appState{
		cfg:  cfg,
		logs: make([]string, 0, 128),
	}

	state.ag = worker.New(worker.Hooks{
		Log:            state.addLog,
		Status:         state.setStatus,
		PrinterSummary: state.setPrinterCount,
		VersionStatus:  state.setVersionStatus,
		UpdateAlert:    state.showUpdateAlert,
	})
	state.ag.SetConfig(cfg)

	go state.ag.Run()

	mux := http.NewServeMux()
	mux.HandleFunc("/", state.handleIndex)
	mux.HandleFunc("/api/state", state.handleState)
	mux.HandleFunc("/api/pair", state.handlePair)
	mux.HandleFunc("/api/printers", state.handlePrinters)

	addr := os.Getenv("R3_PRINT_UI_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	log.Printf("R3 Print Agent v%s — UI em http://%s (R3_PRINT_DRY_RUN=%v)", version.Version, addr, os.Getenv("R3_PRINT_DRY_RUN") != "")
	return http.ListenAndServe(addr, mux)
}

type appState struct {
	mu            sync.Mutex
	cfg           *config.Agent
	ag            *worker.Agent
	status        string
	statusDetail  string
	printerCount  int
	printerList        []string
	logs               []string
	publishedVersion   string
	downloadURL        string
	updateAvailable    bool
	updateBanner       string
}

func (s *appState) addLog(line string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ts := time.Now().Format("15:04:05")
	s.logs = append(s.logs, fmt.Sprintf("%s  %s", ts, line))
	if len(s.logs) > 400 {
		s.logs = s.logs[len(s.logs)-300:]
	}
}

func (s *appState) setStatus(text string) {
	main, detail := applyStatus(text)
	s.mu.Lock()
	s.status = main
	s.statusDetail = detail
	s.mu.Unlock()
}

func (s *appState) setPrinterCount(n int) {
	s.mu.Lock()
	s.printerCount = n
	s.mu.Unlock()
}

func (s *appState) setVersionStatus(st worker.VersionStatus) {
	s.mu.Lock()
	s.publishedVersion = st.Published
	s.downloadURL = st.DownloadURL
	s.updateAvailable = st.UpdateAvailable
	s.mu.Unlock()
}

func (s *appState) showUpdateAlert(published, download string) {
	s.mu.Lock()
	s.updateBanner = fmt.Sprintf("Nova versão %s publicada no Gestão (você está na v%s).", published, version.Version)
	s.mu.Unlock()
	s.addLog(fmt.Sprintf("ATUALIZAÇÃO: versão %s disponível — %s", published, download))
}

func (s *appState) handleState(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"version":            version.Version,
		"published_version":  s.publishedVersion,
		"download_url":       s.downloadURL,
		"update_available":   s.updateAvailable,
		"update_banner":      s.updateBanner,
		"status":             s.status,
		"status_detail":      s.statusDetail,
		"server":             s.cfg.ServerURL,
		"paired":             strings.TrimSpace(s.cfg.Token) != "",
		"printers":           s.printerList,
		"printer_count":      s.printerCount,
		"logs":               append([]string(nil), s.logs...),
		"dry_run":            os.Getenv("R3_PRINT_DRY_RUN") != "",
	})
}

func (s *appState) handlePair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Server string `json:"server"`
		Code   string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	server := config.NormalizeServer(body.Server)
	code := strings.ToUpper(strings.TrimSpace(body.Code))
	if server == "" || len(code) != 8 {
		http.Error(w, "servidor e código de 8 caracteres obrigatórios", http.StatusBadRequest)
		return
	}
	if err := s.ag.Pair(server, code); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	c := s.ag.Config()
	s.cfg = &c
	s.mu.Unlock()
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (s *appState) handlePrinters(w http.ResponseWriter, r *http.Request) {
	list, err := printers.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.mu.Lock()
	s.printerList = list
	s.printerCount = len(list)
	s.mu.Unlock()
	_ = json.NewEncoder(w).Encode(list)
}

func (s *appState) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexHTML))
}

func applyStatus(text string) (main, detail string) {
	value := strings.TrimSpace(text)
	lower := strings.ToLower(value)
	main = value
	switch {
	case strings.HasPrefix(lower, "online"):
		main = "Online"
		if strings.Contains(lower, "confirmada") {
			detail = "Impressão confirmada no ERP"
		} else {
			detail = "Aguardando pedidos"
		}
	case strings.Contains(lower, "erro") || strings.Contains(lower, "falha"):
		main = "Atenção"
		detail = value
	case strings.Contains(lower, "indisponível"):
		main = "Reconectando"
		detail = "Servidor indisponível"
	case strings.Contains(lower, "pareado"):
		main = "Pareado"
		detail = "Conectando ao R3 Gestão..."
	case strings.Contains(lower, "aguardando pareamento"):
		main = "Não pareado"
		detail = "Informe o código gerado no FOOD"
	case strings.Contains(lower, "imprimindo"):
		main = "Imprimindo"
		detail = value
	}
	return main, detail
}

const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>R3 Print Agent (Linux)</title>
<style>
body{font-family:Segoe UI,system-ui,sans-serif;background:#f4f7fb;margin:0;padding:1.5rem;color:#1f3150}
.card{background:#fff;border:1px solid #e0e7ef;border-radius:12px;padding:1.25rem;margin-bottom:1rem;max-width:960px}
h1{color:#0070e8;margin:0 0 .5rem}
label{display:block;font-weight:600;margin:.75rem 0 .25rem}
input{width:100%;max-width:420px;padding:.5rem;border:1px solid #cfd8e7;border-radius:6px}
button{background:#0070e8;color:#fff;border:0;padding:.55rem 1rem;border-radius:6px;font-weight:600;cursor:pointer;margin-top:.5rem}
#status{font-size:1.4rem;font-weight:700;color:#1c9648}
#log{background:#fff;border:1px solid #e0e7ef;height:220px;overflow:auto;font-size:.85rem;padding:.75rem;white-space:pre-wrap}
.tag{font-size:.85rem;color:#5d6f8e}
#verbar{font-size:.9rem;color:#24406b;margin:.25rem 0 1rem}
#updatebox{display:none;background:#fff4e5;border:1px solid #f0d9a8;padding:.75rem;border-radius:8px;margin-bottom:1rem}
</style>
</head>
<body>
<h1>R3 Gestão Print Agent</h1>
<p id="verbar" class="tag">Agente v…</p>
<div id="updatebox"></div>
<p class="tag">Modo desenvolvimento Linux — worker real, impressão via CUPS ou DRY-RUN (<code>R3_PRINT_DRY_RUN=1</code>)</p>
<div class="card">
<div id="status">Carregando…</div>
<div id="detail" class="tag"></div>
<div id="printers" class="tag"></div>
</div>
<div class="card">
<label>Servidor R3 Gestão</label>
<input id="server" placeholder="https://gestao.r3tech.app.br ou http://127.0.0.1:8088">
<label>Código de pareamento (8 caracteres)</label>
<input id="code" maxlength="8" autocomplete="off">
<button type="button" onclick="pair()">Parear</button>
<button type="button" onclick="refreshPrinters()">Atualizar impressoras</button>
</div>
<div class="card">
<label>Atividade recente</label>
<pre id="log"></pre>
</div>
<script>
async function refresh(){
  const r=await fetch('/api/state');
  const d=await r.json();
  document.getElementById('verbar').textContent='Agente v'+d.version+(d.published_version?(' · Gestão publicou v'+d.published_version+(d.update_available?' (atualização disponível)':' (em dia)')):' · versão no Gestão: aguardando…');
  const ub=document.getElementById('updatebox');
  if(d.update_banner){ub.style.display='block';ub.textContent=d.update_banner+(d.download_url?(' Download: '+d.download_url):'');}else{ub.style.display='none';}
  document.getElementById('status').textContent=d.status||'—';
  document.getElementById('detail').textContent=(d.status_detail||'')+(d.dry_run?' · DRY-RUN ativo':'');
  document.getElementById('printers').textContent='Impressoras: '+(d.printer_count||0)+(d.printers&&d.printers.length?(' ('+d.printers.join(', ')+')'):'');
  if(d.server) document.getElementById('server').value=d.server;
  document.getElementById('log').textContent=(d.logs||[]).join('\n');
}
async function pair(){
  const server=document.getElementById('server').value;
  const code=document.getElementById('code').value;
  const r=await fetch('/api/pair',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({server,code})});
  if(!r.ok){alert(await r.text());return;}
  document.getElementById('code').value='';
  refresh();
}
async function refreshPrinters(){
  await fetch('/api/printers');
  refresh();
}
refresh();
refreshPrinters();
setInterval(refresh,2000);
</script>
</body>
</html>`