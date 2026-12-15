// SPDX-License-Identifier: MIT

package charger

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/api/implement"
	"github.com/evcc-io/evcc/charger/ocpp"
	"github.com/evcc-io/evcc/core/loadpoint"
	"github.com/evcc-io/evcc/util"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/core"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/types"
)

func init() { registry.AddCtx("ocpp", NewOCPPFromConfig) }

type ocppOptions struct {
	StationID, IDTag, MeterValues, ChargingProfile                                         string
	Connector                                                                              int
	MeterInterval, ConnectTimeout, Timeout                                                 time.Duration
	ForcePowerCtrl, StackLevelZero, ProfileKindRelative, RemoteStart, NoChangeAvailability bool
}

func NewOCPPFromConfig(ctx context.Context, other map[string]any) (api.Charger, error) {
	opt := ocppOptions{Connector: 1, ChargingProfile: "TxDefaultProfile", MeterInterval: 10 * time.Second, ConnectTimeout: 5 * time.Minute, Timeout: 30 * time.Second}
	if err := util.DecodeOther(other, &opt); err != nil {
		return nil, err
	}
	return opt.open(ctx)
}

// NewOCPP keeps the positional constructor for existing Go callers.
func NewOCPP(ctx context.Context, station string, port int, token, samples string, interval time.Duration, watts, zero, relative, start, skipAvailability bool, deadline time.Duration) (*OCPP, error) {
	opt := ocppOptions{
		StationID: station, Connector: port, IDTag: token,
		MeterValues: samples, MeterInterval: interval,
		ForcePowerCtrl: watts, StackLevelZero: zero, ProfileKindRelative: relative,
		RemoteStart: start, NoChangeAvailability: skipAvailability,
		ConnectTimeout: deadline, Timeout: 30 * time.Second, ChargingProfile: "TxDefaultProfile",
	}
	return opt.open(ctx)
}

func (opt ocppOptions) open(ctx context.Context) (*OCPP, error) {
	switch opt.ChargingProfile {
	case "TxProfile":
		if opt.Connector < 1 {
			return nil, errors.New("TxProfile requires a positive connector")
		}
	case "TxDefaultProfile":
	default:
		return nil, errors.New("invalid charging profile")
	}
	if opt.Connector < 0 || opt.ConnectTimeout <= 0 || opt.MeterInterval < 0 || opt.Timeout < 0 || len(opt.IDTag) > 20 {
		return nil, errors.New("invalid OCPP connector, timeout, interval or idTag")
	}
	server, err := ocpp.Instance()
	if err != nil {
		return nil, err
	}
	log := util.NewLogger("ocpp")
	configure := func(ctx context.Context, p *ocpp.CP) error {
		return p.Setup(ctx, opt.MeterValues, opt.MeterInterval, opt.ForcePowerCtrl, opt.NoChangeAvailability)
	}
	station, err := server.RegisterChargepoint(opt.StationID, func() *ocpp.CP { return ocpp.NewChargePoint(log, server, opt.StationID) }, func(p *ocpp.CP) error {
		log.INFO.Printf("waiting for OCPP station %q to register (timeout %s)", p.ID(), opt.ConnectTimeout)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(opt.ConnectTimeout):
			return fmt.Errorf("waiting for OCPP station %q to register after %s: %w", p.ID(), opt.ConnectTimeout, api.ErrTimeout)
		case <-p.HasConnected():
			if err := configure(ctx, p); err != nil {
				return fmt.Errorf("configure OCPP station %q: %w", p.ID(), err)
			}
			return nil
		}
	})
	if err != nil {
		return nil, err
	}
	var remote string
	if opt.RemoteStart {
		remote = station.RemoteStartIDTag(opt.IDTag)
	}
	life, cancel := context.WithCancel(ctx)
	port, err := ocpp.NewConnector(life, log, opt.Connector, station, remote, opt.MeterInterval)
	if err == nil {
		err = port.InitializedContext(life)
	}
	if err != nil {
		cancel()
		return nil, err
	}
	station.MonitorReboot(life, func() error { return configure(life, station) })
	c := &OCPP{
		Caps: implement.New(), cp: station, conn: port,
		txProfile:           opt.ChargingProfile == "TxProfile",
		profileKindRelative: opt.ProfileKindRelative, stackLevelZero: opt.StackLevelZero,
		log: log, ctx: life, close: cancel,
	}
	if station.HasMeasurement(types.MeasurandPowerActiveImport) || station.HasMeasurement(types.MeasurandCurrentImport) {
		implement.Has(c, implement.Meter(port.CurrentPower))
	}
	if station.HasMeasurement(types.MeasurandEnergyActiveImportRegister) {
		implement.Has(c, implement.MeterEnergy(port.TotalEnergy))
	}
	if station.HasMeasurement(types.MeasurandCurrentImport) {
		implement.Has(c, implement.PhaseCurrents(port.Currents))
	}
	if station.HasMeasurement(types.MeasurandVoltage) {
		implement.Has(c, implement.PhaseVoltages(port.Voltages))
	}
	if station.HasMeasurement(types.MeasurandSoC) {
		implement.Has(c, implement.Battery(port.Soc))
	}
	if station.ProfileSettings().Switchable {
		implement.Has(c, implement.PhaseSwitcher(c.selectPhases))
	}
	if opt.Timeout > 0 && station.ProfileSettings().Trigger {
		go port.WatchDog(life, opt.Timeout)
	}
	return c, nil
}

// OCPP serializes writes per connector. Only an accepted profile advances applied.
type OCPP struct {
	implement.Caps
	cp                                             *ocpp.CP
	conn                                           *ocpp.Connector
	ctx                                            context.Context
	close                                          context.CancelFunc
	log                                            *util.Logger
	txProfile, profileKindRelative, stackLevelZero bool
	mu                                             sync.Mutex
	lp                                             loadpoint.API
	phases                                         int
	resume, applied                                float64
	generation, transaction                        int
	sent                                           bool
}

// Close cancels polling and releases the connector registration.
func (c *OCPP) Close() error {
	c.close()
	return nil
}

func (c *OCPP) Connector() *ocpp.Connector { return c.conn }

func (c *OCPP) LoadpointControl(lp loadpoint.API) {
	c.mu.Lock()
	c.lp = lp
	c.mu.Unlock()
	c.conn.OnStatusChange(lp.RequestUpdate)
}

func (c *OCPP) Identify() ([]string, error) {
	if !c.cp.Connected() {
		return nil, api.ErrTimeout
	}
	if tag := c.conn.IdTag(); tag != "" {
		return []string{tag}, nil
	}
	return nil, nil
}

func (c *OCPP) Diagnose() {
	c.log.INFO.Printf("connector %d connected=%t", c.conn.ID(), c.cp.Connected())
}

func (c *OCPP) StatusReason() (api.Reason, error) {
	s, err := c.conn.Status()
	if err != nil {
		return api.ReasonUnknown, err
	}
	if c.conn.NeedsAuthentication() {
		return api.ReasonWaitingForAuthorization, nil
	}
	if s == core.ChargePointStatusFinishing {
		return api.ReasonDisconnectRequired, nil
	}
	return api.ReasonUnknown, nil
}

func (c *OCPP) Status() (api.ChargeStatus, error) {
	s, err := c.conn.Status()
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	tx, err := c.conn.TransactionID()
	if err != nil {
		return "", err
	}
	if (c.sent && c.generation != c.conn.BootCount()) || (c.txProfile && tx != c.transaction) {
		if err := c.write(c.applied); err != nil {
			c.log.WARN.Println("profile restore pending")
		}
	}
	switch s {
	case core.ChargePointStatusAvailable, core.ChargePointStatusUnavailable, core.ChargePointStatusReserved:
		return api.StatusA, nil
	case core.ChargePointStatusCharging:
		return api.StatusC, nil
	case core.ChargePointStatusPreparing, core.ChargePointStatusSuspendedEV, core.ChargePointStatusSuspendedEVSE, core.ChargePointStatusFinishing:
		return api.StatusB, nil
	default:
		return "", api.ErrNotAvailable
	}
}

func (c *OCPP) Enabled() (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	status, err := c.conn.Status()
	if err != nil {
		return false, err
	}
	if status == core.ChargePointStatusUnavailable || c.conn.Faulted() {
		return false, nil
	}
	if c.sent {
		return c.applied > 0, nil
	}
	return status == core.ChargePointStatusCharging || status == core.ChargePointStatusSuspendedEV, nil
}

func (c *OCPP) Enable(on bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !on {
		return c.write(0)
	}
	if c.conn.Faulted() {
		return api.ErrNotAvailable
	}
	if c.resume == 0 {
		return c.write(6)
	}
	return c.write(c.resume)
}

func (c *OCPP) GetMaxCurrent() (float64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.cp.Connected() {
		return 0, api.ErrTimeout
	}
	if !c.conn.Idle() {
		if v, err := c.conn.GetMaxCurrent(); err == nil {
			return v, nil
		}
	}
	if c.sent {
		return c.applied, nil
	}
	return c.conn.GetMaxCurrent()
}

func (c *OCPP) MaxCurrent(amps int64) error { return c.MaxCurrentMillis(float64(amps)) }

func (c *OCPP) MaxCurrentMillis(amps float64) error {
	if amps < 0 || math.IsNaN(amps) || math.IsInf(amps, 0) || amps > math.MaxInt32 {
		return errors.New("invalid OCPP current")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.write(math.Floor(amps*10) / 10)
}

func (c *OCPP) selectPhases(n int) error {
	if n != 1 && n != 3 {
		return errors.New("expected one or three phases")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	previous := c.phases
	c.phases = n
	if err := c.write(c.applied); err != nil {
		c.phases = previous
		return err
	}
	return nil
}

// write requires mu. A transaction profile cannot safely target an unknown session.
func (c *OCPP) write(amps float64) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	tx, err := c.conn.TransactionID()
	if err != nil {
		return err
	}
	if c.txProfile && tx == 0 && c.transaction == 0 {
		s, err := c.conn.Status()
		if err != nil {
			return err
		}
		switch s {
		case core.ChargePointStatusCharging, core.ChargePointStatusSuspendedEV, core.ChargePointStatusSuspendedEVSE:
			return api.ErrNotAvailable
		}
	}
	if amps > 0 && c.conn.Faulted() {
		return api.ErrNotAvailable
	}
	boot := c.conn.BootCount()
	if err := c.conn.SetChargingProfileRequest(c.createChargingProfile(amps, tx)); err != nil {
		return fmt.Errorf("OCPP profile: %w", err)
	}
	c.sent, c.applied, c.generation, c.transaction = true, amps, boot, tx
	if amps > 0 {
		c.resume = amps
	}
	return nil
}

func (c *OCPP) createChargingProfile(amps float64, tx int) *types.ChargingProfile {
	cfg := c.cp.ProfileSettings()
	period := types.ChargingSchedulePeriod{Limit: amps}
	if c.phases != 0 {
		n := c.phases
		period.NumberPhases = &n
	}
	if cfg.Unit == types.ChargingRateUnitWatts {
		n := c.phases
		if n == 0 && c.lp != nil {
			n = c.lp.ActivePhases()
		}
		if n < 1 || n > 3 {
			n = 3
		}
		period.Limit = math.Floor(amps * 230 * float64(n))
	}
	schedule := types.NewChargingSchedule(cfg.Unit, period)
	p := &types.ChargingProfile{ChargingProfileId: cfg.ID, StackLevel: cfg.Stack, ChargingSchedule: schedule, ChargingProfilePurpose: types.ChargingProfilePurposeTxDefaultProfile, ChargingProfileKind: types.ChargingProfileKindAbsolute}
	if c.stackLevelZero {
		p.StackLevel = 0
	}
	if c.profileKindRelative {
		p.ChargingProfileKind = types.ChargingProfileKindRelative
	} else {
		schedule.StartSchedule = types.NewDateTime(time.Now().UTC().Truncate(time.Second))
	}
	if c.txProfile && tx > 0 {
		p.TransactionId = tx
		p.ChargingProfilePurpose = types.ChargingProfilePurposeTxProfile
	}
	return p
}
