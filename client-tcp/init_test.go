package main

import (
	"gotalk/constants"
	"gotalk/models"
	"gotalk/utils"
	"log"
	"net"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/Xuanwo/go-locale"
	language "github.com/moemoe89/go-localization"
)

var testApp fyne.App
var testWindow fyne.Window
var testUi *Ui
var testBuf []byte
var testContent fyne.CanvasObject
var testMsg *models.Message
var testSnd *models.Message
var testSession *models.Session
var timeoutDuration time.Duration
var client net.Conn
var server net.Conn
var newline string

func testSetUp() {
	cfg := language.New()
	cfg.BindPath(constants.LANGFILE)
	cfg.BindMainLocale("en")
	lang, lerr := cfg.Init()
	if lerr != nil {
		panic(lerr)
	}

	tag, err := locale.Detect()
	appConfig := models.Config{
		Newline: utils.NewLine(),
	}

	if err != nil {
		log.Fatal(err)
		appConfig.Locale = "en"
	} else {
		if len(tag.String()) > 2 {
			appConfig.Locale = tag.String()[:2]
		} else {
			if len(tag.String()) == 2 {
				appConfig.Locale = tag.String()
			}
		}
	}

	testBuf = make([]byte, constants.BUFSIZE)

	server, client = net.Pipe()

	// fyne's test driver executes fyne.Do immediately, so the
	// threading-model dispatch in the reader loop can be verified headless
	testApp = test.NewApp()
	setColors(testApp)
	testWindow = testApp.NewWindow(WINTITLE)

	testUi = &Ui{win: testWindow, app: testApp, conn: client, locale: appConfig.Locale, lang: lang}
	testContent = testUi.newUi()

	testMsg = &models.Message{}
	testSnd = &models.Message{}

	testSession = &models.Session{Conn: server}

	timeoutDuration = 1 * time.Second
}

func TestMain(m *testing.M) {

	testSetUp()
	exitVal := m.Run()

	os.Exit(exitVal)
}
