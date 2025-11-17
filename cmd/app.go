package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/irvingvance/diploma/project/pkg/auth"
	sqlmodel "github.com/irvingvance/diploma/project/pkg/sql"
)

type app struct {
	server    *http.Server
	logger    *log.Logger
	logFile   *os.File
	model     *sqlmodel.SQLmodel
	templates map[string]*template.Template
	mtx       *sync.Mutex
	filemtx   *sync.Mutex
	sessions  *auth.Auth
}

func new() *app {
	var a *app

	model, err := sqlmodel.NewSQLmodel()
	if err != nil {
		log.Fatalln(err)
	}

	a = &app{
		model:    model,
		mtx:      &sync.Mutex{},
		filemtx:  &sync.Mutex{},
		sessions: auth.NewAuth(),
	}

	logFile, err := os.OpenFile("log/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Println("Failed to open logfile\n Logging into sdtout")
		a.logger = log.New(os.Stderr, "", log.Ldate|log.Ltime)
	} else {
		a.logger = log.New(logFile, "LOG: ", log.Ldate|log.Ltime)
	}

	// a.mux = http.NewServeMux()
	a.server = &http.Server{
		Addr:    ":8080",
		Handler: a.defineRoutes(),
	}

	return a
}

func (a *app) gracefulShutdown(done chan struct{}) {

	exit := make(chan os.Signal, 1)
	signal.Notify(exit, syscall.SIGINT, syscall.SIGTERM)
	<-exit

	if err := a.server.Close(); err != nil {
		a.logger.Println("Failed to kill the server: ", err)
	}

	if err := a.model.Disconnect(); err != nil {
		a.logger.Println("Failed to disconnect from database: ", err)
	}

	if err := a.logFile.Close(); err != nil {
		log.Println("Failed to close log file")
	}

	done <- struct{}{}

}

func (a *app) start() {
	done := make(chan struct{})
	go a.gracefulShutdown(done)
	a.logger.Println("Starting...")
	a.server.ListenAndServe()
	<-done
	log.Println("Graceful shutdown")
}

func main() {
	a := new()
	a.start()
}
