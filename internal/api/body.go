package api

import (
	"context"
	"io"
	"net/http"
)

// maxBodyBytes is ListenBrainz's MAX_LISTEN_PAYLOAD_SIZE. It caps every request body, which
// bounds memory because the generated handlers read the whole body before decoding it.
const maxBodyBytes = 10240000

type bodyKey struct{}

// countedBody counts the bytes read from a request body.
type countedBody struct {
	io.ReadCloser

	read int64
}

func (b *countedBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.read += int64(n)

	return n, err //nolint:wrapcheck // io.Reader callers compare against io.EOF
}

// limitBody caps the request body at maxBodyBytes and counts the bytes read, so
// submit-listens can check ListenBrainz's per-listen size limit once the body is decoded.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := &countedBody{ReadCloser: http.MaxBytesReader(w, r.Body, maxBodyBytes)}

		r = r.WithContext(context.WithValue(r.Context(), bodyKey{}, body))
		r.Body = body

		next.ServeHTTP(w, r)
	})
}
