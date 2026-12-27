package server

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/sowwushnik/assignment2/internal/model"
	"github.com/sowwushnik/assignment2/internal/store"
)

type Server struct {
	s     *store.Store[string, string]
	mux   *http.ServeMux
	req   atomic.Int64
	start time.Time
}

func New(s *store.Store[string, string]) *Server {
	srv := &Server{
		s:     s,
		mux:   http.NewServeMux(),
		start: time.Now(),
	}

	srv.mux.HandleFunc("POST /data", srv.postData)
	srv.mux.HandleFunc("GET /data", srv.getAll)
	srv.mux.HandleFunc("GET /data/{key}", srv.getKey)
	srv.mux.HandleFunc("DELETE /data/{key}", srv.delKey)
	srv.mux.HandleFunc("GET /stats", srv.getStats)

	return srv
}

func (srv *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.req.Add(1)
		srv.mux.ServeHTTP(w, r)
	})
}

func (srv *Server) Count() int64 {
	return srv.req.Load()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (srv *Server) postData(w http.ResponseWriter, r *http.Request) {
	var p model.Pair
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrResp{Error: "invalid json"})
		return
	}
	if p.Key == "" || p.Value == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrResp{Error: "key and value are required"})
		return
	}
	srv.s.Set(p.Key, p.Value)
	writeJSON(w, http.StatusCreated, p)
}

func (srv *Server) getAll(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, srv.s.Snapshot())
}

func (srv *Server) getKey(w http.ResponseWriter, r *http.Request) {
	k := r.PathValue("key")
	v, ok := srv.s.Get(k)
	if !ok {
		writeJSON(w, http.StatusNotFound, model.ErrResp{Error: "key " + k + " not found"})
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: k, Value: v})
}

func (srv *Server) delKey(w http.ResponseWriter, r *http.Request) {
	k := r.PathValue("key")
	if !srv.s.Delete(k) {
		writeJSON(w, http.StatusNotFound, model.ErrResp{Error: "key " + k + " not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": k})
}

func (srv *Server) getStats(w http.ResponseWriter, r *http.Request) {
	st := model.Stats{
		Requests:      srv.Count(),
		Keys:          len(srv.s.Snapshot()),
		UptimeSeconds: int64(time.Since(srv.start).Seconds()),
	}
	writeJSON(w, http.StatusOK, st)
}
