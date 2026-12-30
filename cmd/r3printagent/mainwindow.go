//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/r3tech-br/r3-print/internal/config"
	"github.com/r3tech-br/r3-print/internal/printers"
	"github.com/r3tech-br/r3-print/internal/startup"
	"github.com/r3tech-br/r3-print/internal/version"
	"github.com/r3tech-br/r3-print/internal/worker"
)

type AppWindow struct {
	mu   sync.Mutex
	ag   *worker.Agent
	cfg  *config.Agent

	win      *walk.MainWindow
	txtServer *walk.LineEdit
	txtCode   *walk.LineEdit
	btnPair   *walk.PushButton
	btnRefresh *walk.PushButton
	lstPrinters *walk.ListBox
	txtLog    *walk.TextEdit
	lblStatus *walk.Label
	lblDetail *walk.Label
	lblPrinter     *walk.Label
	lblVersionMeta *walk.Label
	ni             *walk.NotifyIcon
}

func RunMain() error {
	startup.BootLog("RunMain")
	already, err := startup.AcquireSingleInstance()
	if err != nil {
		return fmt.Errorf("não foi possível garantir instância única: %w", err)
	}
	if already {
		startup.BootLog("instancia existente — ativar janela")
		if !startup.ActivateExistingMainWindow() {
			ShowStartupInfo("O R3 Print Agent já está em execução.\n\nProcure o ícone perto do relógio do Windows ou encerre \"R3PrintAgent.exe\" no Gerenciador de tarefas para abrir outra cópia.")
		}
		return nil
	}

	cfg, _ := config.Load()
	mw := &AppWindow{cfg: cfg}
	mw.ag = worker.New(worker.Hooks{
		Log:            mw.appendLog,
		Status:         mw.setStatus,
		PrinterSummary: mw.setPrinterCount,
		VersionStatus:  mw.setVersionStatus,
		UpdateAlert:    mw.showUpdateAlert,
	})
	mw.ag.SetConfig(cfg)

	serverDefault := cfg.ServerURL
	if strings.TrimSpace(serverDefault) == "" {
		serverDefault = "https://gestao.r3tech.app.br/"
	}

	icon := loadIcon()

	err = MainWindow{
		AssignTo: &mw.win,
		Title:    "R3 Gestão Print Agent",
		MinSize:  Size{920, 620},
		Size:     Size{1100, 720},
		Layout:   VBox{MarginsZero: true, Spacing: 0},
		Icon:     icon,
		Children: []Widget{
			Composite{
				MaxSize: Size{0, 128},
				Layout:  HBox{Margins: Margins{26, 12, 26, 12}},
				Children: []Widget{
					Label{
						Text:      "R3 Gestão Print Agent",
						Font:      Font{Family: "Segoe UI", PointSize: 16, Bold: true},
						TextColor: walk.RGB(255, 255, 255),
					},
					HSpacer{},
					PushButton{
						Text:      "Abrir R3 Gestão",
						OnClicked: openGestaoSite,
					},
				},
			},
			Composite{
				Layout: HBox{Margins: Margins{18, 18, 18, 14}},
				Children: []Widget{
					Composite{
						Layout: VBox{},
						Children: []Widget{
							GroupBox{
								Title:  "Conexão com o R3 Gestão",
								Layout: VBox{},
								Children: []Widget{
									Label{Text: "Informe o servidor e o código de pareamento para conectar o agente."},
									Label{Text: "Servidor R3 Gestão"},
									LineEdit{AssignTo: &mw.txtServer, Text: serverDefault},
									Label{Text: "Código de pareamento"},
									Composite{
										Layout: HBox{},
										Children: []Widget{
											LineEdit{AssignTo: &mw.txtCode, MaxLength: 8},
											PushButton{
												AssignTo:  &mw.btnPair,
												Text:      "Parear",
												OnClicked: mw.pairClick,
											},
										},
									},
								},
							},
							GroupBox{
								Title:  "Impressoras detectadas",
								Layout: VBox{},
								Children: []Widget{
									Composite{
										Layout: HBox{},
										Children: []Widget{
											HSpacer{},
											PushButton{
												AssignTo:  &mw.btnRefresh,
												Text:      "Atualizar",
												OnClicked: mw.loadPrinters,
											},
										},
									},
									ListBox{AssignTo: &mw.lstPrinters},
								},
							},
						},
					},
					Composite{
						Layout: VBox{},
						Children: []Widget{
							GroupBox{
								Title:  "Status do agente",
								Layout: VBox{},
								Children: []Widget{
									Label{AssignTo: &mw.lblStatus, Text: "Iniciando", Font: Font{PointSize: 18, Bold: true}},
									Label{AssignTo: &mw.lblDetail, Text: "Preparando conexão..."},
									Label{AssignTo: &mw.lblPrinter, Text: "0 impressoras detectadas"},
									Label{Text: "Atualização segura: pareamento, token e servidor ficam preservados automaticamente."},
								},
							},
							GroupBox{
								Title:  "Atividade recente",
								Layout: VBox{},
								Children: []Widget{
									TextEdit{
										AssignTo: &mw.txtLog,
										ReadOnly: true,
										VScroll:  true,
									},
								},
							},
						},
					},
				},
			},
			Composite{
				MaxSize: Size{0, 52},
				Layout:  HBox{Margins: Margins{24, 0, 24, 0}},
				Children: []Widget{
					Composite{
						Layout: VBox{MarginsZero: true},
						Children: []Widget{
							Label{
								Text: fmt.Sprintf("R3 Gestão Print Agent   v%s", version.Version),
								Font: Font{Bold: true},
							},
							Label{
								AssignTo: &mw.lblVersionMeta,
								Text:     "Versão publicada no Gestão: aguardando consulta…",
							},
						},
					},
					HSpacer{},
					Label{Text: "Pode ser minimizado para a bandeja do sistema (system tray)."},
				},
			},
		},
	}.Create()

	if err != nil {
		startup.BootLog("MainWindow.Create erro: %v", err)
		return err
	}
	startup.BootLog("MainWindow.Create ok")
	mw.win.Show()
	_ = mw.win.SetFocus()

	mw.win.Closing().Attach(func(canceled *bool, reason walk.CloseReason) {
		if reason != walk.CloseReasonUser {
			return
		}
		if mw.ni == nil || os.Getenv("R3PRINT_TRAY") != "1" {
			mw.ag.Stop()
			return
		}
		*canceled = true
		mw.win.Hide()
		_ = mw.ni.ShowInfo("R3 Print Agent", "O agente continua executando perto do relógio.")
	})

	if strings.TrimSpace(cfg.Token) != "" {
		_ = startup.RegisterRunKey()
	}

	// Impressoras e worker só após o message loop (evita panic em walk.Enum/sync na subida).
	go func() {
		time.Sleep(400 * time.Millisecond)
		mw.loadPrinters()
	}()
	go mw.ag.Run()

	// Tray: walk.NewNotifyIcon pode panic no wndproc (USERDATA ainda nil). Só com opt-in.
	if os.Getenv("R3PRINT_TRAY") == "1" {
		go func() {
			time.Sleep(800 * time.Millisecond)
			mw.win.Synchronize(func() { mw.setupTrayIcon(icon) })
			startup.BootLog("tray configurado ni=%v", mw.ni != nil)
		}()
	} else {
		startup.BootLog("tray omitido (defina R3PRINT_TRAY=1 para bandeja)")
		go func() {
			time.Sleep(300 * time.Millisecond)
			mw.appendLog("Bandeja do sistema desativada nesta versão — mantenha a janela aberta ou use Fechar para sair.")
		}()
	}

	mw.win.Run()
	return nil
}

func (mw *AppWindow) setupTrayIcon(icon *walk.Icon) {
	defer func() {
		if r := recover(); r != nil {
			startup.BootLog("tray panic: %v", r)
			mw.ni = nil
			mw.appendLog("Bandeja do sistema indisponível (falha interna). A janela permanece aberta.")
		}
	}()
	ni, err := walk.NewNotifyIcon(mw.win)
	if err != nil {
		mw.appendLog("Bandeja do sistema indisponível: " + err.Error() + " — a janela permanece aberta; use Sair no menu para encerrar.")
		return
	}
	mw.ni = ni
	if icon != nil {
		_ = mw.ni.SetIcon(icon)
	}
	_ = mw.ni.SetToolTip("R3 Print Agent")
	openAction := walk.NewAction()
	_ = openAction.SetText("Abrir")
	openAction.Triggered().Attach(mw.showFromTray)
	_ = mw.ni.ContextMenu().Actions().Add(openAction)
	exitAction := walk.NewAction()
	_ = exitAction.SetText("Sair")
	exitAction.Triggered().Attach(mw.quit)
	_ = mw.ni.ContextMenu().Actions().Add(exitAction)
	ni.MouseDown().Attach(func(_ int, _ int, button walk.MouseButton) {
		if button == walk.LeftButton {
			mw.showFromTray()
		}
	})
	_ = mw.ni.SetVisible(true)
}

func loadIcon() *walk.Icon {
	candidates := []string{"assets/favicon.ico", "favicon.ico"}
	if exe, err := os.Executable(); err == nil {
		candidates = append([]string{
			filepath.Join(filepath.Dir(exe), "assets", "favicon.ico"),
		}, candidates...)
	}
	for _, p := range candidates {
		if ico, err := walk.NewIconFromFile(p); err == nil {
			return ico
		}
	}
	return nil
}

func openGestaoSite() {
	_ = exec.Command("cmd", "/c", "start", "", "https://gestao.r3tech.app.br/").Start()
}

func (mw *AppWindow) showFromTray() {
	mw.win.Show()
	_ = mw.win.SetFocus()
}

func (mw *AppWindow) quit() {
	mw.ag.Stop()
	if mw.ni != nil {
		mw.ni.SetVisible(false)
	}
	mw.win.Close()
	os.Exit(0)
}

func (mw *AppWindow) appendLog(line string) {
	if mw.txtLog == nil {
		return
	}
	ts := time.Now().Format("15:04:05")
	mw.win.Synchronize(func() {
		mw.txtLog.AppendText(fmt.Sprintf("%s  %s\r\n", ts, line))
	})
}

func (mw *AppWindow) setStatus(text string) {
	if mw.lblStatus == nil {
		return
	}
	main, detail := applyStatusVisual(text)
	mw.win.Synchronize(func() {
		mw.lblStatus.SetText(main)
		if mw.lblDetail != nil {
			mw.lblDetail.SetText(detail)
		}
		if mw.ni != nil {
			mw.ni.SetToolTip(shortTray(text))
		}
	})
}

func (mw *AppWindow) setVersionStatus(st worker.VersionStatus) {
	if mw.lblVersionMeta == nil {
		return
	}
	text := fmt.Sprintf("Versão publicada no Gestão: v%s", st.Published)
	if st.UpdateAvailable {
		text += " — há uma versão mais nova para download"
	} else if st.Published != "" {
		text += " — agente em dia"
	}
	mw.win.Synchronize(func() {
		mw.lblVersionMeta.SetText(text)
	})
}

func (mw *AppWindow) showUpdateAlert(published, download string) {
	msg := fmt.Sprintf(
		"O R3 Gestão publicou a versão %s do Print Agent.\n\nVocê está na v%s.\n\nBaixe em:\n%s",
		published, version.Version, download,
	)
	mw.win.Synchronize(func() {
		mw.appendLog(fmt.Sprintf("ATUALIZAÇÃO: versão %s disponível no Gestão.", published))
		if mw.ni != nil {
			_ = mw.ni.ShowWarning("Atualização do Print Agent", "Versão "+published+" disponível no R3 Gestão.")
		}
		walk.MsgBox(mw.win, "Atualização disponível", msg, walk.MsgBoxIconWarning)
	})
}

func (mw *AppWindow) setPrinterCount(n int) {
	if mw.lblPrinter == nil {
		return
	}
	mw.win.Synchronize(func() {
		mw.lblPrinter.SetText(fmt.Sprintf("%d impressora(s) detectada(s)", n))
	})
}

func (mw *AppWindow) loadPrinters() {
	go func() {
		list, err := printers.List()
		mw.win.Synchronize(func() {
			mw.applyPrintersList(list, err)
		})
	}()
}

func (mw *AppWindow) applyPrintersList(list []string, err error) {
	if err != nil {
		mw.appendLog("Falha ao listar impressoras: " + err.Error())
		return
	}
	if list == nil {
		list = []string{}
	}
	if mw.lstPrinters != nil {
		_ = mw.lstPrinters.SetModel(list)
	}
	if mw.lblPrinter != nil {
		mw.lblPrinter.SetText(fmt.Sprintf("%d impressora(s) detectada(s)", len(list)))
	}
	mw.appendLog(fmt.Sprintf("Impressoras detectadas: %d", len(list)))
}

func (mw *AppWindow) pairClick() {
	code := strings.ToUpper(strings.TrimSpace(mw.txtCode.Text()))
	server := config.NormalizeServer(mw.txtServer.Text())
	if server == "" || len(code) != 8 {
		walk.MsgBox(mw.win, "R3 Print Agent", "Informe o servidor e o código de 8 caracteres gerado no FOOD.", walk.MsgBoxIconWarning)
		return
	}
	mw.btnPair.SetEnabled(false)
	go func() {
		err := mw.ag.Pair(server, code)
		mw.win.Synchronize(func() {
			mw.btnPair.SetEnabled(true)
			if err != nil {
				mw.appendLog("ERRO PAREAMENTO: " + err.Error())
				mw.setStatus("Falha no pareamento")
				walk.MsgBox(mw.win, "R3 Print Agent", err.Error(), walk.MsgBoxIconError)
				return
			}
			_ = startup.RegisterRunKey()
			mw.txtCode.SetText("")
		})
	}()
}

func shortTray(text string) string {
	t := "R3 Print Agent - " + text
	if len(t) > 63 {
		return t[:63]
	}
	return t
}

func applyStatusVisual(text string) (main, detail string) {
	value := strings.TrimSpace(text)
	lower := strings.ToLower(value)
	main = value
	detail = ""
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
		detail = "Servidor indisponível. Tentando novamente..."
	case strings.Contains(lower, "pareado"):
		main = "Pareado"
		detail = "Conectando ao R3 Gestão..."
	case strings.Contains(lower, "aguardando pareamento"):
		main = "Não pareado"
		detail = "Gere um código no FOOD e informe acima."
	case strings.Contains(lower, "imprimindo"):
		main = "Imprimindo"
		detail = value
	default:
		if value != main {
			detail = value
		}
	}
	return main, detail
}