import { api, dataOf, type Charge, type Station } from './api.ts';

/**
 * An OCPP operation with its payload, in the words of OCPP 2.1. The engine
 * translates it to the version of the station.
 */
export interface Command {
    action: string;
    payload: Record<string, unknown>;
}

/** The connector that a command is for. */
export type Target = Station['connectors'][number];

const isOcpp16 = (protocol: string | null) =>
    protocol?.startsWith('ocpp1.6') ?? false;

/** The kinds of a reset, the gentle one first. */
export function resetTypes(station: Station): [string, string][] {
    return isOcpp16(station.protocol)
        ? [
              ['Soft', 'Soft: end the charges in order, then restart'],
              ['Hard', 'Hard: restart at once'],
          ]
        : [
              ['OnIdle', 'When idle: wait for the end of the charges'],
              ['Immediate', 'Now: end the charges, then restart'],
          ];
}

export function reset(type: string): Command {
    return { action: 'Reset', payload: { type } };
}

/** Has the station ask for a new certificate. */
export function renewCertificate(): Command {
    return {
        action: 'TriggerMessage',
        payload: { requestedMessage: 'SignChargingStationCertificate' },
    };
}

/** The one connector of an EVSE of OCPP 1.6. */
const onlyConnector = 1;

/**
 * The EVSE and its connector. A connector of OCPP 1.6 has no EVSE: OCPP 2.1
 * sees it as an EVSE with one connector.
 */
function placeOf({ evseId, connectorId }: Target) {
    return evseId === null
        ? { evseId: connectorId, connectorId: onlyConnector }
        : { evseId, connectorId };
}

export function unlock(target: Target): Command {
    return { action: 'UnlockConnector', payload: placeOf(target) };
}

export function start(target: Target, token: string): Command {
    // The specification wants a new number for each start.
    const [random = 0] = crypto.getRandomValues(new Uint32Array(1));
    return {
        action: 'RequestStartTransaction',
        payload: {
            evseId: placeOf(target).evseId,
            remoteStartId: random >>> 1,
            // The type of a token that the CSMS sends.
            idToken: { idToken: token, type: 'Central' },
        },
    };
}

export function stop({ transactionId }: Charge): Command {
    return { action: 'RequestStopTransaction', payload: { transactionId } };
}

/** Sends a command, and returns the answer of the station. */
export async function send(
    stationId: string,
    { action, payload }: Command,
): Promise<Record<string, unknown>> {
    return dataOf(
        await api.POST('/stations/{id}/commands/{action}', {
            params: { path: { id: stationId, action } },
            body: payload,
        }),
    );
}
