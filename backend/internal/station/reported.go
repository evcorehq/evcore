package station

import (
	"cmp"

	"github.com/evcorehq/evcore/backend/internal/enumtext"
	data16 "github.com/evcorehq/ocppapi/ocpp16/data"
	"github.com/evcorehq/ocppapi/ocpp16/types"
	data201 "github.com/evcorehq/ocppapi/ocpp201/data"
)

// noEVSE is the EVSE of a connector in OCPP 1.6.
const noEVSE = 0

// add16 adds what a station of OCPP 1.6 reported.
func add16(station *Station, reported *data16.ChargePoint) {
	if boot := reported.GetBootNotification(); boot != nil {
		station.Boot = &Boot{
			Vendor: boot.GetChargePointVendor(),
			Model:  boot.GetChargePointModel(),
			SerialNumber: cmp.Or(
				boot.GetChargePointSerialNumber(),
				boot.GetChargeBoxSerialNumber(),
			),
			Firmware: boot.GetFirmwareVersion(),
		}
	}

	for _, connector := range reported.GetConnectors() {
		notification := connector.GetStatusNotification()
		if notification == nil {
			continue
		}

		station.Connectors = append(station.Connectors, Connector{
			ReportedAt:  connector.GetStatusReceivedAt().AsTime(),
			Status:      statusText(notification.GetStatus()),
			EVSEID:      noEVSE,
			ConnectorID: connector.GetConnectorId(),
		})
	}
}

// add201 adds what a station of OCPP 2.0.1 reported.
func add201(station *Station, reported *data201.ChargingStation) {
	if boot := reported.GetBootNotification(); boot != nil {
		station.Boot = &Boot{
			Vendor:       boot.GetChargingStation().GetVendorName(),
			Model:        boot.GetChargingStation().GetModel(),
			SerialNumber: boot.GetChargingStation().GetSerialNumber(),
			Firmware:     boot.GetChargingStation().GetFirmwareVersion(),
		}
	}

	for _, connector := range reported.GetConnectors() {
		notification := connector.GetStatusNotification()
		station.Connectors = append(station.Connectors, Connector{
			ReportedAt:  connector.GetReceivedAt().AsTime(),
			Status:      enumtext.Of(notification.GetConnectorStatus()),
			EVSEID:      notification.GetEvseId(),
			ConnectorID: notification.GetConnectorId(),
		})
	}
}

// statusText returns the status as OCPP 1.6 writes it (section 7.7).
func statusText(status types.ChargePointStatus) string {
	return map[types.ChargePointStatus]string{
		types.ChargePointStatus_CHARGE_POINT_STATUS_AVAILABLE: "Available",
		types.ChargePointStatus_CHARGE_POINT_STATUS_PREPARING: "Preparing",
		types.ChargePointStatus_CHARGE_POINT_STATUS_CHARGING:  "Charging",
		types.
			ChargePointStatus_CHARGE_POINT_STATUS_SUSPENDED_EVSE: "" +
			"SuspendedEVSE",
		types.
			ChargePointStatus_CHARGE_POINT_STATUS_SUSPENDED_EV: "SuspendedEV",
		types.ChargePointStatus_CHARGE_POINT_STATUS_FINISHING: "Finishing",
		types.ChargePointStatus_CHARGE_POINT_STATUS_RESERVED:  "Reserved",
		types.
			ChargePointStatus_CHARGE_POINT_STATUS_UNAVAILABLE: "Unavailable",
		types.ChargePointStatus_CHARGE_POINT_STATUS_FAULTED: "Faulted",
	}[status]
}
