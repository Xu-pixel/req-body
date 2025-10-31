// Package plugindemo a demo plugin.
package plugindemo

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Config the plugin configuration.
type Config struct {
	OldKey string `json:"oldKey,omitempty"`
	NewKey string `json:"newKey,omitempty"`
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{}
}

// RewriteRequestBody middleware renames a top-level JSON key in the request body.
type RewriteRequestBody struct {
	next   http.Handler
	name   string
	config *Config
}

// New created a new middleware instance.
func New(_ context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	return &RewriteRequestBody{
		next:   next,
		name:   name,
		config: config,
	}, nil
}

func (m *RewriteRequestBody) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	if req == nil || req.Body == nil {
		m.next.ServeHTTP(rw, req)
		return
	}

	contentType := req.Header.Get("Content-Type")
	if !strings.Contains(strings.ToLower(contentType), "application/json") {
		m.next.ServeHTTP(rw, req)
		return
	}

	if enc := req.Header.Get("Content-Encoding"); enc != "" && strings.ToLower(enc) != "identity" {
		m.next.ServeHTTP(rw, req)
		return
	}

	oldKey := strings.TrimSpace(m.config.OldKey)
	newKey := strings.TrimSpace(m.config.NewKey)
	if oldKey == "" || newKey == "" || oldKey == newKey {
		m.next.ServeHTTP(rw, req)
		return
	}

	originalBody, err := io.ReadAll(req.Body)
	if err != nil {
		m.next.ServeHTTP(rw, req)
		return
	}
	_ = req.Body.Close()

	if len(bytes.TrimSpace(originalBody)) == 0 {
		req.Body = io.NopCloser(bytes.NewReader(originalBody))
		req.ContentLength = int64(len(originalBody))
		if req.ContentLength >= 0 {
			req.Header.Set("Content-Length", strconv.FormatInt(req.ContentLength, 10))
			req.TransferEncoding = nil
		}
		m.next.ServeHTTP(rw, req)
		return
	}

	var anyJSON interface{}
	if err := json.Unmarshal(originalBody, &anyJSON); err != nil {
		req.Body = io.NopCloser(bytes.NewReader(originalBody))
		req.ContentLength = int64(len(originalBody))
		if req.ContentLength >= 0 {
			req.Header.Set("Content-Length", strconv.FormatInt(req.ContentLength, 10))
			req.TransferEncoding = nil
		}
		m.next.ServeHTTP(rw, req)
		return
	}

	modified := false

	if obj, ok := anyJSON.(map[string]interface{}); ok {
		if val, exists := obj[oldKey]; exists {
			obj[newKey] = val
			delete(obj, oldKey)
			modified = true
		}

		if modified {
			newBytes, err := json.Marshal(obj)
			if err == nil {
				req.Body = io.NopCloser(bytes.NewReader(newBytes))
				req.ContentLength = int64(len(newBytes))
				if req.ContentLength >= 0 {
					req.Header.Set("Content-Length", strconv.FormatInt(req.ContentLength, 10))
					req.TransferEncoding = nil
				}
			} else {
				req.Body = io.NopCloser(bytes.NewReader(originalBody))
				req.ContentLength = int64(len(originalBody))
				if req.ContentLength >= 0 {
					req.Header.Set("Content-Length", strconv.FormatInt(req.ContentLength, 10))
					req.TransferEncoding = nil
				}
			}
		} else {
			req.Body = io.NopCloser(bytes.NewReader(originalBody))
			req.ContentLength = int64(len(originalBody))
			if req.ContentLength >= 0 {
				req.Header.Set("Content-Length", strconv.FormatInt(req.ContentLength, 10))
				req.TransferEncoding = nil
			}
		}
	} else {
		req.Body = io.NopCloser(bytes.NewReader(originalBody))
		req.ContentLength = int64(len(originalBody))
		if req.ContentLength >= 0 {
			req.Header.Set("Content-Length", strconv.FormatInt(req.ContentLength, 10))
			req.TransferEncoding = nil
		}
	}

	m.next.ServeHTTP(rw, req)
}
