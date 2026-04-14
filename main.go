package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	fluent "github.com/fluent/fluent-logger-golang/fluent"
)

type FluentLogger struct {
	logger *fluent.Fluent
}

func NewFluentLogger() (*FluentLogger, error) {
	f, err := fluent.New(fluent.Config{
		FluentPort: 24224,
		FluentHost: "localhost",
		TagPrefix:  "demo",
	})
	if err != nil {
		return nil, err
	}
	return &FluentLogger{logger: f}, nil
}

func (l *FluentLogger) Post(tag string, data map[string]string) error {
	return l.logger.Post(tag, data)
}

func (l *FluentLogger) Close() error {
	return l.logger.Close()
}

var appLogger *FluentLogger

func main() {
	// Initialize Fluentd logger
	var err error
	appLogger, err = NewFluentLogger()
	if err != nil {
		log.Fatalf("Failed to connect to Fluentd: %v", err)
	}
	defer appLogger.Close()

	log.Println("Connected to Fluentd on localhost:24224")

	// Setup routes
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/log", logHandler)
	http.HandleFunc("/logs", logsViewerHandler)

	// Server configuration
	port := ":8080"
	server := &http.Server{
		Addr:         port,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server starting on port %s...", port)

	// Start server
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := map[string]any{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"fluentd":   "connected",
	}

	respondWithJSON(w, http.StatusOK, response)
}

func logHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	message := r.URL.Query().Get("message")
	level := r.URL.Query().Get("level")
	if level == "" {
		level = "info"
	}

	if message == "" {
		respondWithError(w, http.StatusBadRequest, "message parameter is required")
		return
	}

	data := map[string]string{
		"message": message,
		"level":   level,
		"time":    time.Now().Format(time.RFC3339),
	}

	tag := "app.log"
	err := appLogger.Post(tag, data)
	if err != nil {
		log.Printf("Failed to post to Fluentd: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	log.Printf("Logged: [%s] %s", level, message)

	respondWithJSON(w, http.StatusOK, map[string]string{
		"status":  "logged",
		"message": message,
		"level":   level,
	})
}

func logsViewerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Find all log files matching pattern
	logFiles, err := filepath.Glob("./logs/app.*.log")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to read log files")
		return
	}

	if len(logFiles) == 0 {
		respondWithJSON(w, http.StatusOK, []any{})
		return
	}

	// Initialize as empty slice to avoid null JSON response
	allLogs := []any{}

	// Read and parse log files
	for _, logFile := range logFiles {
		file, err := os.Open(logFile)
		if err != nil {
			log.Printf("Failed to open log file %s: %v", logFile, err)
			continue
		}

		content, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			log.Printf("Failed to read log file %s: %v", logFile, err)
			continue
		}

		// Parse JSON lines
		lines := string(content)
		var logEntry map[string]any
		if err := json.Unmarshal([]byte(lines), &logEntry); err == nil {
			allLogs = append(allLogs, logEntry)
		} else {
			log.Printf("Failed to parse JSON from %s: %v, content: %s", logFile, err, lines)
		}
	}

	respondWithJSON(w, http.StatusOK, allLogs)
}

func respondWithJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{
		"error": message,
	})
}
