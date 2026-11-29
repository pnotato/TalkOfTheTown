package server

import (
	"compress/gzip"
	"net/http"
	"strconv"
	"strings"
)

// minGzipBytes is the smallest body worth compressing; below it, gzip's ~20-byte frame and the
// CPU cost outweigh the saving.
const minGzipBytes = 1 << 10

// gzipJSON compresses JSON responses for clients that send Accept-Encoding: gzip. Only the bytes
// on the wire change: handlers still see and save the plain body. Other responses (the built
// client, tiny or already-encoded bodies, anything but 200) pass through untouched.
func gzipJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Encoding")
		if r.Method == http.MethodHead || !acceptsGzip(r.Header.Get("Accept-Encoding")) {
			next.ServeHTTP(w, r)
			return
		}
		gw := &gzipWriter{ResponseWriter: w}
		defer gw.close()
		next.ServeHTTP(gw, r)
	})
}

// acceptsGzip reports whether an Accept-Encoding header lists gzip with a non-zero q.
func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}
		q, ok := strings.CutPrefix(strings.TrimSpace(params), "q=")
		if !ok {
			return true
		}
		f, err := strconv.ParseFloat(q, 64)
		return err == nil && f > 0
	}
	return false
}

// gzipWriter decides at WriteHeader whether to compress, from the status and headers the handler
// set.
type gzipWriter struct {
	http.ResponseWriter
	gz          *gzip.Writer // nil: pass through
	wroteHeader bool
}

func (g *gzipWriter) WriteHeader(status int) {
	if g.wroteHeader {
		return
	}
	g.wroteHeader = true
	h := g.Header()
	small := false
	if n, err := strconv.Atoi(h.Get("Content-Length")); err == nil && n < minGzipBytes {
		small = true
	}
	if status == http.StatusOK && !small && h.Get("Content-Encoding") == "" &&
		strings.HasPrefix(h.Get("Content-Type"), "application/json") {
		h.Del("Content-Length")
		h.Set("Content-Encoding", "gzip")
		g.gz = gzip.NewWriter(g.ResponseWriter)
	}
	g.ResponseWriter.WriteHeader(status)
}

func (g *gzipWriter) Write(b []byte) (int, error) {
	if !g.wroteHeader {
		g.WriteHeader(http.StatusOK)
	}
	if g.gz != nil {
		return g.gz.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

func (g *gzipWriter) close() {
	if g.gz != nil {
		_ = g.gz.Close()
	}
}
