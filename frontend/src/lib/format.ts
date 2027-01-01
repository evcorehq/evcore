const moments = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});
const energies = new Intl.NumberFormat(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
});

/** What a cell shows for a value that is not known. */
export const unknown = '–';

/** Returns a text, or the sign for a value that is not known. */
export function known(text: string | null): string {
    return text === null || text === '' ? unknown : text;
}

/** Returns a moment in the time zone of the browser. */
export function moment(text: string | null): string {
    return text === null ? unknown : moments.format(new Date(text));
}

/** Returns an energy in kWh. */
export function energy(wattHours: number | null): string {
    return wattHours === null
        ? unknown
        : `${energies.format(wattHours / 1000)} kWh`;
}

/** Returns an OCPP version, such as 2.0.1 for ocpp2.0.1. */
export function version(protocol: string | null): string {
    return protocol?.replace('ocpp', '') ?? unknown;
}

/** Returns the name of a connector. OCPP 1.6 has no EVSE. */
export function connector(evseId: number | null, id: number | null): string {
    if (id === null)
        return evseId === null ? unknown : `EVSE ${String(evseId)}`;
    return evseId === null ? String(id) : `${String(evseId)}-${String(id)}`;
}

/** Returns a moment as an input of the type datetime-local needs it. */
export function toInput(text: string | null): string {
    if (text === null) return '';
    const date = new Date(text);
    const local = date.getTime() - date.getTimezoneOffset() * 60_000;
    return new Date(local).toISOString().slice(0, 16);
}

/** Returns the moment in an input of the type datetime-local. */
export function fromInput(text: string): string | null {
    return text === '' ? null : new Date(text).toISOString();
}

/** What the name of a user or a program looks like, for an input. */
export const namePattern = '[A-Za-z0-9][A-Za-z0-9._@+\\-]*';
