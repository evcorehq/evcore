// Package ocpp201 reads the charging sessions of OCPP 2.0.1 stations from the
// Events API of the engine.
//
// Each TransactionEvent starts, updates or ends a session. Build a [Source]
// and give it to session.NewFollower.
package ocpp201

import (
	"cmp"
	"context"
	"fmt"

	"github.com/evcorehq/evcore/backend/internal/enumtext"
	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/evcorehq/ocppapi/events"
	"github.com/evcorehq/ocppapi/ocpp201/messages"
	"github.com/evcorehq/ocppapi/ocpp201/types"
)

// Source is the events of the OCPP 2.0.1 stations. Build it with [NewSource].
type Source struct {
	client events.EventsServiceClient
}

var _ session.Source = (*Source)(nil)

// NewSource returns a Source that reads from client.
func NewSource(client events.EventsServiceClient) *Source {
	return &Source{client: client}
}

// Protocol returns OCPP 2.0.1.
func (*Source) Protocol() session.Protocol { return session.OCPP201 }

// Subscribe implements [session.Source]. The engine has one stream for every
// OCPP version. The events of the other versions have no update.
func (s *Source) Subscribe(
	ctx context.Context, after string,
) (session.Stream, error) {
	stream, err := s.client.Subscribe(
		ctx, &events.SubscribeRequest{AfterEventId: after},
	)
	if err != nil {
		return nil, fmt.Errorf("ocpp201: %w", err)
	}

	return func() (session.Event, error) {
		response, err := stream.Recv()
		if err != nil {
			return session.Event{}, fmt.Errorf("ocpp201: %w", err)
		}

		event := response.GetEvent()

		return session.Event{
			Update: updateOf(
				event.GetStationId(),
				event.GetOcpp201().GetTransactionEvent().GetRequest(),
			),
			ID: event.GetEventId(),
		}, nil
	}, nil
}

// updateOf returns what a transaction event says about its session, or nil
// for no transaction event.
func updateOf(
	stationID string, message *messages.TransactionEventRequest,
) *session.Update {
	if message == nil {
		return nil
	}

	const (
		started = types.
			TransactionEventEnumType_TRANSACTION_EVENT_ENUM_TYPE_STARTED
		ended = types.
			TransactionEventEnumType_TRANSACTION_EVENT_ENUM_TYPE_ENDED
		stopAuthorized = types.
				TriggerReasonEnumType_TRIGGER_REASON_ENUM_TYPE_STOP_AUTHORIZED
	)

	update := new(session.Update)
	update.Protocol = session.OCPP201
	update.StationID = stationID
	update.TransactionID = message.GetTransactionInfo().GetTransactionId()
	update.EVSEID = message.GetEvse().GetId()
	update.ConnectorID = message.GetEvse().GetConnectorId()

	// The token that stops a charge can be another one of the same group.
	if message.GetTriggerReason() != stopAuthorized {
		update.Token = message.GetIdToken().GetIdToken()
	}

	addReadings(update, message.GetMeterValue())

	//nolint:exhaustive // the others are between the start and the end
	switch message.GetEventType() {
	case started:
		update.StartedAt = message.GetTimestamp().AsTime()
	case ended:
		update.EndedAt = message.GetTimestamp().AsTime()
		update.StopReason = reasonText(
			message.GetTransactionInfo().GetStoppedReason(),
		)
	default:
	}

	return update
}

func addReadings(update *session.Update, values []*types.MeterValueType) {
	for _, value := range values {
		for _, sample := range value.GetSampledValue() {
			if energy, ok := wattHours(sample); ok {
				update.AddReading(session.Reading{
					At: value.GetTimestamp().AsTime(), WattHours: energy,
				})
			}
		}
	}
}

// kilo is the exponent of the unit kWh.
const kilo = 3

// noEnergy stands beside false.
const noEnergy = 0

// energyRegister is the measurand of the energy that a vehicle took.
const energyRegister = types.
	MeasurandEnumType_MEASURAND_ENUM_TYPE_ENERGY_ACTIVE_IMPORT_REGISTER

// wattHours returns the energy that the vehicle took, or false for a sample
// of something else. The spec has a default for each field (SampledValueType
// and UnitOfMeasureType).
func wattHours(sample *types.SampledValueType) (int64, bool) {
	const (
		anyMeasurand = types.MeasurandEnumType_MEASURAND_ENUM_TYPE_UNSPECIFIED
		outlet       = types.LocationEnumType_LOCATION_ENUM_TYPE_OUTLET
		anyLocation  = types.LocationEnumType_LOCATION_ENUM_TYPE_UNSPECIFIED
		allPhases    = types.PhaseEnumType_PHASE_ENUM_TYPE_UNSPECIFIED
	)

	measurand, location := sample.GetMeasurand(), sample.GetLocation()
	if (measurand != energyRegister && measurand != anyMeasurand) ||
		(location != outlet && location != anyLocation) ||
		sample.GetPhase() != allPhases {
		return noEnergy, false
	}

	exponent := int(sample.GetUnitOfMeasure().GetMultiplier())

	switch sample.GetUnitOfMeasure().GetUnit() {
	case "", "Wh":
		return session.WattHours(sample.GetValue(), exponent)
	case "kWh":
		return session.WattHours(sample.GetValue(), exponent+kilo)
	default:
		return noEnergy, false
	}
}

// reasonText returns the reason as the spec writes it. A station may leave
// out only the reason Local (TransactionType).
func reasonText(reason types.ReasonEnumType) string {
	if reason == types.ReasonEnumType_REASON_ENUM_TYPE_UNSPECIFIED {
		return "Local"
	}

	return cmp.Or(enumtext.Of(reason), "Other")
}
