/**
 * Takes the pictures of the website in ../website: each screen in light and
 * dark, with sample data, and the picture of a shared link.
 */
import { chromium } from '@playwright/test';
import { preview } from 'vite';
import { everywhere, FakeCsms, roles, usersUrl } from './fake.ts';

const website = new URL('../../website/', import.meta.url);
/** The same folder as a path, also when its name has spaces. */
const folder = decodeURIComponent(website.pathname);

const sites = [
    { id: 1, name: 'North car park', city: 'Madrid' },
    { id: 2, name: 'Harbour depot', city: 'Vigo' },
];

/** A station with one EVSE, or one connector in OCPP 1.6, for each status. */
function station(
    stationId: string,
    siteId: number,
    protocol: 'ocpp1.6' | 'ocpp2.0.1',
    securityProfile: number,
    statuses: string[],
    connected = true,
) {
    const old = protocol === 'ocpp1.6';
    const places = statuses.map((status, index) => ({
        evseId: old ? null : index + 1,
        connectorId: old ? index + 1 : 1,
        status,
        reportedAt: '2027-01-01T09:12:00Z',
    }));
    return {
        stationId,
        siteId,
        protocol,
        connected,
        securityProfile,
        certificateSubject:
            securityProfile === 3
                ? { serialNumber: `SN-${stationId}`, organization: 'Example' }
                : null,
        certificateExpiresAt:
            securityProfile === 3 ? '2027-11-20T08:00:00Z' : null,
        boot: {
            vendor: 'Example',
            model: 'AC 22',
            serialNumber: `SN-${stationId}`,
            firmware: '1.4.2',
        },
        connectors: places,
    };
}

const depot = station('DEPOT-01', 2, 'ocpp2.0.1', 3, ['Occupied', 'Available']);

const stations = [
    depot,
    station('DEPOT-02', 2, 'ocpp2.0.1', 3, ['Available', 'Available']),
    station('DEPOT-03', 2, 'ocpp2.0.1', 2, ['Occupied', 'Occupied']),
    station('PARK-01', 1, 'ocpp1.6', 1, ['Charging', 'Available']),
    station('PARK-02', 1, 'ocpp1.6', 1, ['Available', 'Available']),
    station('PARK-03', 1, 'ocpp1.6', 1, ['Available'], false),
];

function charge(
    id: number,
    startedAt: string,
    endedAt: string | null,
    energyWh: number,
    token: string,
) {
    return {
        id,
        protocol: 'ocpp2.0.1',
        stationId: 'DEPOT-01',
        siteId: 2,
        transactionId: `t-${String(id)}`,
        evseId: 1,
        connectorId: 1,
        token,
        startedAt: `2027-01-01T${startedAt}:00Z`,
        endedAt: endedAt === null ? null : `2027-01-01T${endedAt}:00Z`,
        stopReason: endedAt === null ? null : 'EVDisconnected',
        energyWh,
    };
}

const charges = [
    charge(31, '09:12', null, 6420, 'VAN-07'),
    charge(28, '05:40', '08:05', 21870, 'VAN-02'),
    charge(25, '01:15', '04:50', 33140, 'VAN-11'),
];

const listedRoles = [
    {
        name: 'admin',
        description: 'Everything, also the roles',
        permissions: roles.admin,
        everySite: true,
        sites: [],
        builtIn: true,
    },
    {
        name: 'operator',
        description: 'Runs the stations, the sites and the tokens',
        permissions: roles.operator,
        everySite: true,
        sites: [],
        builtIn: true,
    },
    {
        name: 'harbour-night',
        description: 'The night shift at the harbour',
        permissions: ['stations.read', 'charging.control', 'sessions.read'],
        everySite: false,
        sites: [2],
        builtIn: false,
    },
];

const screens = [
    { name: 'stations', path: '/', height: 500 },
    { name: 'station', path: '/station?id=DEPOT-01', height: 830 },
    { name: 'roles', path: '/roles', height: 740 },
];

const server = await preview({ preview: { host: '127.0.0.1', port: 4174 } });
const browser = await chromium.launch();
try {
    for (const colorScheme of ['light', 'dark'] as const) {
        const context = await browser.newContext({
            baseURL: 'http://127.0.0.1:4174',
            deviceScaleFactor: 2,
            locale: 'en-GB',
            timezoneId: 'Europe/Madrid',
            colorScheme,
        });
        for (const screen of screens) {
            const page = await context.newPage();
            await page.setViewportSize({ width: 1120, height: screen.height });
            const csms = new FakeCsms(page);
            csms.on('GET /stations', { stations, nextPageToken: '' });
            csms.on('GET /stations/DEPOT-01', depot);
            csms.on('GET /sites', { sites, nextPageToken: '' });
            csms.on('GET /sessions', { sessions: charges, nextPageToken: '' });
            csms.on('GET /roles', { roles: listedRoles });
            await csms.open(screen.path, {
                name: 'admin',
                grants: [everywhere(roles.admin)],
                usersUrl,
            });
            await page.getByRole('table').first().waitFor();
            await page.screenshot({
                path: `${folder}screens/${screen.name}-${colorScheme}.png`,
            });
            await page.close();
        }
        await context.close();
    }

    const page = await browser.newPage({
        viewport: { width: 1200, height: 630 },
        colorScheme: 'light',
    });
    await page.goto(`${website.href}index.html`);
    await page.screenshot({ path: `${folder}preview.png` });
} finally {
    await browser.close();
    await server.close();
}
