package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case scanResultMsg:
		return m.onScanResult(msg)
	case findResultMsg:
		return m.onFindResult(msg)
	case spinnerTickMsg:
		return m.onSpinnerTick()
	case pulseTickMsg:
		return m.onPulseTick()

	case fileSelectedMsg:
		m.current.saveDir = msg.path
		m.cfg.DownloadDir = msg.path
		return m, saveConfigCmd(m.cfg)
	case filePickerCanceledMsg:
		return m, nil
	case filePickerErrorMsg:
		return m.showError(msg.err.Error()), nil

	case configSavedMsg:
		if msg.err != nil {
			m = m.showError("failed to save config: " + msg.err.Error())
		}
		return m, nil
	case connectedMsg:
		return m.onConnected(msg)
	case downloadEndedMsg:
		return m.onDownloadEnded(msg)

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.MouseMsg:
		return m, nil

	case tea.KeyPressMsg:
		return m.onKeyPress(msg)
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// showError puts the message on the settings screen if that is open, and on
// the add screen otherwise.
func (m Model) showError(text string) Model {
	if m.screen == Settings {
		m.settings.err = text
	} else {
		m.add.err = text
	}
	return m
}

// onKeyPress routes a key press in three passes: global bindings win on every
// screen, then the active screen gets a chance to claim the key, and whatever
// is left over belongs to the command line.
func (m Model) onKeyPress(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		for _, e := range m.library.entries {
			e.transfer.Stop()
		}
		return m, tea.Quit
	case "ctrl+shift+t":
		return m.switchTheme()
	case "esc":
		return m.returnToHome()
	case "ctrl+s":
		return m.openSettings()
	case "?":
		return m.openHelp()
	case "left", "right":
		if m.input.Value() != "" {
			break
		}
		if msg.String() == "left" {
			return m.navigatePrev()
		}
		return m.navigateNext()
	}

	var (
		cmd     tea.Cmd
		handled bool
	)

	switch m.screen {
	case Home:
		m, cmd, handled = m.selectLibraryFile(msg)
	case Add:
		m, cmd, handled = m.updateAdd(msg)
	case Preview:
		m, cmd, handled = m.updatePreview(msg)
	case Download:
		m, cmd, handled = m.updateDownload(msg)
	case Settings:
		m, cmd, handled = m.updateSettings(msg)
	case Help:
		return m, nil
	}

	if handled {
		return m, cmd
	}

	if msg.String() == "enter" {
		return m.submit()
	}

	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// submit parses the current input line as "<command> <args...>" and
// dispatches on the command name
func (m Model) submit() (Model, tea.Cmd) {
	fields := strings.Fields(m.input.Value())
	m.input.Reset()

	if len(fields) == 0 {
		return m, nil
	}

	switch fields[0] {
	case "quit":
		return m, tea.Quit
	case "add":
		return m.runAdd(fields[1:])
	}

	return m, nil
}
