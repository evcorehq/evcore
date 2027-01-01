import { expect, test } from '@playwright/test';
import { everywhere, FakeCsms } from './fake.ts';

test('a new user shows the first password', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('admin', '/users');

    await page.getByRole('button', { name: 'Add a user' }).click();
    await expect(page.getByLabel('User name')).toBeFocused();
    await page.keyboard.type('ben');
    await page.getByLabel('Email (optional)').fill('ben@example.org');
    await page.getByLabel('night-shift').check();
    await page.getByRole('button', { name: 'Save the user' }).click();

    await expect(page.getByText('the-first-password')).toBeVisible();
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes()).toEqual([
        {
            method: 'POST',
            path: '/users',
            query: '',
            body: {
                name: 'ben',
                email: 'ben@example.org',
                firstName: '',
                lastName: '',
                enabled: true,
                roles: ['night-shift'],
            },
        },
    ]);
    await page.getByRole('button', { name: 'Done' }).click();
    await expect(page.getByText('the-first-password')).toBeHidden();
    expect(csms.errors).toEqual([]);
});

test('an admin changes a user', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('admin', '/users');

    await page.getByRole('button', { name: 'Edit ben' }).click();
    await expect(page.getByLabel('night-shift')).toBeChecked();
    await page.getByLabel('night-shift').uncheck();
    await page.getByLabel('viewer').check();
    await page.getByLabel('Active').check();
    await page.getByRole('button', { name: 'Save the user' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();

    await page.getByRole('button', { name: 'New password for ben' }).click();
    await page.getByRole('button', { name: 'Make the password' }).click();
    await expect(page.getByText('the-new-password')).toBeVisible();

    await page.getByRole('button', { name: 'Delete ben' }).click();
    await page.getByRole('button', { name: 'Delete the user' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();

    expect(csms.changes()).toMatchObject([
        {
            method: 'PUT',
            path: '/users/u2',
            body: { enabled: true, roles: ['viewer'] },
        },
        { method: 'POST', path: '/users/u2/password' },
        { method: 'DELETE', path: '/users/u2' },
    ]);
});

test('some users have no buttons', async ({ page }) => {
    await new FakeCsms(page).openAs('admin', '/users');

    await expect(page.getByRole('row', { name: /^ana/ })).toContainText(
        'This is you',
    );
});

// The API refuses it too.
test('nobody gives more than they may do', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('manager', '/users');

    await expect(page.getByRole('row', { name: /^ben/ })).toContainText(
        'May do more than you',
    );
    await page.getByRole('button', { name: 'Add a user' }).click();
    await expect(page.getByLabel('viewer')).toBeDisabled();
    await page.keyboard.press('Escape');

    await page.getByRole('link', { name: 'Roles' }).click();
    await expect(page.getByRole('row', { name: /^night/ })).toContainText(
        'Allows more than you may do',
    );
    await page.getByRole('button', { name: 'Add a role' }).click();
    await expect(page.getByLabel('See the stations')).toBeDisabled();
    await expect(page.getByLabel('Change the users')).toBeEnabled();
});

test('a search finds a user', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('admin', '/users');

    await page.getByLabel('Name or email address').fill(' ben ');
    await page.getByRole('button', { name: 'Filter' }).click();
    await expect
        .poll(() => csms.calls.at(-1)?.query)
        .toBe('?search=ben&pageToken=');
});

test('another provider manages its users', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.open(
        '/users',
        { name: 'ana', grants: [everywhere(['users.read', 'users.write'])] },
        { managesUsers: false },
    );

    await expect(page.getByText('manage them there')).toBeVisible();
    await expect(page.getByRole('button')).toHaveText(['Sign out']);
    expect(csms.calls).toEqual([]);
});

test('an admin defines a role', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('admin', '/roles');

    await expect(page.getByRole('row', { name: /^admin/ })).toContainText(
        'Built in',
    );
    await page.getByRole('button', { name: 'Add a role' }).click();
    await page.keyboard.type('night-shift');
    await page.getByLabel('Start and stop charges').check();
    await page.getByRole('button', { name: 'Save the role' }).click();
    await expect(page.getByText('There is a role with this')).toBeVisible();
    expect(csms.changes()).toEqual([]);

    await page.getByLabel('Name').fill('support');
    await page.getByRole('button', { name: 'Save the role' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes()).toEqual([
        {
            method: 'PUT',
            path: '/roles/support',
            query: '',
            body: {
                description: '',
                permissions: ['charging.control'],
                everySite: true,
                sites: [],
            },
        },
    ]);
    expect(csms.errors).toEqual([]);
});

test('a delete of a role asks first', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('admin', '/roles');

    await page.getByRole('button', { name: 'Delete night-shift' }).click();
    await expect(page.getByRole('button', { name: 'Cancel' })).toBeFocused();
    await page.getByRole('button', { name: 'Delete the role' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    expect(csms.changes()).toMatchObject([
        { method: 'DELETE', path: '/roles/night-shift' },
    ]);
});

test('a role with few permissions sees few buttons', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.open('/station?id=CP001', {
        name: 'eva',
        grants: [everywhere(['stations.read', 'charging.control'])],
    });

    await expect(page.getByRole('heading', { level: 1 })).toHaveText('CP001');
    await expect(page.getByRole('button')).toHaveText([
        'Sign out',
        'Start a charge',
        'Unlock',
        'Start a charge',
        'Unlock',
    ]);
    await expect(page.getByText('Sessions')).toBeHidden();
    // It asks for nothing that the user may not see.
    expect(csms.calls.map(({ path }) => path)).toEqual(['/stations/CP001']);
    expect(csms.errors).toEqual([]);
});

test('a new program shows its token once', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('admin', '/programs');

    await expect(page.getByRole('row', { name: /^billing/ })).toContainText(
        /viewer.*Never/,
    );
    await page.getByRole('button', { name: 'Add a program' }).click();
    await page.keyboard.type('billing');
    await page.getByLabel('viewer').check();
    await page.getByRole('button', { name: 'Save the program' }).click();

    await expect(page.getByText('evcore_TOKEN')).toBeVisible();
    await page.getByRole('button', { name: 'Done' }).click();
    await expect(page.getByText('evcore_TOKEN')).toBeHidden();

    await page.getByRole('button', { name: 'Delete billing' }).click();
    await page.getByRole('button', { name: 'Delete the program' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();

    expect(csms.changes()).toMatchObject([
        {
            method: 'POST',
            path: '/programs',
            body: { name: 'billing', roles: ['viewer'], expiresAt: null },
        },
        { method: 'DELETE', path: '/programs/p1' },
    ]);
    expect(csms.errors).toEqual([]);
});
