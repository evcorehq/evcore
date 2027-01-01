import { expect, test } from '@playwright/test';
import { everywhere, FakeCsms, roles } from './fake.ts';

const viewer = { name: 'ana', grants: [everywhere(roles.viewer)] };

test('a visitor signs in', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.open('/', null);

    await expect(page).toHaveTitle('EVCore');
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('EVCore');
    expect(csms.calls).toEqual([]);

    await page.route('/auth/csms/sign-in', (route) => {
        expect(route.request().postDataJSON()).toEqual({
            name: 'ana',
            password: 'correct horse battery',
            newPassword: '',
        });
        csms.user = viewer;
        return route.fulfill({ status: 204 });
    });
    await page.getByLabel('User name').fill('ana');
    await page
        .getByRole('textbox', { name: 'Password' })
        .fill('correct horse battery');
    await page.keyboard.press('Enter');

    await expect(page.getByRole('heading', { level: 1 })).toHaveText(
        'Stations',
    );
    expect(csms.errors).toEqual([]);
});

test('the first password needs a new one', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.open('/', null);

    await page.route('/auth/csms/sign-in', (route) => {
        const { newPassword } = route.request().postDataJSON() as {
            newPassword: string;
        };
        if (newPassword === 'staple correct horse') {
            csms.user = viewer;
            return route.fulfill({ status: 204 });
        }
        return route.fulfill({
            status: 403,
            json: { error: 'Choose a password.', choosePassword: true },
        });
    });
    await page.getByLabel('User name').fill('ana');
    await page
        .getByRole('textbox', { name: 'Password' })
        .fill('the-first-password');
    await page.getByRole('button', { name: 'Sign in' }).click();

    await expect(page.getByRole('alert')).toHaveText('Choose a password.');
    await page.getByLabel('New password').fill('staple correct horse');
    await page.getByRole('button', { name: 'Sign in' }).click();
    await expect(page.getByRole('navigation')).toBeVisible();
});

test('a wrong password says so', async ({ page }) => {
    await new FakeCsms(page).open('/', null);

    await page.route('/auth/csms/sign-in', (route) =>
        route.fulfill({
            status: 403,
            json: { error: 'It is wrong.', choosePassword: false },
        }),
    );
    await page.getByLabel('User name').fill('ana');
    await page.getByRole('textbox', { name: 'Password' }).fill('no');
    await page.getByRole('button', { name: 'Sign in' }).click();

    await expect(page.getByRole('alert')).toHaveText('It is wrong.');
    await expect(page.getByLabel('New password')).toBeHidden();
});

test('a user changes their password', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('nobody', '/');

    await page.route('/auth/csms/sign-in', (route) => {
        expect(route.request().postDataJSON()).toEqual({
            name: 'ana',
            password: 'correct horse battery',
            newPassword: 'staple correct horse',
        });
        return route.fulfill({ status: 204 });
    });
    await page.getByRole('link', { name: 'Change password' }).click();
    await page.getByLabel('Current password').fill('correct horse battery');
    await page.getByLabel('New password').fill('staple correct horse');
    await page.getByRole('button', { name: 'Change the password' }).click();

    await expect(page.getByText('Your password is changed.')).toBeVisible();
    expect(csms.errors).toEqual([]);
});

test('another provider has its own page to sign in', async ({ page }) => {
    await new FakeCsms(page).open('/', null, { managesUsers: false });

    await expect(page.getByRole('link', { name: 'Sign in' })).toHaveAttribute(
        'href',
        '/auth/csms/sign-in',
    );
    await expect(page.getByLabel('Password')).toBeHidden();
});

test('a user signs out', async ({ page }) => {
    await new FakeCsms(page).openAs('admin', '/');
    await expect(page.getByText('ana', { exact: true })).toBeVisible();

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
    expect(csms.calls).toEqual([]);
});

test('a user finds only the pages that they may see', async ({ page }) => {
    const csms = new FakeCsms(page);
    await csms.openAs('manager', '/');

    await expect(page.getByText('You may not see this page')).toBeVisible();
    await expect(page.getByRole('navigation').getByRole('link')).toHaveText([
        'Users',
        'Programs',
        'Roles',
    ]);
    expect(csms.calls).toEqual([]);
});

test('a failure says so', async ({ page }) => {
    await new FakeCsms(page).open('/', null, { status: 503 });

    await expect(page.getByText('EVCore does not answer')).toBeVisible();
});

test('a user who is signed out in the meantime can sign in', async ({
    page,
}) => {
    const csms = new FakeCsms(page);
    csms.on('GET /tokens', { error: 'Sign in first.' }, 401);
    await csms.openAs('viewer', '/tokens');

    await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();
});
