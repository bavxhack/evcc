// SPDX-License-Identifier: MIT

package ocpp

import (
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/lorenzodonini/ocpp-go/ws"
)

// stationServer validates the complete listener configuration before binding.
// The password file is deliberately separate from settings published to the UI.
func stationServer(cfg Config) (ws.Server, error) {
	var options []ws.ServerOpt
	if cfg.TLSCert != "" || cfg.TLSKey != "" {
		if _, err := tls.LoadX509KeyPair(cfg.TLSCert, cfg.TLSKey); err != nil {
			return nil, errors.New("OCPP: invalid TLS certificate or key")
		}
		options = append(options, ws.WithServerTLSConfig(cfg.TLSCert, cfg.TLSKey, &tls.Config{MinVersion: tls.VersionTLS12}))
	}
	var users map[string]string
	if cfg.PasswordFile != "" {
		data, err := os.ReadFile(cfg.PasswordFile)
		if err != nil || json.Unmarshal(data, &users) != nil || len(users) == 0 {
			return nil, errors.New("OCPP: invalid station password file")
		}
		for id, pw := range users {
			if id == "" || pw == "" {
				return nil, errors.New("OCPP: empty station credential")
			}
		}
	}
	srv := ws.NewServer(options...)
	srv.AddSupportedSubprotocol("ocpp1.6")
	srv.SetCheckClientHandler(func(id string, r *http.Request) bool {
		if id == "" || len(id) > 255 || strings.ContainsAny(id, "/\\\r\n") {
			return false
		}
		if users != nil {
			user, pass, ok := r.BasicAuth()
			secret, known := users[id]
			a, b := sha256.Sum256([]byte(pass)), sha256.Sum256([]byte(secret))
			if !ok || !known || user != id || subtle.ConstantTimeCompare(a[:], b[:]) != 1 {
				return false
			}
		}
		_, connected := srv.GetChannel(id)
		return !connected
	})
	return srv, nil
}
