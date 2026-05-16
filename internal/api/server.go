package api

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	handler  *Handler
	apiKeys  []string
	port     int
}

func NewServer(handler *Handler, apiKeys []string, port int) *Server {
	return &Server{
		handler: handler,
		apiKeys: apiKeys,
		port:    port,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", s.handle(s.handler.Health))
	mux.HandleFunc("GET /api/v1/providers", s.handle(s.handler.Providers))

	mux.HandleFunc("POST /api/v1/analyze/hedgefund", s.handle(s.handler.HedgeFund))
	mux.HandleFunc("POST /api/v1/analyze/devilsadvocate", s.handle(s.handler.DevilsAdvocate))
	mux.HandleFunc("POST /api/v1/analyze/supplychain", s.handle(s.handler.SupplyChain))
	mux.HandleFunc("POST /api/v1/analyze/earnings", s.handle(s.handler.Earnings))
	mux.HandleFunc("POST /api/v1/analyze/mega", s.handle(s.handler.Mega))

	mux.HandleFunc("GET /api/v1/market/quote/", s.handle(s.handler.Quote))
	mux.HandleFunc("GET /api/v1/market/fundamentals/", s.handle(s.handler.Fundamentals))
	mux.HandleFunc("GET /api/v1/market/technicals/", s.handle(s.handler.Technicals))

	mux.HandleFunc("GET /api/v1/portfolio", s.handle(s.handler.Portfolio))
	mux.HandleFunc("POST /api/v1/portfolio/buy", s.handle(s.handler.Buy))
	mux.HandleFunc("POST /api/v1/portfolio/sell", s.handle(s.handler.Sell))

	mux.HandleFunc("GET /api/v1/report/", s.handle(s.handler.Report))

	var handler http.Handler = mux
	if len(s.apiKeys) > 0 {
		handler = s.authMiddleware(mux)
	}
	handler = s.corsMiddleware(s.loggingMiddleware(handler))

	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("API server listening on %s", addr)
	return http.ListenAndServe(addr, handler)
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/health" {
			next.ServeHTTP(w, r)
			return
		}

		key := r.Header.Get("X-API-Key")
		if key == "" {
			auth := r.Header.Get("Authorization")
			if strings.HasPrefix(auth, "Bearer ") {
				key = strings.TrimPrefix(auth, "Bearer ")
			}
		}

		if key == "" {
			writeError(w, http.StatusUnauthorized, "missing API key: use X-API-Key or Authorization header")
			return
		}

		for _, valid := range s.apiKeys {
			if subtle.ConstantTimeCompare([]byte(key), []byte(valid)) == 1 {
				next.ServeHTTP(w, r)
				return
			}
		}
		writeError(w, http.StatusUnauthorized, "invalid API key")
	})
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start).Round(time.Millisecond))
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handle(fn func(w http.ResponseWriter, r *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		fn(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}
