// SPDX-License-Identifier: MIT

package charger

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/util/sponsor"
	"github.com/evcc-io/evcc/util/templates"
	"github.com/gorilla/websocket"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/core"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/types"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

func TestOCPPTemplatesWithoutToken(t *testing.T) {
	withoutOCPPSponsor(t)
	require.False(t, sponsor.IsAuthorized())
	count := 0
	for _, tmpl := range templates.ByClass(templates.Charger) {
		if tmpl.Template == "plugchoice" {
			require.Contains(t, tmpl.Requirements.EVCC, templates.RequirementSponsorship)
		}
		if !slices.Contains(tmpl.Protocols, templates.ProtocolOCPP) || tmpl.Template == "plugchoice" {
			continue
		}
		count++
		t.Run(tmpl.Template, func(t *testing.T) {
			require.NotContains(t, tmpl.Requirements.EVCC, templates.RequirementSponsorship)
			b, _, err := tmpl.RenderResult(templates.Charger, templates.RenderModeInstance, map[string]any{"stationid": "garage", "connector": "2"})
			require.NoError(t, err)
			var data map[string]any
			require.NoError(t, yaml.Unmarshal(b, &data))
			require.Equal(t, "ocpp", data["type"])
			require.Equal(t, "garage", data["stationid"])
			require.Equal(t, 2, data["connector"])
		})
	}
	require.GreaterOrEqual(t, count, 32)
}

func (suite *ocppTestSuite) TestOpenConnectors() {
	t := suite.T()
	require.False(t, sponsor.IsAuthorized())
	id := suite.stationID("garage")
	cp, _, _ := suite.startChargePoint(id, 1)
	require.NoError(t, cp.Start(ocppTestUrl))
	open := func(n int) *OCPP {
		device, err := NewOCPPFromConfig(t.Context(), map[string]any{"stationid": id, "connector": n, "connecttimeout": "10s"})
		require.NoError(t, err)
		return device.(*OCPP)
	}
	first := open(1)
	_, err := cp.StatusNotification(2, core.NoError, core.ChargePointStatusPreparing)
	require.NoError(t, err)
	second := open(2)
	status, err := second.Status()
	require.NoError(t, err)
	require.Equal(t, api.StatusB, status)
	_, err = cp.Heartbeat()
	require.NoError(t, err)
	auth, err := cp.Authorize("fixture")
	require.NoError(t, err)
	require.Equal(t, types.AuthorizationStatusAccepted, auth.IdTagInfo.Status)
	start, err := cp.StartTransaction(2, "fixture", 0, types.NewDateTime(time.Now()))
	require.NoError(t, err)
	tx, err := first.conn.TransactionID()
	require.NoError(t, err)
	require.Zero(t, tx)
	require.ErrorIs(t, first.conn.RemoteStopTransaction(), api.ErrNotAvailable)
	require.NoError(t, second.conn.RemoteStartTransactionRequest("fixture"))
	require.NoError(t, second.MaxCurrentMillis(9.99))
	for _, v := range []float64{-1, math.Inf(1), math.NaN()} {
		require.Error(t, second.MaxCurrentMillis(v))
	}
	require.InDelta(t, 9.9, second.applied, 0.001)
	require.NoError(t, second.conn.RemoteStopTransaction())
	_, err = cp.StopTransaction(42, types.NewDateTime(time.Now()), start.TransactionId)
	require.NoError(t, err)
	require.NoError(t, second.conn.ClearChargingProfile(second.cp.ProfileSettings().ID))
	require.False(t, first.sent)
}

func TestOCPPConnectDeadline(t *testing.T) {
	withoutOCPPSponsor(t)
	_, err := NewOCPPFromConfig(t.Context(), map[string]any{"stationid": "missing-device", "connecttimeout": "20ms"})
	require.True(t, errors.Is(err, api.ErrTimeout), "%v", err)
}

func (suite *ocppTestSuite) TestInvalidCalls() {
	t := suite.T()
	dialer := websocket.Dialer{Subprotocols: []string{"ocpp1.6"}, HandshakeTimeout: 5 * time.Second}
	ws, resp, err := dialer.DialContext(t.Context(), ocppTestUrl+"/"+suite.stationID("invalid"), nil)
	if resp != nil {
		defer resp.Body.Close()
	}
	require.NoError(t, err)
	defer ws.Close()
	require.NoError(t, ws.SetReadDeadline(time.Now().Add(5*time.Second)))
	for _, tc := range []struct {
		action string
		result float64
	}{{"UnknownAction", 4}, {"StatusNotification", 4}, {"Heartbeat", 3}} {
		require.NoError(t, ws.WriteJSON([]any{2, tc.action, tc.action, map[string]any{}}))
		var reply []any
		require.NoError(t, ws.ReadJSON(&reply))
		require.GreaterOrEqual(t, len(reply), 3)
		require.Equal(t, tc.action, reply[1])
		require.Equal(t, tc.result, reply[0])
	}
}

func (suite *ocppTestSuite) TestAnonymousStationConnectedBeforeConfiguration() {
	t := suite.T()
	id := suite.stationID("early")
	cp, _, _ := suite.startChargePoint(id, 1)
	require.NoError(t, cp.Start(ocppTestUrl))
	boot, err := cp.BootNotification("model", "vendor")
	require.NoError(t, err)
	require.Equal(t, core.RegistrationStatusPending, boot.Status)

	device, err := NewOCPPFromConfig(t.Context(), map[string]any{"connecttimeout": "4s"})
	require.NoError(t, err)
	require.Equal(t, id, device.(*OCPP).cp.ID())
}
