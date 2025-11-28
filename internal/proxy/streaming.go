package proxy

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

// IsStreamingRequest checks if the request body contains "stream": true.
// It uses a TeeReader to avoid consuming the body, allowing it to be read again.
func IsStreamingRequest(req *http.Request) (bool, error) {
	if req.Body == nil {
		return false, nil
	}

	// Read the body
	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		return false, err
	}

	// Restore the body for subsequent reads
	req.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	// Check for empty body
	if len(bodyBytes) == 0 {
		return false, nil
	}

	// Parse JSON to check for stream field
	var body map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		// Not valid JSON, assume non-streaming
		return false, nil
	}

	stream, ok := body["stream"]
	if !ok {
		return false, nil
	}

	streamBool, ok := stream.(bool)
	return ok && streamBool, nil
}

// StreamResponse streams an SSE response from upstream to the client.
// It sets appropriate SSE headers, flushes headers immediately, and
// copies chunks from upstream while flushing after each chunk.
func StreamResponse(w http.ResponseWriter, resp *http.Response) error {
	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Copy other relevant headers from upstream
	for key, values := range resp.Header {
		// Skip headers we explicitly set
		lowerKey := http.CanonicalHeaderKey(key)
		if lowerKey == "Content-Type" || lowerKey == "Cache-Control" || lowerKey == "Connection" {
			continue
		}
		// Skip hop-by-hop headers
		if isHopByHopHeader(key) {
			continue
		}
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Flush headers immediately
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	// Stream the response body
	return copyWithFlush(w, resp.Body)
}

// copyWithFlush copies data from src to dst, flushing after each chunk.
// It reads line by line for SSE compatibility.
func copyWithFlush(dst http.ResponseWriter, src io.Reader) error {
	flusher, canFlush := dst.(http.Flusher)

	// Use buffered reader for line-by-line reading (SSE format)
	reader := bufio.NewReader(src)

	for {
		// Read until newline (SSE events are line-delimited)
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			if _, writeErr := dst.Write(line); writeErr != nil {
				return writeErr
			}
			if canFlush {
				flusher.Flush()
			}
		}

		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

// CopyResponse copies a non-streaming response from upstream to the client.
// It preserves headers and status code.
func CopyResponse(w http.ResponseWriter, resp *http.Response) error {
	// Copy headers
	for key, values := range resp.Header {
		// Skip hop-by-hop headers
		if isHopByHopHeader(key) {
			continue
		}
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Write status code
	w.WriteHeader(resp.StatusCode)

	// Copy body
	_, err := io.Copy(w, resp.Body)
	return err
}

// isHopByHopHeader returns true if the header is a hop-by-hop header
// that should not be forwarded.
func isHopByHopHeader(header string) bool {
	hopByHop := map[string]bool{
		"Connection":          true,
		"Keep-Alive":          true,
		"Proxy-Authenticate":  true,
		"Proxy-Authorization": true,
		"Te":                  true,
		"Trailer":             true,
		"Transfer-Encoding":   true,
		"Upgrade":             true,
	}
	return hopByHop[http.CanonicalHeaderKey(header)]
}
