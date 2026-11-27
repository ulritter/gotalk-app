package main

import (
	"crypto/tls"
	"fmt"
	"gotalk/constants"
	"gotalk/models"
	"net"
	"os"
	"os/signal"
	"syscall"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

//wrap up and exit
func ciao(w fyne.Window, c net.Conn, e int) {
	c.Close()
	fyne.DoAndWait(func() { w.Close() })
	os.Exit(e)
}

// read incoming server messages and dispatch the UI updates through
// fyne.Do as required by the fyne v2.8+ threading model (this runs in
// its own goroutine, all UI calls must go through fyne.Do/DoAndWait).
// Returns when reading from the connection fails.
func (u *Ui) readServerMessages(a *models.Application, myWindow fyne.Window, conn net.Conn) error {
	buf := make([]byte, constants.BUFSIZE)
	rmsg := models.Message{}

	for {
		rmsg.Body = nil
		n, err := conn.Read(buf)
		if err != nil {
			return err
		}
		err = rmsg.UnmarshalMSG(buf[:n])
		if err != nil {
			continue
		}
		switch rmsg.Action {
		case constants.ACTION_SENDMESSAGE:
			// copy the body: rmsg.Body is reused on the next loop iteration
			body := rmsg.Body
			fyne.Do(func() { u.ShowMessage(body, false) })
		case constants.ACTION_SENDSTATUS:
			body := rmsg.Body
			fyne.Do(func() { u.ShowStatus(body, false) })
		case constants.ACTION_EXIT:
			fmt.Println(a.Config.Newline + a.Lang.Lookup(a.Config.Locale, "Goodbye") + a.Config.Newline)
			ciao(myWindow, conn, 0)
		case constants.ACTION_REVISION:
			if rmsg.Body[0] != constants.REVISION {
				fmt.Printf(a.Lang.Lookup(a.Config.Locale,
					"Wrong client revision level. Should be: ")+" %s"+a.Lang.Lookup(a.Config.Locale,
					", actual: ")+"%s"+a.Config.Newline, rmsg.Body[0], constants.REVISION)
				ciao(myWindow, conn, 1)
			}
		}
	}
}

// this function is called by main() in the case the app needs to operate as client
// it starts the conenction to the server, listens to the server,
// creates the ui and starts the fyne ui loop
func handleClientSession(a *models.Application, nick string) error {
	adr := a.Config.Addr + a.Config.Port
	a.Logger.Println("address: ", adr)
	conn, err := tls.Dial("tcp", adr, a.Config.TLSconfig)
	if err != nil {
		fmt.Println(err)
		return err
	}

	guiApp := app.NewWithID(APPTITLE)
	setColors(guiApp)
	myWindow := guiApp.NewWindow(WINTITLE)

	u := &Ui{win: myWindow, app: guiApp, conn: conn, locale: a.Config.Locale, lang: a.Lang}
	content := u.newUi()

	// send init message, format {models.ACTION_INIT, [{<nickname>}, {<revision level>}]}
	err = models.SendJSONMessage(conn, constants.ACTION_INIT, []string{nick, constants.REVISION})

	if err == nil {
		//try to intercept ^C signals etc
		c := make(chan os.Signal, 2)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
		go func() {
			<-c
			models.SendJSONMessage(conn, constants.ACTION_EXIT, nil)
		}()

		go func() {
			if err := u.readServerMessages(a, myWindow, conn); err != nil {
				a.Logger.Printf(a.Lang.Lookup(a.Config.Locale, "Error reading from network, most likely server was terminated") + a.Config.Newline)
				ciao(myWindow, conn, 1)
			}
		}()

		myWindow.SetContent(content)
		u.ShowStatus([]string{fmt.Sprintf(a.Lang.Lookup(a.Config.Locale, "Connected to:")+" %s, "+a.Lang.Lookup(a.Config.Locale, "Nickname:")+" %s", adr, nick),
			" "}, false)

		myWindow.Canvas().Focus(u.input)

		//intercept quit and start closing roundtrip
		myWindow.SetCloseIntercept(func() {
			models.SendJSONMessage(conn, constants.ACTION_EXIT, nil)
		})

		myWindow.ShowAndRun()
	} else {
		a.Logger.Printf(a.Lang.Lookup(a.Config.Locale, "Send Message failed, error is ")+"%v", err)
		return err
	}

	return nil
}
