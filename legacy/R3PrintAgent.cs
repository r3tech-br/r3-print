using System;
using System.Collections;
using System.Collections.Generic;
using System.Drawing;
using System.Drawing.Printing;
using System.Drawing.Drawing2D;
using System.Diagnostics;
using System.Reflection;
using System.IO;
using System.Net;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;
using System.Web.Script.Serialization;
using System.Windows.Forms;
using Microsoft.Win32;

namespace R3Tech.PrintAgent
{
    internal static class BootLog
    {
        private static readonly object Gate = new object();
        private static string LogPath;

        private static string PathFile()
        {
            if (LogPath != null) return LogPath;
            var dir = System.IO.Path.Combine(
                Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),
                "R3Tech", "PrintAgent");
            Directory.CreateDirectory(dir);
            LogPath = System.IO.Path.Combine(dir, "startup.log");
            return LogPath;
        }

        internal static void Write(string format, params object[] args)
        {
            try
            {
                var line = DateTime.Now.ToString("yyyy-MM-dd HH:mm:ss") + " " + string.Format(format, args ?? new object[0]) + Environment.NewLine;
                lock (Gate)
                    File.AppendAllText(PathFile(), line, Encoding.UTF8);
            }
            catch { }
        }
    }

    internal static class SingleInstance
    {
        private const string MutexName = @"Local\R3Tech.R3PrintAgent.SingleInstance";
        private const string MainWindowTitle = "R3 Gestão Print Agent";
        private static Mutex mutex;

        [DllImport("user32.dll", CharSet = CharSet.Unicode)]
        private static extern IntPtr FindWindow(string lpClassName, string lpWindowName);

        [DllImport("user32.dll")]
        private static extern bool ShowWindow(IntPtr hWnd, int nCmdShow);

        [DllImport("user32.dll")]
        private static extern bool SetForegroundWindow(IntPtr hWnd);

        private const int SwRestore = 9;

        /// <summary>true = outra instância já está ativa (não é erro fatal).</summary>
        internal static bool TryAcquire()
        {
            bool created;
            mutex = new Mutex(true, MutexName, out created);
            if (created) return false;
            BootLog.Write("instancia existente (mutex {0})", MutexName);
            return true;
        }

        internal static bool ActivateMainWindow()
        {
            var hwnd = FindWindow(null, MainWindowTitle);
            if (hwnd == IntPtr.Zero) return false;
            ShowWindow(hwnd, SwRestore);
            SetForegroundWindow(hwnd);
            return true;
        }
    }

    internal static class Program
    {
        [DllImport("kernel32.dll")]
        private static extern bool AllocConsole();

        [STAThread]
        private static void Main()
        {
            BootLog.Write("main inicio pid={0}", Process.GetCurrentProcess().Id);
            if (string.Equals(Environment.GetEnvironmentVariable("R3PRINT_CONSOLE"), "1", StringComparison.Ordinal))
                AllocConsole();

            try
            {
                if (SingleInstance.TryAcquire())
                {
                    if (!SingleInstance.ActivateMainWindow())
                    {
                        MessageBox.Show(
                            "O R3 Print Agent já está em execução.\n\nProcure o ícone perto do relógio ou encerre \"R3PrintAgent.exe\" no Gerenciador de tarefas.",
                            "R3 Print Agent",
                            MessageBoxButtons.OK,
                            MessageBoxIcon.Information);
                    }
                    return;
                }

                ServicePointManager.SecurityProtocol = (SecurityProtocolType)3072;
                Application.EnableVisualStyles();
                Application.SetCompatibleTextRenderingDefault(false);
                Application.ThreadException += delegate(object s, ThreadExceptionEventArgs e)
                {
                    BootLog.Write("ThreadException: {0}", e.Exception);
                };
                AppDomain.CurrentDomain.UnhandledException += delegate(object s, UnhandledExceptionEventArgs e)
                {
                    BootLog.Write("UnhandledException: {0}", e.ExceptionObject);
                };

                Application.Run(new MainForm());
                BootLog.Write("RunMain ok (encerramento normal)");
            }
            catch (Exception ex)
            {
                BootLog.Write("panic: {0}", ex);
                MessageBox.Show(
                    "Erro interno ao iniciar.\n\n" + ex + "\n\nVeja startup.log em %LocalAppData%\\R3Tech\\PrintAgent",
                    "R3 Print Agent",
                    MessageBoxButtons.OK,
                    MessageBoxIcon.Error);
            }
        }
    }

    internal sealed class AgentConfig
    {
        public string ServerUrl { get; set; }
        public string Token { get; set; }
        public int AgentId { get; set; }
        public string AgentName { get; set; }
        public string SelectedPrinter { get; set; }
        public int PendingAckJobId { get; set; }
    }

    internal sealed class MainForm : Form
    {
        private const string Version = "2.0.0";
        private readonly JavaScriptSerializer json = new JavaScriptSerializer { MaxJsonLength = 12 * 1024 * 1024 };
        private readonly object configLock = new object();
        private readonly string configDir;
        private readonly string configPath;
        private AgentConfig config;
        private volatile bool running = true;
        private Thread worker;
        private DateTime lastHeartbeat = DateTime.MinValue;
        private volatile int currentClaimedJobId = 0;

        private TextBox txtServer;
        private TextBox txtCode;
        private Button btnPair;
        private Button btnRefresh;
        private Label lblStatus;
        private Label lblStatusDetail;
        private Label lblStatusIcon;
        private RoundedPanel statusCard;
        private Label lblPrinter;
        private ListBox lstPrinters;
        private TextBox txtLog;
        private NotifyIcon tray;

        public MainForm()
        {
            Text = "R3 Gestão Print Agent";
            Width = 1100;
            Height = 720;
            MinimumSize = new Size(920, 620);
            StartPosition = FormStartPosition.CenterScreen;
            BackColor = Color.FromArgb(244, 247, 251);
            Font = new Font("Segoe UI", 9F);
            AutoScaleMode = AutoScaleMode.Dpi;
            try { Icon = Icon.ExtractAssociatedIcon(Application.ExecutablePath); } catch { Icon = SystemIcons.Application; }

            configDir = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "R3Tech", "PrintAgent");
            configPath = Path.Combine(configDir, "config.json");
            Directory.CreateDirectory(configDir);
            config = LoadConfig();

            BuildUi();
            try
            {
                LoadPrinters();
            }
            catch (Exception ex)
            {
                BootLog.Write("LoadPrinters: {0}", ex.Message);
                Log("Falha ao listar impressoras: " + ex.Message);
            }
            txtServer.Text = string.IsNullOrWhiteSpace(config.ServerUrl) ? "https://gestao.r3tech.app.br/" : config.ServerUrl;
            UpdateStatus("Iniciando...");
            BootLog.Write("MainForm construído v{0}", Version);

            tray = new NotifyIcon();
            tray.Icon = Icon ?? SystemIcons.Application;
            tray.Text = "R3 Print Agent";
            tray.Visible = true;
            tray.DoubleClick += delegate { ShowFromTray(); };
            var menu = new ContextMenuStrip();
            menu.Items.Add("Abrir", null, delegate { ShowFromTray(); });
            menu.Items.Add("Sair", null, delegate { running = false; tray.Visible = false; Application.Exit(); });
            tray.ContextMenuStrip = menu;
            if (!string.IsNullOrWhiteSpace(config.Token)) RegisterStartup();

            FormClosing += OnFormClosing;
            Shown += delegate { StartWorker(); };
        }

        private void BuildUi()
        {
            SuspendLayout();

            var root = new TableLayoutPanel();
            root.Dock = DockStyle.Fill;
            root.Margin = new Padding(0);
            root.Padding = new Padding(0);
            root.RowCount = 3;
            root.ColumnCount = 1;
            root.RowStyles.Add(new RowStyle(SizeType.Absolute, 128));
            root.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
            root.RowStyles.Add(new RowStyle(SizeType.Absolute, 48));
            Controls.Add(root);

            var header = new Panel();
            header.Dock = DockStyle.Fill;
            header.BackColor = Color.FromArgb(0, 112, 232);
            header.Padding = new Padding(26, 12, 26, 12);
            root.Controls.Add(header, 0, 0);

            var headerGrid = new TableLayoutPanel();
            headerGrid.Dock = DockStyle.Fill;
            headerGrid.ColumnCount = 3;
            headerGrid.RowCount = 1;
            headerGrid.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute, 82));
            headerGrid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 100));
            headerGrid.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute, 170));
            header.Controls.Add(headerGrid);

            var logo = new PictureBox();
            logo.Dock = DockStyle.Fill;
            logo.Margin = new Padding(0, 4, 14, 4);
            logo.SizeMode = PictureBoxSizeMode.Zoom;
            logo.Image = LoadBrandLogo();
            headerGrid.Controls.Add(logo, 0, 0);

            var titleBox = new TableLayoutPanel();
            titleBox.Dock = DockStyle.Fill;
            titleBox.Margin = new Padding(0);
            titleBox.Padding = new Padding(0, 6, 0, 4);
            titleBox.RowCount = 3;
            titleBox.ColumnCount = 1;
            titleBox.RowStyles.Add(new RowStyle(SizeType.Absolute, 46));
            titleBox.RowStyles.Add(new RowStyle(SizeType.Absolute, 30));
            titleBox.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
            var title = new Label();
            title.Text = "R3 Gestão Print Agent";
            title.ForeColor = Color.White;
            title.Font = new Font("Segoe UI Semibold", 19F, FontStyle.Bold);
            title.Dock = DockStyle.Fill;
            title.Margin = new Padding(0);
            title.TextAlign = ContentAlignment.MiddleLeft;
            titleBox.Controls.Add(title, 0, 0);
            var subtitle = new Label();
            subtitle.Text = "Agente de impressão para o R3 Gestão";
            subtitle.ForeColor = Color.FromArgb(218, 236, 255);
            subtitle.Font = new Font("Segoe UI", 10.5F);
            subtitle.Dock = DockStyle.Fill;
            subtitle.Margin = new Padding(0);
            subtitle.TextAlign = ContentAlignment.MiddleLeft;
            titleBox.Controls.Add(subtitle, 0, 1);
            headerGrid.Controls.Add(titleBox, 1, 0);

            var btnSite = new Button();
            btnSite.Text = "Abrir R3 Gestão";
            btnSite.Dock = DockStyle.Fill;
            btnSite.Margin = new Padding(18, 18, 0, 18);
            btnSite.FlatStyle = FlatStyle.Flat;
            btnSite.FlatAppearance.BorderColor = Color.FromArgb(150, 210, 255);
            btnSite.FlatAppearance.BorderSize = 1;
            btnSite.BackColor = Color.FromArgb(0, 96, 205);
            btnSite.ForeColor = Color.White;
            btnSite.Font = new Font("Segoe UI Semibold", 9.5F, FontStyle.Bold);
            btnSite.Cursor = Cursors.Hand;
            btnSite.Click += delegate { OpenGestaoSite(); };
            headerGrid.Controls.Add(btnSite, 2, 0);

            var contentGrid = new TableLayoutPanel();
            contentGrid.Dock = DockStyle.Fill;
            contentGrid.Padding = new Padding(18, 18, 18, 14);
            contentGrid.ColumnCount = 2;
            contentGrid.RowCount = 1;
            contentGrid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 57));
            contentGrid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 43));
            root.Controls.Add(contentGrid, 0, 1);

            var left = new TableLayoutPanel();
            left.Dock = DockStyle.Fill;
            left.RowCount = 2;
            left.ColumnCount = 1;
            left.Margin = new Padding(0, 0, 8, 0);
            left.RowStyles.Add(new RowStyle(SizeType.Absolute, 238));
            left.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
            contentGrid.Controls.Add(left, 0, 0);

            var right = new TableLayoutPanel();
            right.Dock = DockStyle.Fill;
            right.RowCount = 2;
            right.ColumnCount = 1;
            right.Margin = new Padding(8, 0, 0, 0);
            right.RowStyles.Add(new RowStyle(SizeType.Absolute, 238));
            right.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
            contentGrid.Controls.Add(right, 1, 0);

            var connectionCard = CreateCard();
            connectionCard.Margin = new Padding(0, 0, 0, 9);
            left.Controls.Add(connectionCard, 0, 0);
            var connection = new TableLayoutPanel();
            connection.Dock = DockStyle.Fill;
            connection.RowCount = 7;
            connection.ColumnCount = 1;
            connection.RowStyles.Add(new RowStyle(SizeType.Absolute, 31));
            connection.RowStyles.Add(new RowStyle(SizeType.Absolute, 29));
            connection.RowStyles.Add(new RowStyle(SizeType.Absolute, 25));
            connection.RowStyles.Add(new RowStyle(SizeType.Absolute, 40));
            connection.RowStyles.Add(new RowStyle(SizeType.Absolute, 28));
            connection.RowStyles.Add(new RowStyle(SizeType.Absolute, 44));
            connection.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
            connectionCard.Controls.Add(connection);
            connection.Controls.Add(CardTitle("Conexão com o R3 Gestão"), 0, 0);
            connection.Controls.Add(CardSubtitle("Informe o servidor e o código de pareamento para conectar o agente."), 0, 1);
            connection.Controls.Add(FieldLabel("Servidor R3 Gestão"), 0, 2);
            txtServer = StyledTextBox();
            connection.Controls.Add(txtServer, 0, 3);
            connection.Controls.Add(FieldLabel("Código de pareamento"), 0, 4);
            var pairRow = new TableLayoutPanel();
            pairRow.Dock = DockStyle.Fill;
            pairRow.ColumnCount = 2;
            pairRow.RowCount = 1;
            pairRow.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 67));
            pairRow.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 33));
            txtCode = StyledTextBox();
            txtCode.CharacterCasing = CharacterCasing.Upper;
            txtCode.MaxLength = 8;
            txtCode.Margin = new Padding(0, 0, 8, 0);
            btnPair = PrimaryButton("Parear");
            btnPair.Margin = new Padding(8, 0, 0, 0);
            btnPair.Click += PairClick;
            pairRow.Controls.Add(txtCode, 0, 0);
            pairRow.Controls.Add(btnPair, 1, 0);
            connection.Controls.Add(pairRow, 0, 5);

            var printersCard = CreateCard();
            printersCard.Margin = new Padding(0, 9, 0, 0);
            left.Controls.Add(printersCard, 0, 1);
            var printersGrid = new TableLayoutPanel();
            printersGrid.Dock = DockStyle.Fill;
            printersGrid.RowCount = 3;
            printersGrid.ColumnCount = 1;
            printersGrid.RowStyles.Add(new RowStyle(SizeType.Absolute, 44));
            printersGrid.RowStyles.Add(new RowStyle(SizeType.Absolute, 30));
            printersGrid.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
            printersCard.Controls.Add(printersGrid);

            var printersHeader = new TableLayoutPanel();
            printersHeader.Dock = DockStyle.Fill;
            printersHeader.ColumnCount = 2;
            printersHeader.RowCount = 1;
            printersHeader.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 100));
            printersHeader.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute, 126));
            printersHeader.Controls.Add(CardTitle("Impressoras detectadas"), 0, 0);
            btnRefresh = SecondaryButton("Atualizar");
            btnRefresh.Margin = new Padding(6, 0, 0, 4);
            btnRefresh.Click += delegate { LoadPrinters(); };
            printersHeader.Controls.Add(btnRefresh, 1, 0);
            printersGrid.Controls.Add(printersHeader, 0, 0);
            printersGrid.Controls.Add(CardSubtitle("Impressoras disponíveis no Windows para receber os trabalhos do ERP."), 0, 1);
            lstPrinters = new ListBox();
            lstPrinters.Dock = DockStyle.Fill;
            lstPrinters.BorderStyle = BorderStyle.None;
            lstPrinters.BackColor = Color.White;
            lstPrinters.ForeColor = Color.FromArgb(28, 47, 82);
            lstPrinters.Font = new Font("Segoe UI", 10F);
            lstPrinters.DrawMode = DrawMode.OwnerDrawFixed;
            lstPrinters.ItemHeight = 38;
            lstPrinters.IntegralHeight = false;
            lstPrinters.DrawItem += PrinterListDrawItem;
            printersGrid.Controls.Add(lstPrinters, 0, 2);

            statusCard = CreateCard();
            statusCard.BackColor = Color.FromArgb(239, 251, 243);
            statusCard.BorderColor = Color.FromArgb(208, 235, 217);
            statusCard.Margin = new Padding(0, 0, 0, 9);
            right.Controls.Add(statusCard, 0, 0);
            var statusGrid = new TableLayoutPanel();
            statusGrid.Dock = DockStyle.Fill;
            statusGrid.RowCount = 4;
            statusGrid.ColumnCount = 1;
            statusGrid.RowStyles.Add(new RowStyle(SizeType.Absolute, 108));
            statusGrid.RowStyles.Add(new RowStyle(SizeType.Absolute, 1));
            statusGrid.RowStyles.Add(new RowStyle(SizeType.Absolute, 52));
            statusGrid.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
            statusCard.Controls.Add(statusGrid);

            var statusTop = new TableLayoutPanel();
            statusTop.Dock = DockStyle.Fill;
            statusTop.ColumnCount = 2;
            statusTop.RowCount = 1;
            statusTop.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute, 90));
            statusTop.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 100));
            lblStatusIcon = new Label();
            lblStatusIcon.Text = "✓";
            lblStatusIcon.Font = new Font("Segoe UI Symbol", 36F, FontStyle.Bold);
            lblStatusIcon.ForeColor = Color.FromArgb(34, 164, 84);
            lblStatusIcon.TextAlign = ContentAlignment.MiddleCenter;
            lblStatusIcon.Dock = DockStyle.Fill;
            statusTop.Controls.Add(lblStatusIcon, 0, 0);
            var statusTexts = new TableLayoutPanel();
            statusTexts.Dock = DockStyle.Fill;
            statusTexts.RowCount = 3;
            statusTexts.ColumnCount = 1;
            statusTexts.RowStyles.Add(new RowStyle(SizeType.Absolute, 25));
            statusTexts.RowStyles.Add(new RowStyle(SizeType.Absolute, 46));
            statusTexts.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
            var statusCaption = new Label();
            statusCaption.Text = "Status do agente";
            statusCaption.ForeColor = Color.FromArgb(38, 125, 73);
            statusCaption.Font = new Font("Segoe UI", 9.5F);
            statusCaption.Dock = DockStyle.Fill;
            statusCaption.TextAlign = ContentAlignment.BottomLeft;
            statusTexts.Controls.Add(statusCaption, 0, 0);
            lblStatus = new Label();
            lblStatus.Text = "Iniciando";
            lblStatus.ForeColor = Color.FromArgb(20, 126, 65);
            lblStatus.Font = new Font("Segoe UI Semibold", 24F, FontStyle.Bold);
            lblStatus.Dock = DockStyle.Fill;
            lblStatus.TextAlign = ContentAlignment.MiddleLeft;
            statusTexts.Controls.Add(lblStatus, 0, 1);
            lblStatusDetail = new Label();
            lblStatusDetail.Text = "Preparando conexão...";
            lblStatusDetail.ForeColor = Color.FromArgb(67, 92, 124);
            lblStatusDetail.Font = new Font("Segoe UI", 10F);
            lblStatusDetail.Dock = DockStyle.Fill;
            statusTexts.Controls.Add(lblStatusDetail, 0, 2);
            statusTop.Controls.Add(statusTexts, 1, 0);
            statusGrid.Controls.Add(statusTop, 0, 0);
            var divider = new Panel();
            divider.BackColor = Color.FromArgb(220, 229, 239);
            divider.Dock = DockStyle.Fill;
            statusGrid.Controls.Add(divider, 0, 1);
            var printerInfo = new TableLayoutPanel();
            printerInfo.Dock = DockStyle.Fill;
            printerInfo.ColumnCount = 2;
            printerInfo.RowCount = 1;
            printerInfo.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 63));
            printerInfo.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 37));
            var piLabel = new Label();
            piLabel.Text = "Impressoras do Windows";
            piLabel.ForeColor = Color.FromArgb(55, 76, 112);
            piLabel.Font = new Font("Segoe UI Semibold", 10F, FontStyle.Bold);
            piLabel.Dock = DockStyle.Fill;
            piLabel.TextAlign = ContentAlignment.MiddleLeft;
            printerInfo.Controls.Add(piLabel, 0, 0);
            lblPrinter = new Label();
            lblPrinter.Text = "0 impressoras detectadas";
            lblPrinter.ForeColor = Color.FromArgb(24, 56, 105);
            lblPrinter.Font = new Font("Segoe UI Semibold", 10.5F, FontStyle.Bold);
            lblPrinter.Dock = DockStyle.Fill;
            lblPrinter.TextAlign = ContentAlignment.MiddleRight;
            printerInfo.Controls.Add(lblPrinter, 1, 0);
            statusGrid.Controls.Add(printerInfo, 0, 2);
            var safeUpdate = new Label();
            safeUpdate.Text = "Atualização segura: pareamento, token e servidor ficam preservados automaticamente.";
            safeUpdate.ForeColor = Color.FromArgb(49, 101, 164);
            safeUpdate.BackColor = Color.FromArgb(232, 244, 255);
            safeUpdate.Font = new Font("Segoe UI", 8.8F);
            safeUpdate.Padding = new Padding(10, 8, 10, 8);
            safeUpdate.Dock = DockStyle.Fill;
            statusGrid.Controls.Add(safeUpdate, 0, 3);

            var activityCard = CreateCard();
            activityCard.Margin = new Padding(0, 9, 0, 0);
            right.Controls.Add(activityCard, 0, 1);
            var activity = new TableLayoutPanel();
            activity.Dock = DockStyle.Fill;
            activity.RowCount = 3;
            activity.ColumnCount = 1;
            activityCard.Controls.Add(activity);
            activity.RowStyles.Add(new RowStyle(SizeType.Absolute, 34));
            activity.RowStyles.Add(new RowStyle(SizeType.Absolute, 28));
            activity.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
            activity.Controls.Add(CardTitle("Atividade recente"), 0, 0);
            activity.Controls.Add(CardSubtitle("Últimos eventos do agente de impressão."), 0, 1);
            txtLog = new TextBox();
            txtLog.Multiline = true;
            txtLog.ReadOnly = true;
            txtLog.ScrollBars = ScrollBars.Vertical;
            txtLog.Dock = DockStyle.Fill;
            txtLog.BorderStyle = BorderStyle.None;
            txtLog.BackColor = Color.White;
            txtLog.ForeColor = Color.FromArgb(46, 68, 103);
            txtLog.Font = new Font("Segoe UI", 9.2F);
            activity.Controls.Add(txtLog, 0, 2);

            var footer = new Panel();
            footer.Dock = DockStyle.Fill;
            footer.BackColor = Color.White;
            footer.Padding = new Padding(24, 0, 24, 0);
            root.Controls.Add(footer, 0, 2);
            var footerGrid = new TableLayoutPanel();
            footerGrid.Dock = DockStyle.Fill;
            footerGrid.ColumnCount = 2;
            footerGrid.RowCount = 1;
            footerGrid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 50));
            footerGrid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 50));
            footer.Controls.Add(footerGrid);
            var version = new Label();
            version.Text = "R3 Gestão Print Agent   v" + Version;
            version.ForeColor = Color.FromArgb(66, 88, 124);
            version.Font = new Font("Segoe UI Semibold", 9F, FontStyle.Bold);
            version.Dock = DockStyle.Fill;
            version.TextAlign = ContentAlignment.MiddleLeft;
            footerGrid.Controls.Add(version, 0, 0);
            var trayHint = new Label();
            trayHint.Text = "Pode ser minimizado para a bandeja do sistema (system tray).";
            trayHint.ForeColor = Color.FromArgb(91, 108, 137);
            trayHint.Font = new Font("Segoe UI", 8.8F);
            trayHint.Dock = DockStyle.Fill;
            trayHint.TextAlign = ContentAlignment.MiddleRight;
            footerGrid.Controls.Add(trayHint, 1, 0);

            ResumeLayout(true);
        }

        private RoundedPanel CreateCard()
        {
            var card = new RoundedPanel();
            card.Dock = DockStyle.Fill;
            card.BackColor = Color.White;
            card.BorderColor = Color.FromArgb(224, 231, 239);
            card.BorderSize = 1;
            card.Radius = 16;
            card.Padding = new Padding(20, 16, 20, 16);
            return card;
        }

        private Label CardTitle(string text)
        {
            return new Label {
                Text = text,
                ForeColor = Color.FromArgb(20, 51, 99),
                Font = new Font("Segoe UI Semibold", 12.5F, FontStyle.Bold),
                Dock = DockStyle.Fill,
                TextAlign = ContentAlignment.MiddleLeft
            };
        }

        private Label CardSubtitle(string text)
        {
            return new Label {
                Text = text,
                ForeColor = Color.FromArgb(93, 111, 142),
                Font = new Font("Segoe UI", 9F),
                Dock = DockStyle.Fill,
                TextAlign = ContentAlignment.TopLeft
            };
        }

        private Label FieldLabel(string text)
        {
            return new Label {
                Text = text,
                ForeColor = Color.FromArgb(32, 53, 88),
                Font = new Font("Segoe UI Semibold", 9F, FontStyle.Bold),
                Dock = DockStyle.Fill,
                TextAlign = ContentAlignment.BottomLeft
            };
        }

        private TextBox StyledTextBox()
        {
            var box = new TextBox();
            box.Dock = DockStyle.Fill;
            box.BorderStyle = BorderStyle.FixedSingle;
            box.Font = new Font("Segoe UI", 10F);
            box.ForeColor = Color.FromArgb(31, 49, 80);
            box.BackColor = Color.White;
            return box;
        }

        private Button PrimaryButton(string text)
        {
            var button = new Button();
            button.Text = text;
            button.Dock = DockStyle.Fill;
            button.FlatStyle = FlatStyle.Flat;
            button.FlatAppearance.BorderSize = 0;
            button.BackColor = Color.FromArgb(0, 112, 232);
            button.ForeColor = Color.White;
            button.Font = new Font("Segoe UI Semibold", 10F, FontStyle.Bold);
            button.Cursor = Cursors.Hand;
            return button;
        }

        private Button SecondaryButton(string text)
        {
            var button = new Button();
            button.Text = text;
            button.Dock = DockStyle.Fill;
            button.FlatStyle = FlatStyle.Flat;
            button.FlatAppearance.BorderColor = Color.FromArgb(184, 207, 235);
            button.FlatAppearance.BorderSize = 1;
            button.BackColor = Color.White;
            button.ForeColor = Color.FromArgb(0, 96, 205);
            button.Font = new Font("Segoe UI Semibold", 9F, FontStyle.Bold);
            button.Cursor = Cursors.Hand;
            return button;
        }

        private Image LoadBrandLogo()
        {
            try
            {
                var asm = Assembly.GetExecutingAssembly();
                using (var stream = asm.GetManifestResourceStream("R3Tech.PrintAgent.R3Logo"))
                {
                    if (stream == null) return null;
                    using (var source = Image.FromStream(stream)) return new Bitmap(source);
                }
            }
            catch { return null; }
        }

        private void OpenGestaoSite()
        {
            try { Process.Start("https://gestao.r3tech.app.br/"); }
            catch (Exception ex) { Log("Não foi possível abrir o R3 Gestão: " + ex.Message); }
        }

        private void PrinterListDrawItem(object sender, DrawItemEventArgs e)
        {
            if (e.Index < 0) return;
            var selected = (e.State & DrawItemState.Selected) == DrawItemState.Selected;
            var back = selected ? Color.FromArgb(235, 245, 255) : Color.White;
            e.Graphics.FillRectangle(new SolidBrush(back), e.Bounds);
            e.Graphics.SmoothingMode = SmoothingMode.AntiAlias;
            var dotRect = new Rectangle(e.Bounds.Left + 8, e.Bounds.Top + 13, 10, 10);
            using (var brush = new SolidBrush(Color.FromArgb(0, 112, 232))) e.Graphics.FillEllipse(brush, dotRect);
            using (var brush = new SolidBrush(Color.FromArgb(31, 49, 80)))
            {
                e.Graphics.DrawString(Convert.ToString(lstPrinters.Items[e.Index]), lstPrinters.Font, brush, e.Bounds.Left + 28, e.Bounds.Top + 9);
            }
            using (var pen = new Pen(Color.FromArgb(236, 240, 245)))
                e.Graphics.DrawLine(pen, e.Bounds.Left + 28, e.Bounds.Bottom - 1, e.Bounds.Right - 8, e.Bounds.Bottom - 1);
            e.DrawFocusRectangle();
        }

        private void ApplyStatusVisual(string text)
        {
            if (lblStatus == null) return;
            var value = (text ?? "").Trim();
            var lower = value.ToLowerInvariant();
            var main = value;
            var detail = "";
            var accent = Color.FromArgb(0, 112, 232);
            var bg = Color.FromArgb(239, 246, 255);
            var border = Color.FromArgb(207, 225, 247);
            var icon = "•";

            if (lower.StartsWith("online"))
            {
                main = "Online";
                detail = lower.Contains("confirmada") ? "Impressão confirmada no ERP" : "Aguardando pedidos";
                accent = Color.FromArgb(27, 150, 72);
                bg = Color.FromArgb(239, 251, 243);
                border = Color.FromArgb(208, 235, 217);
                icon = "✓";
            }
            else if (lower.Contains("erro") || lower.Contains("falha"))
            {
                main = "Atenção";
                detail = value;
                accent = Color.FromArgb(205, 62, 62);
                bg = Color.FromArgb(255, 244, 244);
                border = Color.FromArgb(245, 211, 211);
                icon = "!";
            }
            else if (lower.Contains("indisponível"))
            {
                main = "Reconectando";
                detail = "Servidor indisponível. Tentando novamente...";
                accent = Color.FromArgb(211, 137, 29);
                bg = Color.FromArgb(255, 249, 235);
                border = Color.FromArgb(243, 226, 186);
                icon = "!";
            }
            else if (lower.Contains("pareado"))
            {
                main = "Pareado";
                detail = "Conectando ao R3 Gestão...";
                icon = "✓";
            }
            else if (lower.Contains("aguardando pareamento"))
            {
                main = "Não pareado";
                detail = "Gere um código no FOOD e informe acima.";
            }
            else if (lower.Contains("imprimindo"))
            {
                main = "Imprimindo";
                detail = value;
            }
            else
            {
                detail = value == main ? "" : value;
            }

            lblStatus.Text = main;
            if (lblStatusDetail != null) lblStatusDetail.Text = detail;
            if (lblStatusIcon != null) { lblStatusIcon.Text = icon; lblStatusIcon.ForeColor = accent; }
            lblStatus.ForeColor = accent;
            if (statusCard != null) { statusCard.BackColor = bg; statusCard.BorderColor = border; statusCard.Invalidate(); }
        }
        private void PairClick(object sender, EventArgs e)
        {
            var code = (txtCode.Text ?? "").Trim().ToUpperInvariant();
            var server = NormalizeServer(txtServer.Text);
            if (server == "" || code.Length != 8)
            {
                MessageBox.Show("Informe o servidor e o código de 8 caracteres gerado no FOOD.", "R3 Print Agent", MessageBoxButtons.OK, MessageBoxIcon.Warning);
                return;
            }

            btnPair.Enabled = false;
            ThreadPool.QueueUserWorkItem(delegate
            {
                try
                {
                    var body = new Dictionary<string, object>();
                    body["code"] = code;
                    body["machine_name"] = Environment.MachineName;
                    body["version"] = Version;
                    body["printers"] = GetPrinters();
                    var response = Request(server + "/r3-print-agent-api/pair", "POST", body, null);
                    var data = DeserializeObject(response);
                    if (!GetBool(data, "success"))
                        throw new Exception(GetString(data, "message", "Falha no pareamento."));

                    var token = GetString(data, "token", "");
                    if (token == "") throw new Exception("Servidor não retornou token do agente.");
                    lock (configLock)
                    {
                        config.ServerUrl = server;
                        config.Token = token;
                        config.PendingAckJobId = 0;
                        SaveConfig();
                    }
                    RegisterStartup();
                    Log("Pareamento concluído com sucesso.");
                    UpdateStatus("Pareado — conectando...");
                    txtCode.BeginInvoke((MethodInvoker)delegate { txtCode.Text = ""; });
                    lastHeartbeat = DateTime.MinValue;
                }
                catch (Exception ex)
                {
                    Log("ERRO PAREAMENTO: " + ex.Message);
                    UpdateStatus("Falha no pareamento");
                    BeginInvoke((MethodInvoker)delegate { MessageBox.Show(ex.Message, "R3 Print Agent", MessageBoxButtons.OK, MessageBoxIcon.Error); });
                }
                finally
                {
                    BeginInvoke((MethodInvoker)delegate { btnPair.Enabled = true; });
                }
            });
        }

        private void StartWorker()
        {
            if (worker != null) return;
            worker = new Thread(WorkerLoop);
            worker.IsBackground = true;
            worker.Name = "R3PrintAgentWorker";
            worker.Start();
        }

        private void WorkerLoop()
        {
            while (running)
            {
                try
                {
                    AgentConfig cfg;
                    lock (configLock)
                    {
                        cfg = new AgentConfig
                        {
                            ServerUrl = NormalizeServer(config.ServerUrl),
                            Token = config.Token,
                            PendingAckJobId = config.PendingAckJobId
                        };
                    }
                    if (string.IsNullOrWhiteSpace(cfg.ServerUrl) || string.IsNullOrWhiteSpace(cfg.Token))
                    {
                        UpdateStatus("Aguardando pareamento");
                        Thread.Sleep(1500);
                        continue;
                    }

                    if ((DateTime.UtcNow - lastHeartbeat).TotalSeconds >= 15)
                    {
                        Heartbeat(cfg);
                        lastHeartbeat = DateTime.UtcNow;
                    }

                    // Se já enviamos ao spooler e faltou apenas confirmar no ERP, nunca reimprime.
                    if (cfg.PendingAckJobId > 0)
                    {
                        TryAck(cfg, cfg.PendingAckJobId);
                        Thread.Sleep(1000);
                        continue;
                    }

                    var next = Request(cfg.ServerUrl + "/r3-print-agent-api/jobs/next", "GET", null, cfg.Token);
                    var data = DeserializeObject(next);
                    if (!GetBool(data, "success")) throw new Exception(GetString(data, "message", "Falha ao consultar fila."));
                    object jobObj;
                    if (!data.TryGetValue("job", out jobObj) || jobObj == null)
                    {
                        UpdateStatus("Online — aguardando pedidos");
                        Thread.Sleep(2000);
                        continue;
                    }
                    var job = jobObj as Dictionary<string, object>;
                    if (job == null)
                    {
                        UpdateStatus("Online — aguardando pedidos");
                        Thread.Sleep(2000);
                        continue;
                    }

                    var jobId = Convert.ToInt32(job["id"]);
                    currentClaimedJobId = jobId;
                    var printer = Convert.ToString(job["printer"] ?? "");
                    var payload = Convert.ToString(job["payload_base64"] ?? "");
                    if (printer == "") throw new Exception("Trabalho sem impressora configurada.");
                    if (!PrinterExists(printer)) throw new Exception("Impressora não encontrada no Windows: " + printer);
                    if (payload == "") throw new Exception("Trabalho sem conteúdo de impressão.");

                    UpdateStatus("Imprimindo job #" + jobId + " em " + printer);
                    var bytes = Convert.FromBase64String(payload);
                    var type = GetString(job, "type", "");
                    if (type == "pdv_pdf_58" || type == "pdv_pdf_80" || type == "pdv_pdf_a4")
                    {
                        int paperWidth = type == "pdv_pdf_58" ? 58 : (type == "pdv_pdf_80" ? 80 : 0);
                        object copies;
                        int count = job.TryGetValue("copies", out copies) ? Convert.ToInt32(copies) : 1;
                        PdfPrinter.Send(printer, bytes, "R3 PDV #" + jobId, paperWidth, Math.Max(1, Math.Min(5, count)));
                    }
                    else
                    {
                        RawPrinter.Send(printer, bytes, "R3 Food #" + jobId);
                    }

                    lock (configLock)
                    {
                        config.PendingAckJobId = jobId;
                        SaveConfig();
                        currentClaimedJobId = 0;
                    }
                    Log("Job #" + jobId + " enviado ao spooler: " + printer);
                    TryAck(cfg, jobId);
                }
                catch (WebException ex)
                {
                    Log("Conexão: " + WebError(ex));
                    UpdateStatus("Servidor indisponível — tentando novamente");
                    Thread.Sleep(3000);
                }
                catch (Exception ex)
                {
                    Log("ERRO: " + ex.Message);
                    UpdateStatus("Erro: " + ex.Message);
                    TryFailCurrent(ex.Message);
                    Thread.Sleep(4000);
                }
            }
        }

        private void Heartbeat(AgentConfig cfg)
        {
            var body = new Dictionary<string, object>();
            body["machine_name"] = Environment.MachineName;
            body["version"] = Version;
            var printers = GetPrinters();
            body["printers"] = printers;
            var response = Request(cfg.ServerUrl + "/r3-print-agent-api/heartbeat", "POST", body, cfg.Token);
            var data = DeserializeObject(response);
            if (!GetBool(data, "success")) throw new Exception(GetString(data, "message", "Heartbeat rejeitado."));
            if (lblPrinter != null)
            {
                lblPrinter.BeginInvoke((MethodInvoker)delegate
                {
                    lblPrinter.Text = printers.Count + " impressora(s) detectada(s)";
                });
            }
            UpdateStatus("Online");
        }

        private void TryAck(AgentConfig cfg, int jobId)
        {
            var response = Request(cfg.ServerUrl + "/r3-print-agent-api/jobs/" + jobId + "/ack", "POST", new Dictionary<string, object>(), cfg.Token);
            var data = DeserializeObject(response);
            if (!GetBool(data, "success")) throw new Exception(GetString(data, "message", "Falha no ACK."));
            lock (configLock)
            {
                config.PendingAckJobId = 0;
                SaveConfig();
                currentClaimedJobId = 0;
            }
            Log("Job #" + jobId + " confirmado no ERP.");
            UpdateStatus("Online — impressão confirmada");
        }

        private void TryFailCurrent(string message)
        {
            // Só devolve para a fila jobs que ainda NÃO chegaram ao spooler.
            // Depois de RawPrinter.Send, PendingAckJobId protege contra reimpressão.
            try
            {
                AgentConfig cfg;
                lock (configLock) cfg = config;
                var jobId = currentClaimedJobId;
                if (cfg == null || string.IsNullOrWhiteSpace(cfg.Token) || cfg.PendingAckJobId > 0 || jobId <= 0) return;

                var body = new Dictionary<string, object>();
                body["message"] = string.IsNullOrWhiteSpace(message) ? "Falha local de impressão." : message;
                var response = Request(cfg.ServerUrl + "/r3-print-agent-api/jobs/" + jobId + "/fail", "POST", body, cfg.Token);
                var data = DeserializeObject(response);
                if (GetBool(data, "success"))
                {
                    currentClaimedJobId = 0;
                    Log("Falha do job #" + jobId + " registrada no ERP.");
                }
            }
            catch (Exception ex)
            {
                Log("Não foi possível informar a falha do job ao ERP: " + ex.Message);
            }
        }

        private string Request(string url, string method, object body, string token)
        {
            var req = (HttpWebRequest)WebRequest.Create(url);
            req.Method = method;
            req.Accept = "application/json";
            req.ContentType = "application/json; charset=utf-8";
            req.UserAgent = "R3PrintAgent/" + Version;
            req.Timeout = 12000;
            req.ReadWriteTimeout = 12000;
            if (!string.IsNullOrWhiteSpace(token)) req.Headers[HttpRequestHeader.Authorization] = "Bearer " + token;

            if (body != null && method != "GET")
            {
                var payload = Encoding.UTF8.GetBytes(json.Serialize(body));
                req.ContentLength = payload.Length;
                using (var stream = req.GetRequestStream()) stream.Write(payload, 0, payload.Length);
            }

            try
            {
                using (var resp = (HttpWebResponse)req.GetResponse())
                using (var sr = new StreamReader(resp.GetResponseStream(), Encoding.UTF8))
                    return sr.ReadToEnd();
            }
            catch (WebException ex)
            {
                if (ex.Response != null)
                {
                    using (var sr = new StreamReader(ex.Response.GetResponseStream(), Encoding.UTF8))
                    {
                        var text = sr.ReadToEnd();
                        throw new Exception("HTTP: " + text, ex);
                    }
                }
                throw;
            }
        }

        private Dictionary<string, object> DeserializeObject(string text)
        {
            var obj = json.DeserializeObject(text) as Dictionary<string, object>;
            if (obj == null) throw new Exception("Resposta inválida do servidor.");
            return obj;
        }

        private static bool GetBool(Dictionary<string, object> d, string key)
        {
            object o; return d.TryGetValue(key, out o) && o != null && Convert.ToBoolean(o);
        }

        private static string GetString(Dictionary<string, object> d, string key, string fallback)
        {
            object o; return d.TryGetValue(key, out o) && o != null ? Convert.ToString(o) : fallback;
        }

        private List<string> GetPrinters()
        {
            var result = new List<string>();
            try
            {
                foreach (string p in PrinterSettings.InstalledPrinters)
                {
                    if (!string.IsNullOrWhiteSpace(p))
                        result.Add(p);
                }
            }
            catch (Exception ex)
            {
                BootLog.Write("GetPrinters: {0}", ex.Message);
            }
            return result;
        }

        private bool PrinterExists(string name)
        {
            try
            {
                foreach (string p in PrinterSettings.InstalledPrinters)
                    if (string.Equals(p, name, StringComparison.OrdinalIgnoreCase)) return true;
            }
            catch (Exception ex)
            {
                BootLog.Write("PrinterExists: {0}", ex.Message);
            }
            return false;
        }

        private void LoadPrinters()
        {
            var printers = GetPrinters() ?? new List<string>();
            if (lstPrinters == null) return;
            lstPrinters.Items.Clear();
            foreach (var p in printers) lstPrinters.Items.Add(p);
            if (lblPrinter != null) lblPrinter.Text = printers.Count + " impressora(s) detectada(s)";
            Log("Impressoras detectadas: " + printers.Count);
        }

        private AgentConfig LoadConfig()
        {
            try
            {
                if (File.Exists(configPath))
                {
                    var c = json.Deserialize<AgentConfig>(File.ReadAllText(configPath, Encoding.UTF8));
                    if (c != null) return c;
                }
            }
            catch { }
            return new AgentConfig();
        }

        private void SaveConfig()
        {
            Directory.CreateDirectory(configDir);
            var temporaryPath = configPath + ".tmp";
            File.WriteAllText(temporaryPath, json.Serialize(config), new UTF8Encoding(false));
            if (File.Exists(configPath))
                File.Replace(temporaryPath, configPath, null);
            else
                File.Move(temporaryPath, configPath);
        }

        private void RegisterStartup()
        {
            try
            {
                using (var key = Registry.CurrentUser.CreateSubKey(@"Software\Microsoft\Windows\CurrentVersion\Run"))
                    key.SetValue("R3PrintAgent", "\"" + Application.ExecutablePath + "\"");
            }
            catch (Exception ex) { Log("Não foi possível registrar inicialização automática: " + ex.Message); }
        }

        private static string NormalizeServer(string value)
        {
            value = (value ?? "").Trim();
            while (value.EndsWith("/")) value = value.Substring(0, value.Length - 1);
            return value;
        }

        private void UpdateStatus(string text)
        {
            if (IsDisposed) return;
            try
            {
                MethodInvoker update = delegate
                {
                    ApplyStatusVisual(text);
                    if (tray != null) tray.Text = ShortTray(text);
                };
                if (lblStatus != null && lblStatus.InvokeRequired) lblStatus.BeginInvoke(update);
                else update();
            }
            catch { }
        }

        private static string ShortTray(string text)
        {
            var t = "R3 Print Agent - " + text;
            return t.Length > 63 ? t.Substring(0, 63) : t;
        }

        private void Log(string text)
        {
            if (txtLog == null || IsDisposed) return;
            var line = DateTime.Now.ToString("HH:mm:ss") + "  " + text + Environment.NewLine;
            try
            {
                if (txtLog.InvokeRequired) txtLog.BeginInvoke((MethodInvoker)delegate { txtLog.AppendText(line); });
                else txtLog.AppendText(line);
            }
            catch { }
        }

        private static string WebError(WebException ex)
        {
            return ex.Status + " - " + ex.Message;
        }

        private void OnFormClosing(object sender, FormClosingEventArgs e)
        {
            if (e.CloseReason == CloseReason.UserClosing)
            {
                e.Cancel = true;
                Hide();
                tray.ShowBalloonTip(1500, "R3 Print Agent", "O agente continua executando perto do relógio.", ToolTipIcon.Info);
            }
            else
            {
                running = false;
                if (tray != null) tray.Visible = false;
            }
        }

        private void ShowFromTray()
        {
            Show();
            WindowState = FormWindowState.Normal;
            Activate();
        }
    }

    internal sealed class RoundedPanel : Panel
    {
        public int Radius { get; set; }
        public int BorderSize { get; set; }
        public Color BorderColor { get; set; }

        public RoundedPanel()
        {
            Radius = 16;
            BorderSize = 1;
            BorderColor = Color.FromArgb(224, 231, 239);
            DoubleBuffered = true;
            Resize += delegate { UpdateRegion(); };
        }

        private GraphicsPath CreatePath(Rectangle rect, int radius)
        {
            var path = new GraphicsPath();
            var diameter = Math.Max(2, radius * 2);
            var arc = new Rectangle(rect.Location, new Size(diameter, diameter));
            path.AddArc(arc, 180, 90);
            arc.X = rect.Right - diameter;
            path.AddArc(arc, 270, 90);
            arc.Y = rect.Bottom - diameter;
            path.AddArc(arc, 0, 90);
            arc.X = rect.Left;
            path.AddArc(arc, 90, 90);
            path.CloseFigure();
            return path;
        }

        private void UpdateRegion()
        {
            if (Width <= 0 || Height <= 0) return;
            using (var path = CreatePath(new Rectangle(0, 0, Width, Height), Radius))
            {
                var old = Region;
                Region = new Region(path);
                if (old != null) old.Dispose();
            }
        }

        protected override void OnPaint(PaintEventArgs e)
        {
            base.OnPaint(e);
            e.Graphics.SmoothingMode = SmoothingMode.AntiAlias;
            if (BorderSize > 0)
            {
                var rect = new Rectangle(BorderSize / 2, BorderSize / 2, Width - BorderSize - 1, Height - BorderSize - 1);
                using (var path = CreatePath(rect, Radius))
                using (var pen = new Pen(BorderColor, BorderSize))
                    e.Graphics.DrawPath(pen, path);
            }
        }
    }
    internal static class PdfPrinter
    {
        public static void Send(string printer, byte[] bytes, string documentName, int paperWidth, int copies)
        {
            using (var stream = new Windows.Storage.Streams.InMemoryRandomAccessStream())
            {
                using (var writer = new Windows.Storage.Streams.DataWriter(stream))
                {
                    writer.WriteBytes(bytes);
                    System.WindowsRuntimeSystemExtensions.AsTask(writer.StoreAsync()).GetAwaiter().GetResult();
                    writer.DetachStream();
                }
                stream.Seek(0);
                var pdf = System.WindowsRuntimeSystemExtensions.AsTask(
                    Windows.Data.Pdf.PdfDocument.LoadFromStreamAsync(stream)).GetAwaiter().GetResult();

                using (var document = new PrintDocument())
                {
                    document.PrinterSettings.PrinterName = printer;
                    if (!document.PrinterSettings.IsValid)
                        throw new InvalidOperationException("Impressora inválida: " + printer);

                    if (pdf.PageCount == 0) throw new InvalidDataException("PDF sem páginas.");
                    document.DocumentName = documentName;
                    document.PrintController = new StandardPrintController();
                    document.DefaultPageSettings.Margins = new Margins(0, 0, 0, 0);
                    if (paperWidth == 58 || paperWidth == 80)
                    {
                        using (var firstPage = pdf.GetPage(0))
                        {
                            int width = (int)Math.Round(paperWidth * 100d / 25.4d);
                            int height = (int)Math.Ceiling(firstPage.Size.Height * 100d / 96d);
                            document.DefaultPageSettings.PaperSize = new PaperSize(paperWidth + " mm", width, height);
                        }
                    }
                    else
                    {
                        foreach (PaperSize size in document.PrinterSettings.PaperSizes)
                        {
                            if (size.Kind != PaperKind.A4) continue;
                            document.DefaultPageSettings.PaperSize = size;
                            break;
                        }
                        if (document.DefaultPageSettings.PaperSize.Kind != PaperKind.A4)
                            throw new InvalidOperationException("A impressora selecionada não disponibiliza papel A4.");
                    }

                    uint pageIndex = 0;
                    int copy = 0;
                    document.PrintPage += delegate(object sender, PrintPageEventArgs args)
                    {
                        using (var page = pdf.GetPage(pageIndex))
                        using (var rendered = new Windows.Storage.Streams.InMemoryRandomAccessStream())
                        {
                            var options = new Windows.Data.Pdf.PdfPageRenderOptions();
                            var graphics = args.Graphics;
                            var area = args.PageSettings.PrintableArea;
                            bool thermal = paperWidth == 58 || paperWidth == 80;
                            if (thermal)
                            {
                                var size = ThermalRenderSize(page.Size.Width, page.Size.Height, area, graphics.DpiX, graphics.DpiY);
                                options.DestinationWidth = (uint)size.Width;
                                options.DestinationHeight = (uint)size.Height;
                            }
                            else
                            {
                                options.DestinationWidth = (uint)Math.Ceiling(page.Size.Width * Math.Min(300f, graphics.DpiX) / 96d);
                            }

                            System.WindowsRuntimeSystemExtensions.AsTask(page.RenderToStreamAsync(rendered, options)).GetAwaiter().GetResult();
                            rendered.Seek(0);
                            using (var input = System.IO.WindowsRuntimeStreamExtensions.AsStreamForRead(rendered))
                            using (var image = Image.FromStream(input))
                            using (var flat = FlattenOnWhite((Bitmap)image))
                            {
                                if (thermal)
                                {
                                    DrawThermalPage(graphics, flat);
                                }
                                else
                                {
                                    float scale = Math.Min(area.Width / flat.Width, area.Height / flat.Height);
                                    graphics.DrawImage(flat, 0, 0, flat.Width * scale, flat.Height * scale);
                                }
                            }
                        }
                        pageIndex++;
                        if (pageIndex == pdf.PageCount)
                        {
                            pageIndex = 0;
                            copy++;
                        }
                        args.HasMorePages = copy < copies;
                    };
                    document.Print();
                }
            }
        }

        internal static Size ThermalRenderSize(double pageWidth, double pageHeight, RectangleF printableArea, float dpiX, float dpiY)
        {
            // PrintableArea usa centésimos de polegada. Ajuste à área uma vez, antes de renderizar.
            double scale = Math.Min(printableArea.Width / pageWidth, printableArea.Height / pageHeight) / 100d;
            int width = (int)Math.Floor(pageWidth * scale * dpiX);
            int height = (int)Math.Floor(pageHeight * scale * dpiY);
            if (width < 1 || height < 1)
                throw new InvalidOperationException("A impressora não informou uma área válida para o papel térmico.");

            return new Size(width, height);
        }

        internal static void DrawThermalPage(Graphics graphics, Bitmap image)
        {
            using (var monochrome = ThermalMonochrome(image))
            {
                var state = graphics.Save();
                try
                {
                    // Um pixel da imagem corresponde a um ponto do driver, sem criar novos tons de cinza.
                    graphics.PageUnit = GraphicsUnit.Pixel;
                    graphics.PageScale = 1f;
                    graphics.InterpolationMode = InterpolationMode.NearestNeighbor;
                    graphics.PixelOffsetMode = PixelOffsetMode.Half;
                    var bounds = new Rectangle(0, 0, monochrome.Width, monochrome.Height);
                    graphics.DrawImage(monochrome, bounds, 0, 0, bounds.Width, bounds.Height, GraphicsUnit.Pixel);
                }
                finally
                {
                    graphics.Restore(state);
                }
            }
        }

        private static Bitmap FlattenOnWhite(Bitmap source)
        {
            var flat = new Bitmap(source.Width, source.Height, System.Drawing.Imaging.PixelFormat.Format24bppRgb);
            using (var graphics = Graphics.FromImage(flat))
            {
                graphics.Clear(Color.White);
                graphics.DrawImage(source, 0, 0, source.Width, source.Height);
            }
            return flat;
        }

        private static Bitmap ThermalMonochrome(Bitmap source)
        {
            // Anti-alias de PDF (~200–240) precisa virar preto; limiar baixo deixava texto “lavado”.
            const int threshold = 240;
            var bounds = new Rectangle(0, 0, source.Width, source.Height);
            var output = new Bitmap(bounds.Width, bounds.Height, System.Drawing.Imaging.PixelFormat.Format1bppIndexed);
            try
            {
                var palette = output.Palette;
                palette.Entries[0] = Color.White;
                palette.Entries[1] = Color.Black;
                output.Palette = palette;

                var rgb = source.LockBits(bounds, System.Drawing.Imaging.ImageLockMode.ReadOnly, System.Drawing.Imaging.PixelFormat.Format32bppArgb);
                try
                {
                    var mono = output.LockBits(bounds, System.Drawing.Imaging.ImageLockMode.WriteOnly, output.PixelFormat);
                    try
                    {
                        var colors = new byte[bounds.Width * 4];
                        var dots = new byte[Math.Abs(mono.Stride)];
                        for (int y = 0; y < bounds.Height; y++)
                        {
                            Marshal.Copy(IntPtr.Add(rgb.Scan0, y * rgb.Stride), colors, 0, colors.Length);
                            Array.Clear(dots, 0, dots.Length);
                            for (int x = 0; x < bounds.Width; x++)
                            {
                                int offset = x * 4;
                                int alpha = colors[offset + 3];
                                int r = colors[offset];
                                int g = colors[offset + 1];
                                int b = colors[offset + 2];
                                if (alpha < 255 && r <= alpha && g <= alpha && b <= alpha)
                                {
                                    r = r * 255 / alpha;
                                    g = g * 255 / alpha;
                                    b = b * 255 / alpha;
                                }
                                int gray = (29 * r + 150 * g + 77 * b) >> 8;
                                int onWhite = (gray * alpha + 255 * (255 - alpha) + 127) / 255;
                                if (onWhite < threshold)
                                    dots[x / 8] |= (byte)(0x80 >> (x % 8));
                            }

                            Marshal.Copy(dots, 0, IntPtr.Add(mono.Scan0, y * mono.Stride), dots.Length);
                        }
                    }
                    finally
                    {
                        output.UnlockBits(mono);
                    }
                }
                finally
                {
                    source.UnlockBits(rgb);
                }

                return output;
            }
            catch
            {
                output.Dispose();
                throw;
            }
        }
    }

    internal static class RawPrinter
    {
        [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
        private class DOCINFO
        {
            [MarshalAs(UnmanagedType.LPWStr)] public string pDocName;
            [MarshalAs(UnmanagedType.LPWStr)] public string pOutputFile;
            [MarshalAs(UnmanagedType.LPWStr)] public string pDataType;
        }

        [DllImport("winspool.drv", SetLastError = true, CharSet = CharSet.Unicode)]
        private static extern bool OpenPrinter(string pPrinterName, out IntPtr phPrinter, IntPtr pDefault);
        [DllImport("winspool.drv", SetLastError = true)] private static extern bool ClosePrinter(IntPtr hPrinter);
        [DllImport("winspool.drv", SetLastError = true, CharSet = CharSet.Unicode)] private static extern int StartDocPrinter(IntPtr hPrinter, int Level, [In] DOCINFO pDocInfo);
        [DllImport("winspool.drv", SetLastError = true)] private static extern bool EndDocPrinter(IntPtr hPrinter);
        [DllImport("winspool.drv", SetLastError = true)] private static extern bool StartPagePrinter(IntPtr hPrinter);
        [DllImport("winspool.drv", SetLastError = true)] private static extern bool EndPagePrinter(IntPtr hPrinter);
        [DllImport("winspool.drv", SetLastError = true)] private static extern bool WritePrinter(IntPtr hPrinter, byte[] pBytes, int dwCount, out int dwWritten);

        public static void Send(string printerName, byte[] bytes, string documentName)
        {
            IntPtr h;
            if (!OpenPrinter(printerName, out h, IntPtr.Zero)) throw new Exception("OpenPrinter falhou. Erro Windows: " + Marshal.GetLastWin32Error());
            try
            {
                var doc = new DOCINFO { pDocName = documentName, pDataType = "RAW" };
                if (StartDocPrinter(h, 1, doc) == 0) throw new Exception("StartDocPrinter falhou. Erro Windows: " + Marshal.GetLastWin32Error());
                try
                {
                    if (!StartPagePrinter(h)) throw new Exception("StartPagePrinter falhou. Erro Windows: " + Marshal.GetLastWin32Error());
                    try
                    {
                        int written;
                        if (!WritePrinter(h, bytes, bytes.Length, out written) || written != bytes.Length)
                            throw new Exception("WritePrinter falhou. Enviados " + written + " de " + bytes.Length + " bytes. Erro Windows: " + Marshal.GetLastWin32Error());
                    }
                    finally { EndPagePrinter(h); }
                }
                finally { EndDocPrinter(h); }
            }
            finally { ClosePrinter(h); }
        }
    }
}
