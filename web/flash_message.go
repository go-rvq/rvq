package web

import (
	"fmt"

	h "github.com/go-rvq/htmlgo"
)

type FlashMessage struct {
	Text     string `json:"text,omitempty"`
	HtmlText string `json:"htmlText,omitempty"`
	Color    string `json:"color,omitempty"`
	Duration int    `json:"duration,omitempty"`
	// Detail this comp open in Dialog
	Detail h.HTMLComponent `json:"-"`
	// HtmlDetail this comp is Detail wraped into Dialog
	HtmlDetail  string `json:"rawDetail,omitempty"`
	NotClosable bool   `json:"notClosable,omitempty"`
	// Body is shown in the message itself, below its text — a code to copy.
	// It is never written in the cookie of a page's flash: it stays in the
	// response that made it.
	Body h.HTMLComponent `json:"-"`
	// Persistent: the message stays until it is closed (no timeout) — what
	// has to be read or copied before it goes.
	Persistent bool `json:"persistent,omitempty"`
}

func (m *FlashMessage) Error() string {
	return m.Text
}

func NewFlashMessages(msg any, color ...string) (m FlashMessages) {
	if msg == nil {
		return
	}
	switch t := msg.(type) {
	case *FlashMessage:
		return FlashMessages{t}
	case FlashMessages:
		return t
	case []*FlashMessage:
		return FlashMessages(t)
	default:
		return FlashMessages{NewFlashMessage(msg, color...)}
	}
}

func NewFlashMessage(msg any, color ...string) (m *FlashMessage) {
	if m, _ := msg.(*FlashMessage); m != nil {
		return m
	}

	m = &FlashMessage{}
	for _, m.Color = range color {
	}

	switch t := msg.(type) {
	// a *FlashMessage is an error too: it is taken as it is, before the error
	// case would turn it into the text of an error
	case *FlashMessage:
		m = t
	case FlashMessage:
		*m = t
	case *ValidationErrors:
		gErr := t.GetGlobalError()
		if len(gErr) > 0 {
			m.Text = gErr
			if m.Color == "" {
				m.Color = "error"
			}
		}
	case error:
		if m.Color == "" {
			m.Color = "error"
		}
		m.Text = t.Error()
	case string:
		m.Text = t
	case h.RawHTML:
		m.HtmlText = string(t)
	case h.HTMLComponent:
		m.Text = "Bad flash message type. Contact your administrator."
		m.Color = "error"
	default:
		m.Text = fmt.Sprintf("%v", t)
	}
	return
}

func (m *FlashMessage) SetDuration(v int) *FlashMessage {
	m.Duration = v
	return m
}

func (m *FlashMessage) SetDetail(c h.HTMLComponent) *FlashMessage {
	m.Detail = c
	return m
}

func (m *FlashMessage) SetClosable(v bool) *FlashMessage {
	m.NotClosable = !v
	return m
}

// ShowMessage adds msg — a text, a *FlashMessage, an error… (NewFlashMessage) —
// to what the event says (ctx.Flash), of color; of none, of success (an
// error, of error). It returns the message, to say more of it (SetDetail,
// Persistent…). The errors of a form (ctx.Flash a *ValidationErrors) come
// first: the message is then not shown; nor is an empty one.
func (e *EventContext) ShowMessage(msg any, color ...string) *FlashMessage {
	m := NewFlashMessage(msg, color...)
	if _, ok := e.Flash.(*ValidationErrors); ok || m.Text == "" && m.HtmlText == "" {
		return m
	}
	if e.Flash == nil {
		e.Flash = m
		return m
	}
	// a list of its own: the one there may be another's
	e.Flash = append(append(FlashMessages{}, NewFlashMessages(e.Flash)...), m)
	return m
}

// ShowError adds the error err to what the event says (ShowMessage), which
// goes on: an event that ends with an error returns it.
func (e *EventContext) ShowError(err error) *FlashMessage {
	m := NewFlashMessage(err, "error")
	if m.Text == "" && m.HtmlText == "" {
		// the errors of fields: said here, no form to show them
		m.Text = err.Error()
	}
	return e.ShowMessage(m)
}

type FlashMessages []*FlashMessage

func (m *FlashMessages) Append(message ...*FlashMessage) {
	*m = append(*m, message...)
}
