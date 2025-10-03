package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// response untuk success
type helloResp struct {
	Message string `json:"message"`
}

// response untuk error
type errResp struct {
	Error string `json:"error"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	// Tambahkan context timeout 2 detik
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	done := make(chan struct{})

	go func() {
		if r.Method != http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(errResp{Error: "method not allowed"})
			close(done)
			return
		}

		name := r.URL.Query().Get("name")
		if name == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(errResp{Error: "name parameter is required"})
			close(done)
			return
		}

		// Simulasi proses lama (bisa dihapus jika tidak perlu)
		// time.Sleep(3 * time.Second)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(helloResp{Message: "Hello " + name})
		close(done)
	}()

	select {
	case <-ctx.Done():
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusRequestTimeout)
		_ = json.NewEncoder(w).Encode(errResp{Error: "request timeout"})
	case <-done:
		// selesai normal
	}
}

func Soal3() {
	http.HandleFunc("/hello", helloHandler)

	addr := ":8080"
	log.Printf("Server Running at %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
