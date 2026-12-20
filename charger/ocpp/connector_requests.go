package ocpp

import (
	"github.com/evcc-io/evcc/api"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/core"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/remotetrigger"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/smartcharging"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/types"
)

func (conn *Connector) ChangeAvailabilityRequest(availabilityType core.AvailabilityType) error {
	return conn.cp.ChangeAvailabilityRequest(conn.id, availabilityType)
}

func (conn *Connector) GetCompositeScheduleRequest(duration int) (*smartcharging.GetCompositeScheduleConfirmation, error) {
	return conn.cp.GetCompositeScheduleRequest(conn.id, duration)
}

func (conn *Connector) RemoteStartTransactionRequest(idTag string) error {
	return conn.cp.RemoteStartTransactionRequest(conn.id, idTag)
}

func (conn *Connector) SetChargingProfileRequest(profile *types.ChargingProfile) error {
	return conn.cp.SetChargingProfileRequest(conn.id, profile)
}

func (conn *Connector) TriggerMessageRequest(requestedMessage remotetrigger.MessageTrigger) error {
	return conn.cp.TriggerMessageRequest(conn.id, requestedMessage)
}

// RemoteStopTransaction ends the session rather than suspending it for PV control.
func (conn *Connector) RemoteStopTransaction() error {
	tx, err := conn.TransactionID()
	if err != nil {
		return err
	}
	if tx <= 0 {
		return api.ErrNotAvailable
	}
	done := make(chan error, 1)
	err = conn.cp.cs.RemoteStopTransaction(conn.cp.ID(), func(result *core.RemoteStopTransactionConfirmation, err error) {
		if err == nil && (result == nil || result.Status != types.RemoteStartStopStatusAccepted) {
			err = api.ErrNotAvailable
		}
		done <- err
	}, tx)
	return wait(err, done)
}

// ClearChargingProfile scopes removal to a single connector and profile.
func (conn *Connector) ClearChargingProfile(id int) error {
	if id < 0 || conn.id <= 0 {
		return api.ErrNotAvailable
	}
	if !conn.cp.Connected() {
		return api.ErrTimeout
	}
	done := make(chan error, 1)
	err := conn.cp.cs.ClearChargingProfile(conn.cp.ID(), func(result *smartcharging.ClearChargingProfileConfirmation, err error) {
		if err == nil && (result == nil || result.Status != smartcharging.ClearChargingProfileStatusAccepted) {
			err = api.ErrNotAvailable
		}
		done <- err
	}, func(req *smartcharging.ClearChargingProfileRequest) {
		port := conn.id
		req.Id = &id
		req.ConnectorId = &port
	})
	return wait(err, done)
}
