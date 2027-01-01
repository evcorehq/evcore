import createClient, { type Middleware } from 'openapi-fetch';
import type { components, paths } from './contract.ts';
import { session } from './session.svelte.ts';

type Schemas = components['schemas'];
export type Station = Schemas['Station'];
export type Site = Schemas['Site'];
export type SiteFields = Schemas['SiteFields'];
export type Token = Schemas['Token'];
export type TokenFields = Schemas['TokenFields'];
export type Charge = Schemas['Session'];
export type Entry = Schemas['Entry'];
/** A person who can sign in. */
export type Account = Schemas['User'];
export type AccountFields = Schemas['UserFields'];
/** Another program that calls the API. */
export type Program = Schemas['Program'];
export type Role = Schemas['Role'];

/** An answer of the API that is not a success. */
export class ApiError extends Error {
    readonly status: number;

    constructor(status: number, message: string) {
        super(message);
        this.status = status;
    }
}

/** Turns each answer that is not a success into an error. */
const failures: Middleware = {
    async onResponse({ response }) {
        if (response.ok) return;
        // The layout then shows the page to sign in.
        if (response.status === 401) session.expire();
        let message = `EVCore answered ${String(response.status)}.`;
        try {
            message = ((await response.json()) as Schemas['Error']).error;
        } catch {
            // A proxy in front of EVCore can answer without JSON.
        }
        throw new ApiError(response.status, message);
    },
    onError() {
        return new Error('EVCore does not answer.');
    },
};

const client = createClient<paths>({ baseUrl: '/api/v1' });
client.use(failures);

/** The API of the CSMS. Each call throws an error when it fails. */
export const api = client;

/** Returns the data of an answer. The failures were thrown before. */
export function dataOf<T>(answer: { data?: T }): T {
    if (answer.data === undefined) throw new Error('EVCore sent no data.');
    return answer.data;
}

/** Returns the text of an error for the user. */
export function messageOf(error: unknown): string {
    return error instanceof Error ? error.message : String(error);
}

/** Returns every role. */
export async function allRoles(): Promise<Role[]> {
    return dataOf(await api.GET('/roles')).roles;
}

/** Returns every site that the user may see, for a list to choose from. */
export async function allSites(): Promise<Site[]> {
    if (!session.may('sites.read')) return [];
    const sites: Site[] = [];
    let pageToken = '';
    do {
        const page = dataOf(
            await api.GET('/sites', {
                params: { query: { pageSize: 100, pageToken } },
            }),
        );
        sites.push(...page.sites);
        pageToken = page.nextPageToken;
    } while (pageToken);
    return sites;
}
