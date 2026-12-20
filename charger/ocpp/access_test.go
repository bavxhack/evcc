// SPDX-License-Identifier: MIT

package ocpp

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	ocpp16 "github.com/lorenzodonini/ocpp-go/ocpp1.6"
	"github.com/stretchr/testify/require"
)

func TestStationTLS(t *testing.T) {
	fixture := httptest.NewTLSServer(nil)
	defer fixture.Close()
	pair := fixture.TLS.Certificates[0]
	key, err := x509.MarshalPKCS8PrivateKey(pair.PrivateKey)
	require.NoError(t, err)
	file := func(name string, data []byte) string {
		path := filepath.Join(t.TempDir(), name)
		require.NoError(t, os.WriteFile(path, data, 0600))
		return path
	}
	cfg := Config{
		TLSCert:      file("cert", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.Certificate[0]})),
		TLSKey:       file("key", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})),
		PasswordFile: file("auth", []byte(`{"garage":"test-only"}`)),
	}
	for _, invalid := range []Config{{TLSCert: cfg.TLSCert}, {PasswordFile: file("empty", []byte("{}"))}} {
		_, _, err := stationServer(invalid)
		require.Error(t, err)
	}
	server, validate, err := stationServer(cfg)
	require.NoError(t, err)
	cs := ocpp16.NewCentralSystem(nil, server)
	cs.SetNewChargingStationValidationHandler(validate)
	go cs.Start(0, "/{ws}")
	require.Eventually(t, func() bool { return server.Addr() != nil }, 3*time.Second, 10*time.Millisecond)
	defer cs.Stop()
	roots := x509.NewCertPool()
	roots.AddCert(fixture.Certificate())
	dialer := websocket.Dialer{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}, Subprotocols: []string{"ocpp1.6"}, HandshakeTimeout: 3 * time.Second}
	dial := func(id, password string, accepted bool) {
		url := fmt.Sprintf("wss://127.0.0.1:%d/%s", server.Addr().Port, id)
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
		require.NoError(t, err)
		req.SetBasicAuth("garage", password)
		conn, res, err := dialer.DialContext(t.Context(), url, req.Header)
		if res != nil {
			defer res.Body.Close()
		}
		if accepted {
			require.NoError(t, err)
			t.Cleanup(func() { conn.Close() })
			require.Equal(t, "ocpp1.6", conn.Subprotocol())
		} else {
			require.Error(t, err)
			require.NotNil(t, res)
			require.Equal(t, http.StatusUnauthorized, res.StatusCode)
		}
	}
	dial("garage", "wrong", false)
	dial("other", "test-only", false)
	dial("garage", "test-only", true)
	require.Eventually(t, func() bool { _, ok := server.GetChannel("garage"); return ok }, time.Second, time.Millisecond)
	dial("garage", "test-only", false)
}
