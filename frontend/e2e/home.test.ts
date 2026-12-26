import { expect, test, type Page } from '@playwright/test';

/** Opens the page for a user, and returns the errors on the console. */
async function open(page: Page, me: unknown, status = 200): Promise<string[]> {
    const errors: string[] = [];
    // The content security policy blocks a script or a style that it does not
    // know, and the browser reports that on the console.
    page.on('console', (message) => {
        if (message.type() === 'error') errors.push(message.text());
    });
    page.on('pageerror', (error) => errors.push(error.message));

    // No CSMS runs here, so the test gives its answers.
    await page.route('/api/me', (route) => route.fulfill({ status, json: me }));
    await page.goto('/', { waitUntil: 'networkidle' });
    return errors;
}

test('a visitor can sign in', async ({ page }) => {
    const errors = await open(page, null);

    await expect(page).toHaveTitle('EVCore');
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('EVCore');
    await expect(page.getByRole('link', { name: 'Sign in' })).toHaveAttribute(
        'href',
        '/auth/csms/sign-in',
    );
    expect(errors).toEqual([]);
});

test('an admin sees the page of the users, and signs out', async ({ page }) => {
    const usersPage = '/auth/admin/evcore/console/#/evcore/users';
    const errors = await open(page, { name: 'ana', role: 'admin', usersPage });

    await expect(page.getByText('Signed in as ana')).toBeVisible();
    await expect(
        page.getByRole('link', { name: 'Manage the users' }),
    ).toHaveAttribute('href', usersPage);
    expect(errors).toEqual([]);

    await page.route('/auth/csms/sign-out', (route) => {
        expect(route.request().method()).toBe('POST');
        return route.fulfill({ json: { next: '/licenses.md' } });
    });
    await page.getByRole('button', { name: 'Sign out' }).click();
    await page.waitForURL('/licenses.md');
});

test('a user without a role knows what to do', async ({ page }) => {
    await open(page, { name: 'ben', role: '', usersPage: '' });

    await expect(page.getByText('Ask an admin for one')).toBeVisible();
    await expect(
        page.getByRole('link', { name: 'Manage the users' }),
    ).toBeHidden();
});

test('a failure says so', async ({ page }) => {
    await open(page, null, 503);

    await expect(page.getByText('EVCore does not answer')).toBeVisible();
});
