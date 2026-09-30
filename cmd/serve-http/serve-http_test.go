package serve_http

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func udpSink(t *testing.T) string {
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	return conn.LocalAddr().String()
}

func get(mux *http.ServeMux, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestSingleTarget(t *testing.T) {
	mux := newMux([]string{"00:a0:c9:14:c8:29"}, udpSink(t), false, func() {})

	assert.Equal(t, http.StatusOK, get(mux, "/wake").Code)
	assert.Equal(t, http.StatusOK, get(mux, "/wake/00:a0:c9:14:c8:29").Code)
	assert.Equal(t, http.StatusBadRequest, get(mux, "/unknown").Code)
}

func TestMultipleTargets(t *testing.T) {
	mux := newMux([]string{"00:a0:c9:14:c8:29", "00:a0:c9:14:c8:30"}, udpSink(t), false, func() {})

	assert.Equal(t, http.StatusBadRequest, get(mux, "/wake").Code)
	assert.Equal(t, http.StatusOK, get(mux, "/wake/00:a0:c9:14:c8:29").Code)
	assert.Equal(t, http.StatusOK, get(mux, "/wake/00:a0:c9:14:c8:30").Code)
}

func TestSendFailure(t *testing.T) {
	mux := newMux([]string{"00:a0:c9:14:c8:29"}, "", false, func() {})
	assert.Equal(t, http.StatusInternalServerError, get(mux, "/wake").Code)
}

func TestKill(t *testing.T) {
	calls := 0
	stop := func() { calls++ }

	mux := newMux([]string{"00:a0:c9:14:c8:29"}, udpSink(t), false, stop)
	assert.Equal(t, http.StatusBadRequest, get(mux, "/kill").Code)
	assert.Equal(t, 0, calls)

	mux = newMux([]string{"00:a0:c9:14:c8:29"}, udpSink(t), true, stop)
	assert.Equal(t, http.StatusOK, get(mux, "/kill").Code)
	assert.Equal(t, http.StatusOK, get(mux, "/kill").Code)
	assert.Equal(t, 2, calls)
}
