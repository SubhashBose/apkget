package apkget

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A download that keeps receiving data must not be cut off by the client's
// whole-request timeout, which is meant for page fetches.
func TestDownloadFileOutlivesClientTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		for i := 0; i < 8; i++ {
			_, _ = w.Write([]byte("chunk"))
			flusher.Flush()
			time.Sleep(50 * time.Millisecond)
		}
	}))
	defer server.Close()

	client := &http.Client{Timeout: 150 * time.Millisecond}
	dest := filepath.Join(t.TempDir(), "app.apk")
	n, sum, err := downloadFile(context.Background(), client, server.URL, dest, nil)
	if err != nil {
		t.Fatalf("downloadFile() error = %v, want success past the client timeout", err)
	}
	if n != 40 || sum == "" {
		t.Fatalf("downloadFile() = %d bytes, sum %q; want 40 bytes and a digest", n, sum)
	}
	if _, err := os.Stat(dest); err != nil {
		t.Fatalf("destination missing: %v", err)
	}
}

// A download that stops receiving data must still fail instead of hanging.
func TestDownloadFileReportsStall(t *testing.T) {
	previous := downloadStallTimeout
	downloadStallTimeout = 100 * time.Millisecond
	defer func() { downloadStallTimeout = previous }()

	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte("partial"))
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	defer close(release)

	dest := filepath.Join(t.TempDir(), "app.apk")
	_, _, err := downloadFile(context.Background(), &http.Client{}, server.URL, dest, nil)
	if !errors.Is(err, errDownloadStalled) {
		t.Fatalf("downloadFile() error = %v, want %v", err, errDownloadStalled)
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Fatalf("destination should not exist after a stall, stat error = %v", statErr)
	}
}
