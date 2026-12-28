import { expect, test } from '@playwright/test';
import { everywhere, FakeCsms, roles } from './fake.ts';

test('a visitor can sign in', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.open('/', null);

    await expect(page).toHaveTitle('EVCore');
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('EVCore');
    await expect(page.getByRole('link', { name: 'Sign in' })).toHaveAttribute(
        'href',
        '/auth/csms/sign-in',
    );
    expect(csms.calls).toEqual([]);
    expect(csms.errors).toEqual([]);
});

test('an administrator opens Keycloak, and signs out', async ({ page }) => {
    const csms = new FakeCsms(page);
    const console = '/auth/admin/evcore/console/';
    await csms.open('/', {
        name: 'ana',
        grants: [everywhere(roles.admin)],
        managesUsers: true,
        console,
    });

    await expect(page.getByText('ana', { exact: true })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Keycloak' })).toHaveAttribute(
        'href',
        console,
    );
    expect(csms.errors).toEqual([]);

    await page.route('/auth/csms/sign-out', (route) => {
        expect(route.request().method()).toBe('POST');
        return route.fulfill({ json: { next: '/licenses.md' } });
    });
    await page.getByRole('button', { name: 'Sign out' }).click();
    await page.waitForURL('/licenses.md');
});

test('a user without a role knows what to do', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('nobody', '/');

    await expect(page.getByText('Ask an admin for one')).toBeVisible();
    await expect(page.getByRole('navigation')).toBeHidden();
    await expect(page.getByRole('link', { name: 'Keycloak' })).toBeHidden();
    expect(csms.calls).toEqual([]);
});

test('a user finds only the pages that they may see', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('manager', '/');

    await expect(page.getByText('You may not see this page')).toBeVisible();
    await expect(page.getByRole('navigation').getByRole('link')).toHaveText([
        'Users',
        'Roles',
    ]);
    expect(csms.calls).toEqual([]);
});

test('a failure says so', async ({ page }) => {
    await new FakeCsms(page).open('/', null, 503);

    await expect(page.getByText('EVCore does not answer')).toBeVisible();
});

test('a user who is signed out in the meantime can sign in', async ({
    page,
}) => {
    const csms = new FakeCsms(page);
    csms.on('GET /tokens', { error: 'Sign in first.' }, 401);
    await csms.openAs('viewer', '/tokens');

    await expect(page.getByRole('link', { name: 'Sign in' })).toBeVisible();
});
