import { expect, test } from '@playwright/test';
import { everywhere, FakeCsms, roles } from './fake.ts';

/** A user who runs site 1, and sees the others. */
const north = {
    name: 'eva',
    grants: [
        everywhere(['stations.read', 'sites.read', 'sessions.read']),
        {
            permissions: roles.operator.filter((one) => one !== 'tokens.write'),
            everySite: false,
            sites: [1],
        },
    ],
    managesUsers: true,
    console: '',
};

test('a role counts only for the chosen sites', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('admin', '/roles');

    await page.getByRole('button', { name: 'Add a role' }).click();
    await page.keyboard.type('north');
    await page.getByLabel('Change the tokens').check();
    await page.getByLabel('Send any command').check();
    await page.getByLabel('Some sites only').check();
    await page.getByLabel('South lot').check();

    await expect(page.getByLabel('Change the tokens')).toBeDisabled();
    await expect(page.getByLabel('Change the tokens')).not.toBeChecked();
    await page.getByRole('button', { name: 'Save the role' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes()).toMatchObject([
        {
            method: 'PUT',
            path: '/roles/north',
            body: {
                permissions: ['stations.command'],
                everySite: false,
                sites: [2],
            },
        },
    ]);
    expect(csms.errors).toEqual([]);
});

test('the table names the sites of a role', async ({ page }) => {
    const csms = new FakeCsms(page);
    csms.on('GET /roles', {
        roles: [
            {
                name: 'both',
                description: '',
                permissions: ['stations.read'],
                everySite: false,
                sites: [1, 2],
                builtIn: false,
            },
        ],
    });
    await csms.openAs('admin', '/roles');

    await expect(page.getByRole('row', { name: /^both/ })).toContainText(
        'North lot, South lot',
    );
});

test('a new station goes to a site of the user', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.open('/', north);

    await page.getByRole('button', { name: 'Add a station' }).click();
    const site = page.getByLabel('Site');
    await expect(site.getByRole('option')).toHaveText(['North lot']);
    await page.keyboard.type('CP9');
    await page.getByRole('button', { name: 'Add the station' }).click();
    await expect(page.getByText('the-only-password')).toBeVisible();
    expect(csms.changes()).toMatchObject([{ body: { siteId: 1 } }]);
});

test('the buttons follow the site of the station', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.open('/station?id=CP001', north);

    await expect(page.getByRole('button', { name: 'Reset' })).toBeVisible();
    await expect(
        page.getByRole('button', { name: 'Stop the charge' }),
    ).toBeVisible();

    // This station has no site.
    await csms.open('/station?id=CS014', north);

    await expect(page.getByRole('heading', { level: 1 })).toHaveText('CS014');
    await expect(page.getByText('reported')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Reset' })).toBeHidden();
    await expect(page.getByRole('button', { name: 'Unlock' })).toBeHidden();
});

test('only a role for every site adds and deletes sites', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.open('/sites', north);

    await expect(page.getByRole('button')).toHaveText(['Sign out', 'Edit']);
    expect(csms.errors).toEqual([]);
});
