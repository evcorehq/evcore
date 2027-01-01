import { expect, test } from '@playwright/test';
import { FakeCsms } from './fake.ts';

const screens = [
    { path: '/', heading: 'Stations' },
    { path: '/station?id=CP001', heading: 'CP001' },
    { path: '/sessions', heading: 'Sessions' },
    { path: '/tokens', heading: 'Tokens' },
    { path: '/sites', heading: 'Sites' },
    { path: '/audit', heading: 'Audit log' },
];

const roles = { path: '/roles', heading: 'Roles' };

/** The buttons that a viewer may use. */
const harmless = ['Sign out', 'Filter'];

for (const { path, heading } of screens) {
    test(`${heading}: a viewer reads, and changes nothing`, async ({
        page,
    }) => {
        const csms = new FakeCsms(page);
        await csms.openAs('viewer', path);

        await expect(page.getByRole('heading', { level: 1 })).toHaveText(
            heading,
        );
        await expect(page).toHaveTitle(`${heading} – EVCore`);
        await expect(page.getByRole('table').first()).toBeVisible();
        for (const text of await page.getByRole('button').allTextContents()) {
            expect(harmless).toContain(text.trim());
        }
        expect(csms.errors).toEqual([]);
    });
}

for (const { path, heading } of [...screens, roles]) {
    test(`${heading}: fits a narrow window`, async ({ page }) => {
        await page.setViewportSize({ width: 320, height: 640 });
        await new FakeCsms(page).openAs('admin', path);

        await expect(page.getByRole('table').first()).toBeVisible();
        const spare = await page.evaluate(
            () => innerWidth - document.documentElement.scrollWidth,
        );
        expect(spare).toBeGreaterThanOrEqual(0);
    });
}

test('the list of stations shows their state', async ({ page }) => {
    await new FakeCsms(page).openAs('viewer', '/');

    await expect(page.getByRole('row', { name: /CP001/ })).toContainText(
        /North lot\s+1\.6\s+Online\s+1 Charging, 1 Available/,
    );
    await expect(page.getByRole('row', { name: /CS014/ })).toContainText(
        /2\.0\.1\s+Offline\s+1 Available/,
    );
});

test('a new station shows its password', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/');

    await page.getByRole('button', { name: 'Add a station' }).click();
    await expect(page.getByLabel('Station ID')).toBeFocused();
    await page.keyboard.type('CP 9');
    await page.getByLabel('Site').selectOption('North lot');
    csms.on(
        'POST /stations',
        {
            station: { stationId: 'CP 9' },
            authorizationKey: 'the-only-password-of-1.6',
            basicAuthPassword: 'the-only-password-of-2.x',
        },
        201,
    );
    await page.getByRole('button', { name: 'Add the station' }).click();

    await expect(page.getByText('the-only-password-of-1.6')).toBeVisible();
    await expect(page.getByText('the-only-password-of-2.x')).toBeVisible();
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes()).toEqual([
        {
            method: 'POST',
            path: '/stations',
            query: '',
            body: {
                stationId: 'CP 9',
                securityProfile: 1,
                certificateSubject: null,
                siteId: 1,
            },
        },
    ]);
});

test('a dialog shows an error, and Escape closes it', async ({ page }) => {
    const csms = new FakeCsms(page);
    csms.on('POST /stations', { error: 'The station exists.' }, 409);
    await csms.openAs('operator', '/');

    const button = page.getByRole('button', { name: 'Add a station' });
    await button.click();
    await page.keyboard.type('CP001');
    await page.keyboard.press('Enter');
    const dialog = page.getByRole('dialog', { name: 'Add a station' });
    await expect(dialog.getByRole('alert')).toHaveText('The station exists.');

    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();
    await expect(button).toBeFocused();
});

test('a certificate needs its subject', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/');

    await page.getByRole('button', { name: 'Add a station' }).click();
    await page.getByLabel('Station ID').fill('CP9');
    await page.getByLabel('3: Certificate of the station').check();
    await page.getByRole('button', { name: 'Add the station' }).click();
    expect(csms.changes()).toEqual([]);

    await page.getByLabel(/^Serial number/).fill('S9');
    await page.getByLabel(/^Organization/).fill('Acme');
    await page.getByRole('button', { name: 'Add the station' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes()[0]?.body).toMatchObject({
        securityProfile: 3,
        certificateSubject: { serialNumber: 'S9', organization: 'Acme' },
    });
});

test('an operator controls a station with OCPP 1.6', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/station?id=CP001');

    const connector = page.getByRole('listitem', { name: 'Connector 2' });
    await connector.getByRole('button', { name: 'Unlock' }).click();
    await expect(page.getByRole('status')).toHaveText(
        'UnlockConnector: Accepted',
    );

    await connector.getByRole('button', { name: 'Start a charge' }).click();
    await page.getByLabel('Token', { exact: true }).fill('CARD-A');
    await page.getByRole('button', { name: 'Start the charge' }).click();
    await expect(page.getByRole('status')).toHaveText(
        'RequestStartTransaction: Accepted',
    );

    await page.getByRole('button', { name: 'Stop the charge' }).click();
    await expect(page.getByRole('status')).toHaveText(
        'RequestStopTransaction: Accepted',
    );

    await page.getByRole('button', { name: 'Reset' }).click();
    await page.getByLabel('Hard: restart at once').check();
    await page.getByRole('button', { name: 'Reset the station' }).click();
    await expect(page.getByRole('status')).toHaveText('Reset: Accepted');

    const commands = '/stations/CP001/commands';
    expect(csms.changes().map(({ path, body }) => [path, body])).toEqual([
        [`${commands}/UnlockConnector`, { evseId: 2, connectorId: 1 }],
        [
            `${commands}/RequestStartTransaction`,
            {
                evseId: 2,
                remoteStartId: expect.any(Number) as unknown,
                idToken: { idToken: 'CARD-A', type: 'Central' },
            },
        ],
        [`${commands}/RequestStopTransaction`, { transactionId: '42' }],
        [`${commands}/Reset`, { type: 'Hard' }],
    ]);
});

test('an operator controls a station with OCPP 2.0.1', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/station?id=CS014');

    const connector = page.getByRole('listitem', { name: 'Connector 1-2' });
    await connector.getByRole('button', { name: 'Unlock' }).click();
    await expect(page.getByRole('status')).toHaveText(
        'UnlockConnector: Accepted',
    );
    await connector.getByRole('button', { name: 'Start a charge' }).click();
    await page.getByLabel('Token', { exact: true }).fill('CARD-A');
    await page.getByRole('button', { name: 'Start the charge' }).click();
    await expect(page.getByRole('status')).toHaveText(
        'RequestStartTransaction: Accepted',
    );

    const [unlock, start] = csms.changes();
    expect(unlock?.body).toEqual({ evseId: 1, connectorId: 2 });
    expect(start?.body).toEqual({
        evseId: 1,
        remoteStartId: expect.any(Number) as unknown,
        idToken: { idToken: 'CARD-A', type: 'Central' },
    });
});

test('a change of the security shows the new password', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/station?id=CP001');
    await expect(
        page.getByRole('button', { name: 'Renew the certificate' }),
    ).toBeHidden();

    await page.getByRole('button', { name: 'Change the security' }).click();
    await expect(page.getByLabel('1: Password')).toBeChecked();
    await page.getByLabel('2: Password and TLS').check();
    await page.getByLabel(/^Serial number/).fill('S1');
    await page.getByRole('button', { name: 'Save the security' }).click();
    expect(csms.changes()).toEqual([]);
    await page.getByLabel(/^Organization/).fill('Acme');
    await page.getByLabel('Make a new password').check();
    await page.getByRole('button', { name: 'Save the security' }).click();

    await expect(page.getByRole('dialog')).toBeHidden();
    await expect(page.getByText('the-only-password-of-1.6')).toBeVisible();
    await expect(page.getByText('the-only-password-of-2.x')).toBeVisible();
    await page.getByRole('button', { name: 'Done' }).click();
    await expect(page.getByText(/the-only-password/)).toHaveCount(0);
    expect(csms.changes().map(({ body }) => body)).toEqual([
        {
            securityProfile: 2,
            certificateSubject: { serialNumber: 'S1', organization: 'Acme' },
            newPassword: true,
        },
    ]);
});

test('an operator renews a certificate', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/station?id=CS014');

    await expect(page.getByText('S14, Acme')).toBeVisible();
    await expect(page.getByText(/May 4, 2027/)).toBeVisible();
    await page.getByRole('button', { name: 'Change the security' }).click();
    await expect(page.getByLabel(/^Serial number/)).toHaveValue('S14');
    await expect(page.getByLabel('Make a new password')).toBeHidden();
    await page.keyboard.press('Escape');

    await page.getByRole('button', { name: 'Renew the certificate' }).click();
    await expect(page.getByRole('status')).toHaveText(
        'TriggerMessage: Accepted',
    );
    expect(csms.changes()[0]?.body).toEqual({
        requestedMessage: 'SignChargingStationCertificate',
    });
});

test('a station that is away gives a clear error', async ({ page }) => {
    const csms = new FakeCsms(page);
    csms.on(
        'POST /stations/CP001/commands/UnlockConnector',
        { error: 'The station is not connected.' },
        409,
    );
    await csms.openAs('operator', '/station?id=CP001');

    await page.getByRole('button', { name: 'Unlock' }).first().click();
    await expect(page.getByRole('status')).toHaveText(
        'UnlockConnector: The station is not connected.',
    );
});

test('an operator sends any command', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/station?id=CP001');

    await page.getByRole('button', { name: 'Send another command' }).click();
    await page.getByLabel('Operation').fill('ClearCache');
    await page.getByLabel('Payload, as JSON').fill('{');
    await page.getByRole('button', { name: 'Send the command' }).click();
    await expect(page.getByRole('dialog').getByRole('alert')).toHaveText(
        'The payload is not valid JSON.',
    );
    await page.getByLabel('Payload, as JSON').fill('{}');
    await page.getByRole('button', { name: 'Send the command' }).click();
    await expect(page.locator('pre')).toContainText('"status": "Accepted"');
});

test('a delete asks first', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/station?id=CP001');

    await page.getByRole('button', { name: 'Delete' }).click();
    await expect(page.getByRole('button', { name: 'Cancel' })).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes()).toEqual([]);

    await page.getByRole('button', { name: 'Delete' }).click();
    await page.getByRole('button', { name: 'Delete the station' }).click();
    await expect(page).toHaveTitle('Stations – EVCore');
    expect(csms.changes()).toHaveLength(1);
});

test('a filter narrows the sessions', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('viewer', '/sessions');

    await page.getByLabel('Station ID').fill('CP001');
    await page.getByLabel('Only open sessions').check();
    await page.keyboard.press('Enter');
    await page.getByRole('button', { name: 'Filter' }).click();
    await expect
        .poll(() => csms.calls.at(-1)?.query)
        .toBe('?stationId=CP001&open=true&pageToken=');
});

test('a block keeps the other fields of a token', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/tokens');

    await page.getByRole('button', { name: 'Block CARD-A' }).click();
    await expect.poll(() => csms.changes().length).toBe(1);
    await page.getByRole('button', { name: 'Unblock CARD/B' }).click();
    await expect.poll(() => csms.changes().length).toBe(2);
    expect(csms.changes().map(({ path, body }) => [path, body])).toEqual([
        [
            '/tokens/CARD-A',
            {
                holder: 'Ana',
                groupId: 'fleet',
                expiresAt: '2030-01-02T03:04:56Z',
                blocked: true,
            },
        ],
        [
            '/tokens/CARD%2FB',
            { holder: '', groupId: '', expiresAt: null, blocked: false },
        ],
    ]);
});

test('an edit of a token keeps the seconds of its expiry', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/tokens');

    await page.getByRole('button', { name: 'Edit CARD-A' }).click();
    await page.getByLabel('Holder (optional)').fill('Eva');
    await page.getByRole('button', { name: 'Save the token' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes()[0]?.body).toMatchObject({
        holder: 'Eva',
        expiresAt: '2030-01-02T03:04:56Z',
    });
});

test('a new token does not replace another one', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/tokens');

    await page.getByRole('button', { name: 'Add a token' }).click();
    await page.getByLabel('Token ID').fill('CARD-A');
    await page.getByRole('button', { name: 'Save the token' }).click();
    await expect(page.getByRole('dialog').getByRole('alert')).toHaveText(
        'There is a token with this ID already.',
    );
    await page.getByLabel('Token ID').fill('CARD-C');
    await page.getByRole('button', { name: 'Save the token' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes().map(({ path }) => path)).toEqual(['/tokens/CARD-C']);
});

test('an operator adds a site', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('operator', '/sites');

    await page.getByRole('button', { name: 'Add a site' }).click();
    await page.getByLabel('Name').fill('Depot');
    await page.getByLabel('Address').fill('Harbour 2');
    await page.getByLabel('City').fill('Vigo');
    await page.getByLabel(/^Country/).fill('esp');
    await page.getByLabel(/^Latitude/).fill('42.2');
    await page.getByLabel(/^Longitude/).fill('-8.7');
    await page.getByLabel('Time zone').fill('Europe/Madrid');
    await page.getByRole('button', { name: 'Save the site' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes()[0]?.body).toEqual({
        name: 'Depot',
        address: 'Harbour 2',
        postalCode: '',
        city: 'Vigo',
        country: 'ESP',
        latitude: 42.2,
        longitude: -8.7,
        timeZone: 'Europe/Madrid',
    });
});

test('a long list grows page by page', async ({ page }) => {
    const csms = new FakeCsms(page);
    csms.on('GET /audit', { entries: [], nextPageToken: '' });
    await csms.openAs('viewer', '/audit');
    await expect(page.getByText('Nobody changed anything yet')).toBeVisible();

    await page.route('/api/v1/tokens?*', (route) => {
        const next = new URL(route.request().url()).searchParams.get(
            'pageToken',
        );
        const id = next === 'B' ? 'B' : 'A';
        const token = { id, holder: '', groupId: '', expiresAt: null };
        return route.fulfill({
            json: {
                tokens: [{ ...token, blocked: false, status: 'Accepted' }],
                nextPageToken: id === 'A' ? 'B' : '',
            },
        });
    });
    await page.getByRole('link', { name: 'Tokens' }).click();
    await expect(page.getByRole('row')).toHaveCount(2);
    await page.getByRole('button', { name: 'Show more' }).click();
    await expect(page.getByRole('row')).toHaveCount(3);
    await expect(page.getByRole('button', { name: 'Show more' })).toBeHidden();
});

test('a list shows news without a reload', async ({ page }) => {
    await page.clock.install();
    const csms = new FakeCsms(page);
    await csms.openAs('viewer', '/audit');
    await expect(page.getByRole('row')).toHaveCount(2);

    csms.on('GET /audit', { error: 'The database is away.' }, 500);
    await page.clock.runFor(6000);
    await expect(page.getByRole('alert')).toHaveText('The database is away.');
    await expect(page.getByRole('row')).toHaveCount(2);
});
