// Layanan HTTP kecil untuk mengecek apakah authToken JMS masih berlaku.
package main

import (
	"context"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed index.html
var page []byte

type config struct {
	url    string // endpoint checkToken
	header string // nama header token di upstream
	apiKey string // opsional, melindungi /check
	client *http.Client
}

type result struct {
	Status       string `json:"status"` // valid | invalid | unknown
	UpstreamHTTP int    `json:"upstream_http,omitempty"`
	UpstreamCode any    `json:"upstream_code,omitempty"`
	Message      string `json:"message,omitempty"`
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// check memanggil upstream. HTTP 200 saja belum tentu valid, jadi body ikut dibaca.
func (c config) check(ctx context.Context, token string) result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return result{Status: "unknown", Message: "URL upstream tidak valid"}
	}
	req.Header.Set(c.header, token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("upstream error: %v", err)
		return result{Status: "unknown", Message: "gagal menghubungi server JMS"}
	}
	defer resp.Body.Close()

	res := result{Status: "unknown", UpstreamHTTP: resp.StatusCode}
	if resp.StatusCode == http.StatusUnauthorized {
		res.Status = "invalid"
		return res
	}

	var body struct {
		Succ *bool  `json:"succ"`
		Code any    `json:"code"`
		Msg  string `json:"msg"`
		Data any    `json:"data"`
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body)
	if resp.StatusCode != http.StatusOK || err != nil || body.Succ == nil {
		res.Message = "respons upstream tidak dikenali"
		return res
	}

	res.UpstreamCode, res.Message = body.Code, body.Msg
	if *body.Succ && body.Data != false {
		res.Status = "valid"
	} else {
		res.Status = "invalid"
	}
	return res
}

func (c config) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /check", func(w http.ResponseWriter, r *http.Request) {
		if c.apiKey != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-API-Key")), []byte(c.apiKey)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "X-API-Key salah"})
			return
		}
		// Token hanya lewat header agar tidak tercatat di log URL.
		token := strings.TrimSpace(r.Header.Get("authToken"))
		if token == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "header authToken wajib diisi"})
			return
		}
		res := c.check(r.Context(), token)
		code := http.StatusOK
		if res.Status == "unknown" {
			code = http.StatusBadGateway
		}
		writeJSON(w, code, res)
	})
	return mux
}

func main() {
	c := config{
		url:    env("CHECK_URL", "https://jmsgw.jntexpress.id/authn/checkToken"),
		header: env("TOKEN_HEADER", "authToken"),
		apiKey: os.Getenv("API_KEY"),
		client: &http.Client{
			Timeout: 15 * time.Second,
			// Jangan ikuti redirect supaya token tidak terkirim ke tempat lain.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	if c.apiKey == "" {
		log.Print("PERINGATAN: API_KEY kosong, /check bisa diakses siapa saja")
	}
	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           c.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
