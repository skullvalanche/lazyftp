package ui

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/skullvalanche/stfu_ftp/internal/client"
	"github.com/skullvalanche/stfu_ftp/internal/config"
)

// plainFTPWarning is shown wherever a plain FTP connection is about to be made.
const plainFTPWarning = "Plain FTP is not encrypted: the password and files travel in the clear. Prefer SFTP or FTPS."

type connField int

// Order matches the visual layout top-to-bottom, so Tab follows reading
// order instead of skipping around it.
const (
	fieldProtocol connField = iota
	fieldHost
	fieldPort
	fieldUser
	fieldPass
	fieldKey
	fieldRemoteDir
	fieldLocalDir
	fieldCount
)

// fieldRows is the body line each field is on. Blank lines separate the
// server, the credentials and the folders.
var fieldRows = [fieldCount]int{0, 2, 3, 5, 6, 7, 9, 10}

type ConnectionBar struct {
	protocol client.Protocol
	inputs   [fieldCount]textinput.Model
	focused  connField

	mode      barMode
	favorites []config.Connection
	recent    []config.Connection
	sshHosts  []config.Connection
	cursor    int
	name      textinput.Model
	remember  bool
	pending   saveFavoriteMsg
}

func NewConnectionBar() ConnectionBar {
	host := textinput.New()
	host.Prompt = ""
	host.Placeholder = "Host"
	host.SetWidth(32)

	user := textinput.New()
	user.Prompt = ""
	user.Placeholder = "User"
	user.SetWidth(32)

	pass := textinput.New()
	pass.Prompt = ""
	pass.Placeholder = "Pass"
	pass.EchoMode = textinput.EchoPassword
	pass.SetWidth(32)

	keyFile := textinput.New()
	keyFile.Prompt = ""
	keyFile.Placeholder = "optional, SFTP"
	keyFile.SetWidth(32)

	remoteDir := textinput.New()
	remoteDir.Prompt = ""
	remoteDir.Placeholder = "folder to open, optional"
	remoteDir.SetWidth(32)

	localDir := textinput.New()
	localDir.Prompt = ""
	localDir.Placeholder = "folder to open, optional"
	localDir.SetWidth(32)

	port := textinput.New()
	port.Prompt = ""
	port.SetWidth(8)

	name := textinput.New()
	name.Prompt = ""
	name.Placeholder = "Name"
	name.SetWidth(32)

	bar := ConnectionBar{
		protocol: client.SFTP,
		name:     name,
		inputs: [fieldCount]textinput.Model{
			fieldHost: host,
			fieldUser: user,
			fieldPass: pass,
			fieldKey:  keyFile,
			fieldPort: port,

			fieldRemoteDir: remoteDir,
			fieldLocalDir:  localDir,
		},
		focused: fieldProtocol,
	}
	return bar.showDefaultPort()
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (c ConnectionBar) showDefaultPort() ConnectionBar {
	c.inputs[fieldPort].Placeholder = strconv.Itoa(c.protocol.DefaultPort())
	return c
}

// A zero-value textinput panics on Focus, so the protocol slot is never focused.

func (c ConnectionBar) focus() ConnectionBar {
	if c.focused != fieldProtocol {
		c.inputs[c.focused].Focus()
	}
	return c
}

func (c ConnectionBar) blur() ConnectionBar {
	if c.focused != fieldProtocol {
		c.inputs[c.focused].Blur()
	}
	return c
}

func (c ConnectionBar) Update(msg tea.Msg) (ConnectionBar, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch c.mode {
		case modeList, modeHistory:
			return c.updateList(msg)
		case modeSave:
			return c.updateSave(msg)
		case modeReplace:
			return c.updateReplace(msg)
		}

		switch {
		case key.Matches(msg, keyFavorites):
			return c.openFavorites(), nil

		case key.Matches(msg, keyHistory):
			return c.openRecent(), nil

		case key.Matches(msg, keySaveFavorite):
			if c.inputs[fieldHost].Value() != "" {
				c = c.blur()
				c.mode = modeSave
				c.name.SetValue(c.freeName(c.inputs[fieldHost].Value()))
				c.name.Focus()
				c.remember = c.inputs[fieldPass].Value() != ""
			}
			return c, nil

		case key.Matches(msg, keyNextField):
			c = c.blur()
			c.focused = (c.focused + 1) % fieldCount
			return c.focus(), nil

		case key.Matches(msg, keyPrevField):
			c = c.blur()
			if c.focused == 0 {
				c.focused = fieldCount - 1
			} else {
				c.focused--
			}
			return c.focus(), nil

		case key.Matches(msg, keySubmit):
			return c, c.connect()
		}

		if c.focused == fieldProtocol {
			switch {
			case key.Matches(msg, keyProtocolPrev):
				c.protocol = c.protocol.Prev()
				c = c.forgetPassword()
			case key.Matches(msg, keyProtocolNext):
				c.protocol = c.protocol.Next()
				c = c.forgetPassword()
			}
			return c.showDefaultPort(), nil
		}

		// Port only accepts digits. Text is empty for non-printable keys
		// (backspace, arrows, ...), which must still reach the input.
		if c.focused == fieldPort && msg.Text != "" && !isDigits(msg.Text) {
			return c, nil
		}
	}

	if c.focused == fieldProtocol {
		return c, nil
	}

	var cmd tea.Cmd
	before := c.inputs[c.focused].Value()
	c.inputs[c.focused], cmd = c.inputs[c.focused].Update(msg)
	if (c.focused == fieldHost || c.focused == fieldUser) && c.inputs[c.focused].Value() != before {
		c = c.forgetPassword()
	}
	return c, cmd
}

// forgetPassword empties the password field. A password is for the server it
// was typed or loaded for, so editing the host, the user or the protocol
// ends it: otherwise it is sent to whatever the form says next.
func (c ConnectionBar) forgetPassword() ConnectionBar {
	c.inputs[fieldPass].SetValue("")
	return c
}

// View renders the connection form as a self-contained floating dialog, no
// wider than maxWidth. It is always shown focused: the app only renders it
// at all while it holds focus.
func (c ConnectionBar) View(maxWidth int) string {
	switch c.mode {
	case modeList, modeHistory:
		return c.listView(maxWidth)
	case modeSave:
		return c.saveView(maxWidth)
	case modeReplace:
		return c.replaceView(maxWidth)
	}

	body, width := c.formLayout(maxWidth)
	return dialogBox("Connection", body, width)
}

// formLayout builds the Connection dialog's form: the fields, the plain FTP
// warning and the buttons. View draws the
// result in a box; focusFieldAt measures the same string to locate that
// box on screen, so the two can't drift apart.
func (c ConnectionBar) formLayout(maxWidth int) (body string, width int) {
	width = 56
	if width > maxWidth-2 {
		width = maxWidth - 2
	}
	if width < 20 {
		width = 20
	}

	labelStyle := lipgloss.NewStyle().Foreground(colorEmphasis).Bold(true).Width(10)
	arrowStyle := lipgloss.NewStyle().Foreground(colorBorder)

	protocol := c.protocol.String()
	if c.focused == fieldProtocol {
		protocol = lipgloss.NewStyle().Foreground(colorAccent).Bold(true).Render(protocol)
	}
	arrows := arrowStyle.Render("◂ ") + protocol + arrowStyle.Render(" ▸")

	row := func(label string, ti textinput.Model) string {
		return labelStyle.Render(label+":") + " " + ti.View()
	}

	rows := [fieldCount]string{
		labelStyle.Render("Protocol:") + " " + arrows,
		row("Host", c.inputs[fieldHost]),
		row("Port", c.inputs[fieldPort]),
		row("User", c.inputs[fieldUser]),
		row("Pass", c.inputs[fieldPass]),
		row("Key", c.inputs[fieldKey]),
		row("Remote", c.inputs[fieldRemoteDir]),
		row("Local", c.inputs[fieldLocalDir]),
	}
	fields := make([]string, fieldRows[fieldCount-1]+1)
	for f, line := range fieldRows {
		fields[line] = rows[f]
	}

	buttons := formButtonLayout(formButtons(), borderInteriorWidth(width))
	gap := "\n\n"
	if c.protocol == client.FTP {
		warning := lipgloss.NewStyle().Foreground(colorError).Width(borderInteriorWidth(width)).Render(plainFTPWarning)
		gap = "\n\n" + warning + "\n" // no blank below: the dialog has no row to spare
	}
	return strings.Join(fields, "\n") + gap + buttons, width
}

// focusFieldAt focuses the form field at screen coordinates (x, y), if the
// click lands on one. The dialog is centered exactly as withOverlay centers
// it in App.render; inside it, the fields sit one per row on even body rows
// -- one row down from the border, and one row apart -- in reading order.
func (c ConnectionBar) focusFieldAt(x, y, termW, termH int) ConnectionBar {
	body, width := c.formLayout(termW)

	x0 := (termW - width) / 2
	if x0 < 0 {
		x0 = 0
	}
	h := lipgloss.Height(body) + 2
	y0 := (termH - h) / 2
	if y0 < 0 {
		y0 = 0
	}

	for f, line := range fieldRows {
		if y == y0+1+line && x >= x0 && x < x0+width {
			c = c.blur()
			c.focused = connField(f)
			return c.focus()
		}
	}
	return c
}

func (c ConnectionBar) connect() tea.Cmd {
	msg := ConnectMsg{
		Protocol: c.protocol,
		Host:     c.inputs[fieldHost].Value(),
		User:     c.inputs[fieldUser].Value(),
		Pass:     c.inputs[fieldPass].Value(),
		Identity: c.inputs[fieldKey].Value(),
		Port:     c.inputs[fieldPort].Value(),

		RemoteDir: strings.TrimSpace(c.inputs[fieldRemoteDir].Value()),
		LocalDir:  strings.TrimSpace(c.inputs[fieldLocalDir].Value()),
	}
	return func() tea.Msg { return msg }
}

type ConnectMsg struct {
	Protocol client.Protocol
	Host     string
	User     string
	Pass     string
	Identity string
	Port     string

	RemoteDir, LocalDir string
}
