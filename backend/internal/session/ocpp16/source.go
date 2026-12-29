// Package ocpp16 reads the charging sessions of OCPP 1.6 stations from the
// Events API of the engine.
//
// StartTransaction starts a session, MeterValues add readings, and
// StopTransaction ends it. Build a [Source] and give it to
// session.NewFollower.
package ocpp16

import (
	"context"
	"fmt"
	"strconv"

	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/evcorehq/ocppapi/events"
	events16 "github.com/evcorehq/ocppapi/ocpp16/events"
	"github.com/evcorehq/ocppapi/ocpp16/types"
)

// Source is the events of the OCPP 1.6 stations. Build it with [NewSource].
type Source struct {
	client events.EventsServiceClient
}

var _ session.Source = (*Source)(nil)

// NewSource returns a Source that reads from client.
func NewSource(client events.EventsServiceClient) *Source {
	return &Source{client: client}
}

// Protocol returns OCPP 1.6.
func (*Source) Protocol() session.Protocol { return session.OCPP16 }

// Subscribe implements [session.Source]. The engine has one stream for every
// OCPP version. The events of the other versions have no update.
func (s *Source) Subscribe(
	ctx context.Context, after string,
) (session.Stream, error) {
	stream, err := s.client.Subscribe(
		ctx, &events.SubscribeRequest{AfterEventId: after},
	)
	if err != nil {
		return nil, fmt.Errorf("ocpp16: %w", err)
	}

	return func() (session.Event, error) {
		response, err := stream.Recv()
		if err != nil {
			return session.Event{}, fmt.Errorf("ocpp16: %w", err)
		}

		event := response.GetEvent()

		return session.Event{
			Update: updateOf(event), ID: event.GetEventId(),
		}, nil
	}, nil
}

// updateOf returns what event says about a session, or nil.
func updateOf(event *events.Event) *session.Update {
	switch body := event.GetOcpp16().GetBody().(type) {
	case *events16.Event_StartTransaction:
		return start(event.GetStationId(), body.StartTransaction)
	case *events16.Event_MeterValues:
		return meterValues(event.GetStationId(), body.MeterValues)
	case *events16.Event_StopTransaction:
		return stop(event.GetStationId(), body.StopTransaction)
	default:
		return nil
	}
}

func start(
	stationID string, message *events16.StartTransaction,
) *session.Update {
	update := newUpdate(stationID, message.GetTransactionId())
	update.OnlyExisting = false
	update.ConnectorID = message.GetConnectorId()
	update.Token = message.GetIdTag()
	update.StartedAt = message.GetTimestamp().AsTime()
	update.AddReading(session.Reading{
		At: update.StartedAt, WattHours: int64(message.GetMeterStart()),
	})

	return update
}

func meterValues(
	stationID string, message *events16.MeterValues,
) *session.Update {
	if message.TransactionId == nil {
		return nil
	}

	update := newUpdate(stationID, message.GetTransactionId())

	for _, value := range message.GetMeterValue() {
		for _, sample := range value.GetSampledValue() {
			if energy, ok := wattHours(sample); ok {
				update.AddReading(session.Reading{
					At: value.GetTimestamp().AsTime(), WattHours: energy,
				})
			}
		}
	}

	// The start has the first reading: meterStart.
	update.First = nil

	return update
}

func stop(stationID string, message *events16.StopTransaction) *session.Update {
	update := newUpdate(stationID, message.GetTransactionId())
	update.EndedAt = message.GetTimestamp().AsTime()
	update.StopReason = reasonText(message.GetReason())
	update.Last = &session.Reading{
		At: update.EndedAt, WattHours: int64(message.GetMeterStop()),
	}

	return update
}

func newUpdate(stationID string, transactionID int32) *session.Update {
	update := new(session.Update)
	update.Protocol = session.OCPP16
	update.StationID = stationID
	update.TransactionID = strconv.Itoa(int(transactionID))
	update.OnlyExisting = true

	return update
}

// The exponents of the units Wh and kWh.
const (
	noPrefix = 0
	kilo     = 3
)

// noEnergy stands beside false.
const noEnergy = 0

// wattHours returns the energy that the vehicle took, or false for a sample
// of something else. The spec has a default for each field (section 7.43).
func wattHours(sample *types.SampledValue) (int64, bool) {
	isRegister := sample.GetMeasurand() ==
		types.Measurand_MEASURAND_ENERGY_ACTIVE_IMPORT_REGISTER ||
		sample.GetMeasurand() == types.Measurand_MEASURAND_UNSPECIFIED
	isOutlet := sample.GetLocation() == types.Location_LOCATION_OUTLET ||
		sample.GetLocation() == types.Location_LOCATION_UNSPECIFIED
	isTotal := sample.GetPhase() == types.Phase_PHASE_UNSPECIFIED
	isSigned := sample.GetFormat() ==
		types.ValueFormat_VALUE_FORMAT_SIGNED_DATA

	if !isRegister || !isOutlet || !isTotal || isSigned {
		return noEnergy, false
	}

	//nolint:exhaustive // the other units are no energy
	switch sample.GetUnit() {
	case types.UnitOfMeasure_UNIT_OF_MEASURE_UNSPECIFIED,
		types.UnitOfMeasure_UNIT_OF_MEASURE_WH:
		return session.WattHours(sample.GetValue(), noPrefix)
	case types.UnitOfMeasure_UNIT_OF_MEASURE_KWH:
		return session.WattHours(sample.GetValue(), kilo)
	default:
		return noEnergy, false
	}
}

// reasonText returns the reason as the spec writes it (section 7.36). A
// station may leave out only the reason Local (section 6.49).
func reasonText(reason types.Reason) string {
	text, found := map[types.Reason]string{
		types.Reason_REASON_UNSPECIFIED:     "Local",
		types.Reason_REASON_DE_AUTHORIZED:   "DeAuthorized",
		types.Reason_REASON_EMERGENCY_STOP:  "EmergencyStop",
		types.Reason_REASON_EV_DISCONNECTED: "EVDisconnected",
		types.Reason_REASON_HARD_RESET:      "HardReset",
		types.Reason_REASON_LOCAL:           "Local",
		types.Reason_REASON_POWER_LOSS:      "PowerLoss",
		types.Reason_REASON_REBOOT:          "Reboot",
		types.Reason_REASON_REMOTE:          "Remote",
		types.Reason_REASON_SOFT_RESET:      "SoftReset",
		types.Reason_REASON_UNLOCK_COMMAND:  "UnlockCommand",
	}[reason]
	if !found {
		return "Other"
	}

	return text
}
