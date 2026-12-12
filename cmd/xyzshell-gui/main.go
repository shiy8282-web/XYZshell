package main

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/fyne-io/terminal"
	"xyzshell/pkg/serialclient"
	"xyzshell/pkg/sessionlog"
	"xyzshell/pkg/sshclient"
	"xyzshell/pkg/tcpclient"
	"xyzshell/pkg/telnetclient"
	"xyzshell/pkg/xyzshell"
)

type terminalSession interface {
	Input() io.WriteCloser
	Output() io.Reader
	Resize(rows, columns uint) error
	Close() error
}

func main() {
	a := app.NewWithID("io.xyzshell.desktop")
	a.Settings().SetTheme(persistentScrollbarTheme{Theme: theme.DefaultTheme()})
	w := a.NewWindow(fmt.Sprintf("XYZshell v%s", xyzshell.Version))
	w.Resize(fyne.NewSize(900, 620))

	protocol := widget.NewSelect([]string{"SSH", "Telnet", "TCP", "Serial"}, nil)
	protocol.SetSelected("SSH")
	host := widget.NewEntry()
	host.SetPlaceHolder("example.com")
	user := widget.NewEntry()
	user.SetPlaceHolder("SSH 用户名")
	user.Wrapping = fyne.TextWrapOff
	user.Scroll = fyne.ScrollNone
	port := widget.NewEntry()
	port.SetText("22")
	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("密码")
	serialPort := widget.NewSelectEntry(nil)
	serialPort.SetPlaceHolder("COM3 或 /dev/ttyUSB0")
	serialPort.Wrapping = fyne.TextWrapOff
	serialPort.Scroll = fyne.ScrollNone
	baud := widget.NewEntry()
	baud.SetText("9600")
	dataBits := widget.NewSelect([]string{"5", "6", "7", "8"}, nil)
	dataBits.SetSelected("8")
	parity := widget.NewSelect([]string{"None", "Even", "Odd"}, nil)
	parity.SetSelected("None")
	stopBits := widget.NewSelect([]string{"1", "2"}, nil)
	stopBits.SetSelected("1")
	status := widget.NewLabel("未连接")
	cipherStatus := widget.NewLabel("加密方式：未连接")
	termView := terminal.New()
	historyGrid := widget.NewTextGrid()
	historyGrid.Scroll = fyne.ScrollNone
	historyContent := &scrollbackHistoryGrid{TextGrid: historyGrid}
	historyRows := &scrollbackRowQueue{}
	termView.SetScrollbackHandler(historyRows.Append)
	liveTerminal := &scrollbackTerminal{Terminal: termView, viewportHeight: 420}
	scrollbackContent := container.NewVBox(historyContent, liveTerminal)
	historyScroll := container.NewVScroll(scrollbackContent)
	scrollbackView := &scrollbackScroll{Scroll: historyScroll, terminal: liveTerminal, history: historyGrid}
	liveTerminal.onScroll = scrollbackView.Scrolled
	terminalArea := scrollbackView
	go func() {
		ticker := time.NewTicker(25 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			rows, dropped := historyRows.Drain()
			if len(rows) == 0 && dropped == 0 {
				continue
			}
			fyne.Do(func() {
				scrollbackView.AppendRows(rows, dropped)
			})
		}
	}()
	resizeEvents := make(chan terminal.Config, 1)
	termView.AddListener(resizeEvents)

	var resizeMu sync.Mutex
	var lastSize terminal.Config
	var resizeSession terminalSession
	go func() {
		for size := range resizeEvents {
			resizeMu.Lock()
			lastSize = size
			s := resizeSession
			resizeMu.Unlock()
			if s != nil {
				if err := s.Resize(size.Rows, size.Columns); err != nil {
					fyne.Do(func() { status.SetText("终端尺寸同步失败: " + err.Error()) })
				}
			}
		}
	}()

	inlineField := func(label string, control fyne.CanvasObject, width float32) fyne.CanvasObject {
		labelWidget := widget.NewLabel(label)
		if width > 0 {
			fixedControl := container.NewGridWrap(fyne.NewSize(width, control.MinSize().Height), control)
			return container.NewHBox(labelWidget, fixedControl, layout.NewSpacer())
		}
		return container.NewHBox(labelWidget, control)
	}
	hostField := inlineField("主机", host, 150)
	portField := inlineField("端口", port, 72)
	userField := inlineField("用户名", user, 132)
	passwordField := inlineField("密码", password, 132)
	serialField := inlineField("串口", serialPort, 122)
	baudField := inlineField("波特率", baud, 72)
	dataBitsField := inlineField("数据位", dataBits, 64)
	parityField := inlineField("校验位", parity, 76)
	stopBitsField := inlineField("停止位", stopBits, 60)
	refreshPorts := widget.NewButton("刷新串口", func() {
		ports, err := serialclient.ListPorts()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		serialPort.SetOptions(ports)
		if len(ports) > 0 && serialPort.Text == "" {
			serialPort.SetText(ports[0])
		}
	})
	protocolField := inlineField("连接方式", protocol, 92)
	connectionFields := container.NewHBox()
	wasSerial := false
	updateFields := func(value string) {
		isSerial := value == "Serial"
		isSSH := value == "SSH"
		fields := []fyne.CanvasObject{protocolField}
		if isSerial {
			fields = append(fields, serialField, refreshPorts, baudField, dataBitsField, parityField, stopBitsField, layout.NewSpacer())
		} else {
			fields = append(fields, hostField, portField)
			if isSSH {
				fields = append(fields, userField, passwordField)
			}
			fields = append(fields, layout.NewSpacer())
		}
		connectionFields.Objects = fields
		connectionFields.Refresh()
		if value == "Telnet" && port.Text == "22" {
			port.SetText("23")
		} else if value == "SSH" && port.Text == "23" {
			port.SetText("22")
		}
		if isSerial && !wasSerial && refreshPorts.OnTapped != nil {
			refreshPorts.OnTapped()
		}
		wasSerial = isSerial
	}
	protocol.OnChanged = updateFields
	updateFields(protocol.Selected)

	var current terminalSession
	connecting := false
	var connectButton, disconnectButton *widget.Button
	var pasteButton *hoverTooltipButton

	connectButton = widget.NewButton("连接", func() {
		if connecting || current != nil {
			return
		}
		selected := protocol.Selected
		var cfg xyzshell.Config
		var serialCfg serialclient.Config
		var profile xyzshell.ConnectionProfile
		var target string
		var networkPort uint16
		switch selected {
		case "SSH", "Telnet", "TCP":
			portValue, err := strconv.ParseUint(strings.TrimSpace(port.Text), 10, 16)
			if err != nil || portValue == 0 {
				dialog.ShowError(fmt.Errorf("端口必须是 1 到 65535 之间的数字"), w)
				return
			}
			networkPort = uint16(portValue)
			target = strings.TrimSpace(host.Text)
			if selected == "SSH" {
				cfg = xyzshell.Config{Host: target, User: strings.TrimSpace(user.Text), Port: networkPort}
				if err := cfg.Validate(); err != nil {
					dialog.ShowError(err, w)
					return
				}
				profile = xyzshell.ConnectionProfile{Protocol: "SSH", Host: cfg.Host, Port: cfg.Port, User: cfg.User}
			} else {
				if target == "" || strings.ContainsAny(target, " \t\r\n/\\") {
					dialog.ShowError(fmt.Errorf("请输入有效的 %s 主机名或 IP 地址", selected), w)
					return
				}
				profile = xyzshell.ConnectionProfile{Protocol: selected, Host: target, Port: networkPort}
			}
		case "Serial":
			target = strings.TrimSpace(serialPort.Text)
			if target == "" {
				dialog.ShowError(fmt.Errorf("请选择或输入串口名称"), w)
				return
			}
			rate, err := strconv.Atoi(strings.TrimSpace(baud.Text))
			if err != nil {
				dialog.ShowError(fmt.Errorf("波特率必须是数字"), w)
				return
			}
			bits, _ := strconv.Atoi(dataBits.Selected)
			stops, _ := strconv.Atoi(stopBits.Selected)
			serialCfg = serialclient.Config{
				Port: target, BaudRate: rate, DataBits: bits,
				Parity: parity.Selected, StopBits: stops,
			}
			profile = xyzshell.ConnectionProfile{
				Protocol: "Serial", SerialPort: target, BaudRate: rate,
				DataBits: bits, Parity: parity.Selected, StopBits: stops,
			}
		default:
			dialog.ShowError(fmt.Errorf("请选择连接方式"), w)
			return
		}

		secret := password.Text
		password.SetText("")
		connecting = true
		connectButton.Disable()
		status.SetText("正在连接…")
		go func() {
			var s terminalSession
			var err error
			switch selected {
			case "SSH":
				s, err = sshclient.Connect(context.Background(), cfg, secret, func(host, fingerprint string) bool {
					decision := make(chan bool, 1)
					fyne.Do(func() {
						dialog.ShowConfirm("验证 SSH 主机密钥",
							fmt.Sprintf("服务器：%s\nSHA256 指纹：\n%s\n\n仅当你确认这是目标服务器时才接受。", host, fingerprint),
							func(ok bool) { decision <- ok }, w)
					})
					select {
					case ok := <-decision:
						return ok
					case <-time.After(2 * time.Minute):
						return false
					}
				}, func(name, instruction string, questions []string, echos []bool) ([]string, error) {
					return promptSSHAuthentication(name, instruction, questions, echos, w)
				})
			case "Telnet":
				s, err = telnetclient.Connect(target, networkPort)
			case "TCP":
				s, err = tcpclient.Connect(target, networkPort)
			case "Serial":
				s, err = serialclient.Connect(serialCfg)
			}
			fyne.Do(func() {
				connecting = false
				if err != nil {
					connectButton.Enable()
					if selected == "SSH" {
						status.SetText(sshclient.ErrorSummary(err))
					} else {
						status.SetText("连接失败")
					}
					dialog.ShowError(err, w)
					return
				}
				recorder, err := sessionlog.New(profile)
				if err != nil {
					_ = s.Close()
					connectButton.Enable()
					status.SetText("日志文件创建失败")
					dialog.ShowError(err, w)
					return
				}
				current = s
				historyRows.Reset()
				scrollbackView.ResetHistory()
				scrollbackView.ScrollToBottom()
				connectButton.Disable()
				disconnectButton.Enable()
				pasteButton.Enable()
				w.Canvas().Focus(liveTerminal)
				switch selected {
				case "Serial":
					status.SetText("已连接串口 " + target)
					cipherStatus.SetText("加密方式：串口连接（不使用网络加密算法）")
				case "Telnet":
					status.SetText(fmt.Sprintf("已连接到 %s:%d（明文）", target, networkPort))
					cipherStatus.SetText("加密方式：无（Telnet 明文连接）")
				case "TCP":
					status.SetText(fmt.Sprintf("已连接到 %s:%d（原始 TCP）", target, networkPort))
					cipherStatus.SetText("加密方式：无（原始 TCP 明文）")
				default:
					status.SetText("已连接到 " + cfg.Address())
					if details, ok := s.(interface{ EncryptionSummary() string }); ok {
						cipherStatus.SetText("加密方式：" + details.EncryptionSummary())
					} else {
						cipherStatus.SetText("加密方式：SSH（协商信息不可用）")
					}
				}
				resizeMu.Lock()
				resizeSession = s
				initialSize := lastSize
				resizeMu.Unlock()
				_ = s.Resize(initialSize.Rows, initialSize.Columns)

				input := s.Input()
				var output io.Reader = s.Output()
				input = recorder.WrapInput(input)
				output = recorder.WrapOutput(output)
				status.SetText(status.Text + "；日志（可能含密码）:" + recorder.Path())
				output = newInterfaceColorReader(output)
				go func() {
					_ = termView.RunWithConnection(input, output)
					resizeMu.Lock()
					if resizeSession == s {
						resizeSession = nil
					}
					resizeMu.Unlock()
					_ = s.Close()
					if recorder != nil {
						_ = recorder.Close()
					}
					fyne.Do(func() {
						if current == s {
							current = nil
							connectButton.Enable()
							disconnectButton.Disable()
							pasteButton.Disable()
							status.SetText("连接已关闭")
							cipherStatus.SetText("加密方式：未连接")
						}
					})
				}()
			})
		}()
	})
	connectButton.Importance = widget.SuccessImportance
	pasteButton = newHoverTooltipButton("粘贴", func() string {
		return a.Clipboard().Content()
	}, func() {
		if current == nil {
			return
		}
		if err := termView.Paste(a.Clipboard()); err != nil {
			dialog.ShowError(fmt.Errorf("粘贴失败：%w", err), w)
			return
		}
		w.Canvas().Focus(liveTerminal)
	}, w)
	pasteButton.Importance = widget.LowImportance
	pasteButton.Disable()
	password.OnSubmitted = func(string) {
		if connectButton != nil && !connectButton.Disabled() && connectButton.OnTapped != nil {
			connectButton.OnTapped()
		}
	}
	disconnectButton = widget.NewButton("断开", func() {
		if current == nil {
			return
		}
		s := current
		current = nil
		pasteButton.Disable()
		resizeMu.Lock()
		if resizeSession == s {
			resizeSession = nil
		}
		resizeMu.Unlock()
		disconnectButton.Disable()
		connectButton.Enable()
		status.SetText("正在断开…")
		go func() {
			_ = s.Close()
			fyne.Do(func() {
				status.SetText("已断开")
				cipherStatus.SetText("加密方式：未连接")
			})
		}()
	})
	disconnectButton.Importance = widget.DangerImportance
	disconnectButton.Disable()

	algorithms := widget.NewButton("SSH 加密算法", func() {
		alg := sshclient.OfferedAlgorithms()
		body := fmt.Sprintf("协商顺序：现代算法优先，旧算法仅在设备不支持现代算法时作为回退。\n\n密钥交换\n%s\n\n主机密钥\n%s\n\n加密\n%s\n\nMAC\n%s",
			strings.Join(alg.KeyExchanges, "\n"), strings.Join(alg.HostKeys, "\n"), strings.Join(alg.Ciphers, "\n"), strings.Join(alg.MACs, "\n"))
		content := widget.NewLabel(body)
		content.Wrapping = fyne.TextWrapWord
		scroll := container.NewVScroll(content)
		panel := container.NewGridWrap(fyne.NewSize(680, 420), scroll)
		algorithmDialog := dialog.NewCustom("SSH 算法能力", "关闭", panel, w)
		algorithmDialog.Resize(fyne.NewSize(700, 460))
		algorithmDialog.Show()
	})

	top := container.NewVBox(connectionFields)
	header := container.NewBorder(nil, nil, widget.NewLabelWithStyle("XYZshell", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(algorithms, pasteButton, connectButton, disconnectButton), status)
	w.SetContent(container.NewBorder(container.NewVBox(header, top), cipherStatus, nil, nil, terminalArea))
	w.SetOnClosed(func() {
		termView.RemoveListener(resizeEvents)
		if current != nil {
			_ = current.Close()
		}
	})
	w.ShowAndRun()
}

func promptSSHAuthentication(name, instruction string, questions []string, echos []bool, parent fyne.Window) ([]string, error) {
	type promptResponse struct {
		answers []string
		err     error
	}
	response := make(chan promptResponse, 1)
	fyne.Do(func() {
		title := strings.TrimSpace(name)
		if title == "" {
			title = "SSH 身份验证"
		}
		if len(questions) == 0 {
			message := strings.TrimSpace(instruction)
			if message == "" {
				response <- promptResponse{}
				return
			}
			dialog.ShowConfirm(title, message, func(ok bool) {
				if !ok {
					response <- promptResponse{err: fmt.Errorf("SSH 身份验证已取消")}
					return
				}
				response <- promptResponse{}
			}, parent)
			return
		}

		items := make([]*widget.FormItem, 0, len(questions)+1)
		if strings.TrimSpace(instruction) != "" {
			items = append(items, widget.NewFormItem("", widget.NewLabel(instruction)))
		}
		entries := make([]*widget.Entry, len(questions))
		for i, question := range questions {
			if i < len(echos) && !echos[i] {
				entries[i] = widget.NewPasswordEntry()
			} else {
				entries[i] = widget.NewEntry()
			}
			items = append(items, widget.NewFormItem(question, entries[i]))
		}
		dialog.ShowForm(title, "提交", "取消", items, func(ok bool) {
			if !ok {
				response <- promptResponse{err: fmt.Errorf("SSH 身份验证已取消")}
				return
			}
			answers := make([]string, len(entries))
			for i, entry := range entries {
				answers[i] = entry.Text
				entry.SetText("")
			}
			response <- promptResponse{answers: answers}
		}, parent)
	})

	select {
	case result := <-response:
		return result.answers, result.err
	case <-time.After(2 * time.Minute):
		return nil, fmt.Errorf("等待 SSH 身份验证输入超时")
	}
}
