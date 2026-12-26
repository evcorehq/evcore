import { api, dataOf, type Charge, type Station } from './api.ts';

/** An OCPP operation with its payload in the version of the station. */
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
export function renewCertificate(station: Station): Command {
    return isOcpp16(station.protocol)
        ? {
              action: 'ExtendedTriggerMessage',
              payload: { requestedMessage: 'SignChargePointCertificate' },
          }
        : {
              action: 'TriggerMessage',
              payload: { requestedMessage: 'SignChargingStationCertificate' },
          };
}

export function unlock(target: Target): Command {
    const { evseId, connectorId } = target;
    return {
        action: 'UnlockConnector',
        payload: evseId === null ? { connectorId } : { evseId, connectorId },
    };
}

export function start(target: Target, token: string): Command {
    const { evseId, connectorId } = target;
    if (evseId === null) {
        return {
            action: 'RemoteStartTransaction',
            payload: { connectorId, idTag: token },
        };
    }
    // The specification wants a new number for each start.
    const [random = 0] = crypto.getRandomValues(new Uint32Array(1));
    return {
        action: 'RequestStartTransaction',
        payload: {
            evseId,
            remoteStartId: random >>> 1,
            // The type of a token that the CSMS sends.
            idToken: { idToken: token, type: 'Central' },
        },
    };
}

export function stop({ protocol, transactionId }: Charge): Command {
    return isOcpp16(protocol)
        ? {
              action: 'RemoteStopTransaction',
              payload: { transactionId: Number(transactionId) },
          }
        : { action: 'RequestStopTransaction', payload: { transactionId } };
}

/** Sends a command, and returns the payload that the station answers. */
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
