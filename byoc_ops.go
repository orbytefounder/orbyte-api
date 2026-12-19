package main

import (
 "encoding/json"
 "flag"
 "fmt"
 "log/slog"
 "net/http"
 "os"
 "runtime"
 "strings"
 "time"
)

var (
 BuildVersion = "v0.1.0"
 CommitSHA = "dev"
)

func newMetadataLogger() *slog.Logger {
 return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func logGatewayRequest(logger *slog.Logger, latency time.Duration, cacheHit bool, status int, errType string) {
 var m runtime.MemStats
 runtime.ReadMemStats(&m)
 logger.Info("gateway_request",
  "latency_ms", float64(latency.Microseconds())/1000.0,
  "cache_hit", cacheHit,
  "status_code", status,
  "heap_mb", float64(m.HeapAlloc)/(1024*1024),
  "error_type", errType,
 )
}

func validateConfig() error {
 port := strings.TrimSpace(os.Getenv("PORT"))
 if port == "" {
  port = "8080"
 }
 for _, ch := range port {
  if ch < '0' || ch > '9' {
   return fmt.Errorf("invalid PORT %q: digits only", port)
  }
 }
 return nil
}

func registerHealthEndpoints(mux *http.ServeMux) {
 handler := func(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("Content-Type", "application/json")
  _ = json.NewEncoder(w).Encode(map[string]string{
   "status": "ok",
   "version": BuildVersion,
   "commit_sha": CommitSHA,
  })
 }
 mux.HandleFunc("/healthz", handler)
 mux.HandleFunc("/readyz", handler)
}

func maybeRunDiag() bool {
 diag := flag.Bool("diag", false, "print redacted diagnostic summary and exit")
 flag.Parse()
 if !*diag {
  return false
 }
 var m runtime.MemStats
 runtime.ReadMemStats(&m)
 report := map[string]any{
  "version": BuildVersion,
  "commit_sha": CommitSHA,
  "go_version": runtime.Version(),
  "num_goroutine": runtime.NumGoroutine(),
  "heap_mb": float64(m.HeapAlloc) / (1024 * 1024),
  "api_key_present": os.Getenv("ORBYTE_API_KEY") != "",
  "prompts": "redacted",
 }
 enc := json.NewEncoder(os.Stdout)
 enc.SetIndent("", " ")
 _ = enc.Encode(report)
 return true
}
