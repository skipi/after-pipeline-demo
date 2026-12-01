package main

import (
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/expr-lang/expr"
	"github.com/golang-jwt/jwt/v4"
	"github.com/skipi/calculator/go/calc"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/number"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	"gopkg.in/yaml.v3"
)

const maxBody = 1 << 20

type server struct {
	mu         sync.Mutex
	history    []result
	receiptKey []byte
}

func newServer() *server {
	key := []byte(os.Getenv("RECEIPT_KEY"))
	if len(key) == 0 {
		key = make([]byte, 32)
		rand.Read(key)
	}
	return &server{receiptKey: key}
}

type result struct {
	Expr      string  `json:"expr"`
	Result    float64 `json:"result"`
	Formatted string  `json:"formatted,omitempty"`
	Receipt   string  `json:"receipt,omitempty"`
	Error     string  `json:"error,omitempty"`
}

func newMux(s *server) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", page)
	mux.HandleFunc("GET /eval", s.eval)
	mux.HandleFunc("POST /batch", s.batch)
	mux.HandleFunc("POST /formula", s.formula)
	mux.HandleFunc("GET /history.pb", s.historyProto)
	return mux
}

func (s *server) eval(w http.ResponseWriter, r *http.Request) {
	expr := r.URL.Query().Get("expr")
	v, err := calc.Eval(expr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, result{Expr: expr, Error: err.Error()})
		return
	}
	tag := language.English
	if tags, _, err := language.ParseAcceptLanguage(r.Header.Get("Accept-Language")); err == nil && len(tags) > 0 {
		tag = tags[0]
	}
	receipt, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"expr":   expr,
		"result": v,
		"iat":    time.Now().Unix(),
	}).SignedString(s.receiptKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res := result{Expr: expr, Result: v, Formatted: message.NewPrinter(tag).Sprint(number.Decimal(v)), Receipt: receipt}
	s.record(res)
	writeJSON(w, http.StatusOK, res)
}

func (s *server) batch(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var req struct {
		Expressions []string `yaml:"expressions"`
	}
	if err := yaml.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid YAML: "+err.Error(), http.StatusBadRequest)
		return
	}
	out := make([]result, 0, len(req.Expressions))
	for _, expr := range req.Expressions {
		v, err := calc.Eval(expr)
		if err != nil {
			out = append(out, result{Expr: expr, Error: err.Error()})
			continue
		}
		res := result{Expr: expr, Result: v}
		s.record(res)
		out = append(out, res)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) formula(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Formula string         `json:"formula"`
		Vars    map[string]any `json:"vars"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxBody)).Decode(&req); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	out, err := expr.Eval(req.Formula, req.Vars)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"formula": req.Formula, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"formula": req.Formula, "result": out})
}

func (s *server) historyProto(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	items := make([]any, 0, len(s.history))
	for _, h := range s.history {
		items = append(items, map[string]any{"expr": h.Expr, "result": h.Result})
	}
	s.mu.Unlock()
	list, err := structpb.NewList(items)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data, err := proto.Marshal(list)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-protobuf")
	w.Write(data)
}

func (s *server) record(res result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.history = append(s.history, res)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
