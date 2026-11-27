package main

import (
	"gotalk/constants"
	"gotalk/models"
	"io"
	"log"
	"net"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// TestServerMessagesDispatchToUi runs the production reader loop
// (readServerMessages) against an in-memory connection and asserts that
// incoming message and status actions reach the UI via the fyne.Do dispatch.
func TestServerMessagesDispatchToUi(t *testing.T) {
	serverEnd, clientEnd := net.Pipe()
	defer serverEnd.Close()
	defer clientEnd.Close()

	a := &models.Application{
		Config: models.Config{Locale: testUi.locale, Newline: "\n"},
		Logger: log.New(io.Discard, "", 0),
		Lang:   testUi.lang,
	}

	readerWin := testApp.NewWindow(WINTITLE)
	u := &Ui{win: readerWin, app: testApp, conn: clientEnd, locale: testUi.locale, lang: testUi.lang}
	u.newUi()

	// run the reader loop in its own goroutine; a channel gives us a
	// happens-before edge so the assertions below are race-free (all UI
	// mutations are finished once readServerMessages has returned)
	done := make(chan error, 1)
	go func() { done <- u.readServerMessages(a, readerWin, clientEnd) }()

	err := models.SendJSONMessage(serverEnd, constants.ACTION_SENDMESSAGE, []string{"hello"})
	if err != nil {
		t.Fatalf("could not send test message: %v", err)
	}
	err = models.SendJSONMessage(serverEnd, constants.ACTION_SENDSTATUS, []string{"reader status"})
	if err != nil {
		t.Fatalf("could not send test status: %v", err)
	}

	// closing the connection makes readServerMessages return
	serverEnd.Close()
	if rerr := <-done; rerr == nil {
		t.Error("readServerMessages should return a read error on closed connection")
	}

	if !containerHasText(u.mBox, "hello") {
		t.Errorf("message text 'hello' not found in message area")
	}
	if !containerHasText(u.sBox, "reader status") {
		t.Errorf("status text 'reader status' not found in status area")
	}
}

// collect all canvas.Text strings contained in a container (one nesting level deep)
func containerHasText(c *fyne.Container, want string) bool {
	for _, line := range c.Objects {
		if hb, ok := line.(*fyne.Container); ok {
			for _, o := range hb.Objects {
				if txt, ok := o.(*canvas.Text); ok && txt.Text == want {
					return true
				}
			}
		}
	}
	return false
}
