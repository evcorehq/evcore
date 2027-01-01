import { expect, test } from '@playwright/test';
import { everywhere, FakeCsms } from './fake.ts';

// The API refuses it too.
test('nobody gives more than they may do', async ({ page }) => {
    await new FakeCsms(page).openAs('manager', '/roles');

    await expect(page.getByRole('row', { name: /^night/ })).toContainText(
        'Allows more than you may do',
    );
    await page.getByRole('button', { name: 'Add a role' }).click();
    await expect(page.getByLabel('See the stations')).toBeDisabled();
    await expect(page.getByLabel('Change the roles')).toBeEnabled();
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
        usersUrl: '',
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
