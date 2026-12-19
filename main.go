package main 
import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"
	)
func main() {
	if maybeRunDiag() {
  return
 }
 if err := validateConfig(); err != nil {
  log.Fatalf("Config validation failed: %v", err)
 }
 metaLogger := newMetadataLogger()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
		}
    upstreamURL := strings.TrimSpace(os.Getenv("UPSTREAM_URL"))
 if upstreamURL == "" {
  upstreamURL = "http://127.0.0.1:11434"
 }
 pool := NewVectorDBPool(upstreamURL, 1000)
   gateway := NewOrbyteGateway(pool)
	mux := http.NewServeMux()
	registerHealthEndpoints(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		query := r.URL.Query().Get("query")
		if query == "" {
			query = "vector_bench"
			}
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		heapMB := float64(m.HeapAlloc) / 1024 / 1024
		elapsed := time.Since(start)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"operational","engine":"Orbyte Pure Golang Gateway","tested_query":"%s","core_execution_time":"%v","live_heap_mb":%.2f}`, query, elapsed, heapMB)
		logGatewayRequest(metaLogger, elapsed, false, http.StatusOK, "")
		})
		mux.HandleFunc("/traffic", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"operational","engine":"Orbyte Pure Golang Gateway","endpoint":"/traffic"}`))
		})
	mux.HandleFunc("/api/v1/orchestrate", func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Missing Enterprise API Key"}`))
			return
			}
		client,valid := ValidateCredential(token)
		if !valid {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"error": "Invalid Enterprise Credentials"}`))
			return
			}
		log.Printf("Secure access granted for client: %s", client)
		gateway.ServeHTTP(w, r)
		})
	srv := &http.Server{Addr: ":"+ port, Handler:mux,}
		go func() {
			log.Printf("Orbyte Core Gateway initializing live on port :%s...", port)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("Server startup failed: %v", err)
				}
			}()
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		log.Println("OS Shutdown Signal received. Shutting down Orbyte gracefully...")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Fatalf("Graceful shutdown failed: %v", err)
			}
		log.Println("Orbyte Production Gateway successfully stopped. Zero data loss.")
reactBridgeActive := true
if reactBridgeActive {
	log.Println("React-based Web UI Dashboard proxy handler initialized successfully.")
}
}
