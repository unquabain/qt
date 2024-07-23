package web

import (
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"quartiles/data"
	"quartiles/tile"
	"sort"

	"github.com/Masterminds/sprig/v3"
	"github.com/apex/log"
)

//go:embed index.html
var index string
var idxTemplate = template.Must(template.New(`index`).Funcs(sprig.TxtFuncMap()).Parse(index))

type ResponseBody struct {
	Tiles   tile.Tiles      `json:"tiles"`
	Matches tile.MatchSlice `json:"matches"`
	Error   error           `json:"error"`
}

type Server struct {
	ServeOne bool
	server   *http.Server
}

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request) {
	log.WithField(`request`, *r).Debug(`INDEX`)
	w.Header().Add(`Content-Type`, `text/html`)
	/*
		tiles := tile.Tiles{
			`ero`, `ra`, `gr`, `ff`,
			`ous`, `fit`, `it`, `tru`,
			`nts`, `tra`, `ade`, `ret`,
			`ro`, `me`, `le`, `or`,
			`ins`, `gist`, `su`, `pro`,
		}
	*/
	tiles := make(tile.Tiles, 20)
	if err := idxTemplate.Execute(w, ResponseBody{Tiles: tiles}); err != nil {
		handleError(500, fmt.Errorf(`could not execute template: %w`, err), w, r)
	}
}

func handleError(code int, err error, w http.ResponseWriter, r *http.Request) {
	log.WithError(err).WithField(`request`, *r).Error(`ERROR`)
	w.WriteHeader(code)
	log.WithField(`request`, *r).Debug(`INDEX`)
	w.Header().Add(`Content-Type`, `text/html`)
	tiles := make(tile.Tiles, 20)
	if err := idxTemplate.Execute(w, ResponseBody{Tiles: tiles, Error: err}); err != nil {
		handleError(500, fmt.Errorf(`could not execute template: %w`, err), w, r)
	}
}

func (s *Server) serveProcess(w http.ResponseWriter, r *http.Request) {
	log.WithField(`request`, *r).Debug(`PROCESS`)
	respBody := ResponseBody{Tiles: make(tile.Tiles, 20)}

	if err := r.ParseForm(); err != nil {
		handleError(400, fmt.Errorf(`could not parse form: %w`, err), w, r)
		return
	}
	log.WithField(`form`, r.Form).Debug(`FORM`)

	tiles := r.Form[`tiles`]
	if lt := len(tiles); lt != 20 {
		handleError(400, fmt.Errorf(`unexpected number of tiles: expected 20; found %d`, lt), w, r)
		return
	}

	for i, t := range tiles {
		if t == `` {
			handleError(400, fmt.Errorf(`unexpected empty tile at index %d`, i), w, r)
			return
		}
		respBody.Tiles[i] = tile.Tile(t)
	}

	respBody.Matches = respBody.Tiles.FindAllIn(data.Words)
	sort.Sort(respBody.Matches)
	w.Header().Add(`Content-Type`, `text/html`)
	log.WithField(`matches`, respBody.Matches).Debug(`MATCHES`)
	if err := idxTemplate.Execute(w, respBody); err != nil {
		handleError(500, fmt.Errorf(`could not encode response: %w`, err), w, r)
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.serveIndex(w, r)
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		s.serveProcess(w, r)
	default:
		w.WriteHeader(404)
		fmt.Fprintf(w, `Not Found`)
	}
	if s.ServeOne {
		go s.server.Shutdown(context.Background())
	}
}

func (s *Server) Run(addr string) error {
	s.server = &http.Server{
		Addr:    addr,
		Handler: s,
	}
	/*
		s.wg = new(sync.WaitGroup)
			if s.ServeOne {
				s.wg.Add(1)
			}
	*/
	s.server.RegisterOnShutdown(func() {
		log.WithField(`addr`, addr).Debug(`SHUTTING DOWN`)
	})
	log.WithField(`addr`, addr).Info(`STARTING SERVER`)
	if err := s.server.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	log.WithField(`serveOne`, s.ServeOne).Debug(`Server ended: waiting for shutdown to return`)
	// s.wg.Wait()
	log.Debug(`Shutdown returned`)
	return nil
}
