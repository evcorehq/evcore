import type { Page, Route } from '@playwright/test';
import { permissions } from '../src/lib/permissions.ts';
import type { Grant, Permission, User } from '../src/lib/session.svelte.ts';

interface Call {
    method: string;
    path: string;
    query: string;
    body: unknown;
}

const station = {
    stationId: 'CP001',
    siteId: 1,
    protocol: 'ocpp1.6',
    connected: true,
    securityProfile: 1,
    certificateSubject: null,
    certificateExpiresAt: null,
    boot: { vendor: 'Acme', model: 'One', serialNumber: 'S1', firmware: null },
    connectors: [
        { evseId: null, connectorId: 0, status: 'Available' },
        { evseId: null, connectorId: 1, status: 'Charging' },
        { evseId: null, connectorId: 2, status: 'Available' },
    ].map((item) => ({ ...item, reportedAt: '2026-05-04T10:00:00Z' })),
};

const newStation = {
    stationId: 'CS014',
    siteId: null,
    protocol: 'ocpp2.0.1',
    connected: false,
    securityProfile: 3,
    certificateSubject: { serialNumber: 'S14', organization: 'Acme' },
    certificateExpiresAt: '2027-05-04T10:00:00Z',
    boot: null,
    connectors: [
        {
            evseId: 1,
            connectorId: 2,
            status: 'Available',
            reportedAt: '2026-05-04T10:00:00Z',
        },
    ],
};

const site = {
    id: 1,
    name: 'North lot',
    address: 'Main Street 1',
    postalCode: '28001',
    city: 'Madrid',
    country: 'ESP',
    latitude: 40.4,
    longitude: -3.7,
    timeZone: 'Europe/Madrid',
};

const tokens = [
    {
        id: 'CARD-A',
        groupId: 'fleet',
        holder: 'Ana',
        blocked: false,
        expiresAt: '2030-01-02T03:04:56Z',
        status: 'Accepted',
    },
    {
        id: 'CARD/B',
        groupId: '',
        holder: '',
        blocked: true,
        expiresAt: null,
        status: 'Blocked',
    },
];

const openCharge = {
    id: 7,
    protocol: 'ocpp1.6',
    stationId: 'CP001',
    siteId: 1,
    transactionId: '42',
    evseId: null,
    connectorId: 1,
    token: 'CARD-A',
    startedAt: '2026-05-04T10:00:00Z',
    endedAt: null,
    stopReason: null,
    energyWh: 1500,
};

const entry = {
    id: 3,
    at: '2026-05-04T10:00:00Z',
    user: { subject: 'u1', name: 'ana' },
    operation: 'sendCommand',
    target: '/api/v1/stations/CP%20001/commands/Reset',
    status: 502,
};

const users = [
    {
        id: 'u1',
        name: 'ana',
        email: 'ana@example.org',
        firstName: 'Ana',
        lastName: 'Ruiz',
        enabled: true,
        roles: ['admin'],
        createdAt: '2026-05-04T10:00:00Z',
        keycloakAdmin: false,
    },
    {
        id: 'u2',
        name: 'ben',
        email: '',
        firstName: '',
        lastName: '',
        enabled: false,
        roles: ['night-shift'],
        createdAt: '2026-05-04T10:00:00Z',
        keycloakAdmin: false,
    },
];

const programs = [
    {
        id: 'p1',
        name: 'billing',
        roles: ['viewer'],
        createdAt: '2026-05-04T10:00:00Z',
        expiresAt: null,
    },
];

const reads: Permission[] = [
    'stations.read',
    'sites.read',
    'tokens.read',
    'sessions.read',
    'audit.read',
];

const operates: Permission[] = [
    ...reads,
    'stations.write',
    'stations.secure',
    'stations.command',
    'charging.control',
    'sites.write',
    'tokens.write',
];

/** What each role of the tests allows. */
export const roles = {
    viewer: reads,
    operator: operates,
    admin: permissions,
    manager: ['users.read', 'users.write', 'roles.write'],
    nobody: [],
} satisfies Record<string, Permission[]>;

/** Returns what a role for every site allows. */
export function everywhere(allowed: Permission[]): Grant {
    return { permissions: allowed, everySite: true, sites: [] };
}

const listed = [
    {
        name: 'admin',
        description: 'Everything',
        permissions,
        everySite: true,
        sites: [],
        builtIn: true,
    },
    {
        name: 'viewer',
        description: 'Sees',
        permissions: reads,
        everySite: true,
        sites: [],
        builtIn: true,
    },
    {
        name: 'night-shift',
        description: 'Night',
        permissions: ['stations.read', 'charging.control'],
        everySite: true,
        sites: [],
        builtIn: false,
    },
];

const answers: Record<string, unknown> = {
    'GET /stations': { stations: [station, newStation], nextPageToken: '' },
    'POST /stations': {
        station: { ...newStation, stationId: 'CP/ñ?' },
        authorizationKey: 'the-only-password',
    },
    'GET /stations/CP001': station,
    'GET /stations/CS014': newStation,
    'PUT /stations/CP001/security': {
        station: { ...station, securityProfile: 2 },
        authorizationKey: 'the-only-password',
    },
    'PUT /stations/CP001/site': { ...station, siteId: null },
    'GET /sites': {
        sites: [site, { ...site, id: 2, name: 'South lot' }],
        nextPageToken: '',
    },
    'POST /sites': site,
    'GET /tokens': { tokens, nextPageToken: '' },
    'GET /tokens/CARD-A': tokens[0],
    'GET /sessions': { sessions: [openCharge], nextPageToken: '' },
    'GET /users': { users, nextPageToken: '' },
    'POST /users': { user: users[1], password: 'the-first-password' },
    'POST /users/u2/password': { password: 'the-new-password' },
    'GET /programs': { programs, nextPageToken: '' },
    'POST /programs': { program: programs[0], token: 'evcore_TOKEN' },
    'GET /roles': { roles: listed },
    'GET /audit': { entries: [entry], nextPageToken: '' },
};

/** The answers of a CSMS, because none runs in these tests. */
export class FakeCsms {
    /** Who is signed in. */
    user: User | null = null;
    /** Every call to the API, in order. */
    readonly calls: Call[] = [];
    /** The errors on the console of the browser. */
    readonly errors: string[] = [];
    readonly #page: Page;
    readonly #special = new Map<string, (route: Route) => Promise<void>>();

    constructor(page: Page) {
        this.#page = page;
        // The content security policy blocks a script or a style that it does
        // not know, and the browser reports that on the console.
        page.on('console', (message) => {
            if (message.type() === 'error') this.errors.push(message.text());
        });
        page.on('pageerror', (error) => this.errors.push(error.message));
    }

    /** Opens a page for a user. */
    async open(
        path: string,
        user: User | null,
        { managesUsers = true, status = 200 } = {},
    ): Promise<void> {
        this.user = user;
        await this.#page.route('/api/me', (route) =>
            route.fulfill({ status, json: { user: this.user, managesUsers } }),
        );
        await this.#page.route('/api/v1/**', (route) => this.#answer(route));
        await this.#page.goto(path, { waitUntil: 'networkidle' });
    }

    openAs(role: keyof typeof roles, path: string): Promise<void> {
        return this.open(path, {
            name: 'ana',
            grants: [everywhere(roles[role])],
        });
    }

    /** Gives another answer to a call, such as "GET /tokens". */
    on(call: string, json: unknown, status = 200): void {
        this.#special.set(call, (route) => route.fulfill({ status, json }));
    }

    /** Returns the calls that change something. */
    changes(): Call[] {
        return this.calls.filter(({ method }) => method !== 'GET');
    }

    async #answer(route: Route): Promise<void> {
        const request = route.request();
        const url = new URL(request.url());
        const path = url.pathname.replace('/api/v1', '');
        const method = request.method();
        const body: unknown = request.postDataJSON();
        this.calls.push({ method, path, query: url.search, body });

        const call = `${method} ${path}`;
        const special = this.#special.get(call);
        if (special) return special(route);
        if (path.includes('/commands/')) {
            return route.fulfill({ json: { status: 'Accepted' } });
        }
        if (method === 'DELETE') return route.fulfill({ status: 204 });
        if (method === 'PUT' && !(call in answers)) {
            return route.fulfill({ json: {} });
        }
        return call in answers
            ? route.fulfill({ json: answers[call] })
            : route.fulfill({ status: 404, json: { error: 'Not found' } });
    }
}
