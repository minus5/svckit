package main

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"

	"github.com/minus5/svckit/env"
	"github.com/minus5/svckit/log"
)

func appHTTPServer(interupt context.Context, portLabel, appRoot string) {
	srv := &http.Server{
		Addr: env.Address(portLabel),
		Handler: &appServer{
			fileServer: http.FileServer(http.Dir(appRoot)),
		},
	}
	go func() {
		<-interupt.Done()
		srv.Shutdown(context.Background())
	}()
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Error(err)
	}
}

type appServer struct {
	fileServer http.Handler
}

func (s *appServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path[1:]
	switch path {
	case "health_check":
		w.WriteHeader(http.StatusOK)
	case "ping":
		w.WriteHeader(http.StatusOK)
	case "log/info":
		s.info(w, r)
	case "log/error":
		s.error(w, r)
	default:
		s.fileServer.ServeHTTP(w, r)
	}
}

func (s *appServer) info(w http.ResponseWriter, r *http.Request) {
	s.log(w, r, false)
}

func (s *appServer) error(w http.ResponseWriter, r *http.Request) {
	s.log(w, r, true)
}

func (s *appServer) log(w http.ResponseWriter, r *http.Request, isError bool) {
	defer r.Body.Close()
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		//log.Error(err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if len(body) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	hm := make(map[string]interface{})
	for k, v := range r.Header {
		if len(v) == 1 {
			hm[k] = v[0]
		} else {
			hm[k] = v
		}
	}
	h, err := json.Marshal(hm)
	if err != nil {
		log.Error(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	l := log.Jc("body", body).
		Jc("header", h)
	if isError {
		l.Error(nil)
	} else {
		l.Info("")
	}

	w.WriteHeader(http.StatusOK)
}
