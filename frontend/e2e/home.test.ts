import { expect, test } from '@playwright/test';

// The content security policy blocks a script or a style that it does not
// know, and the browser reports that on the console.
test('the first page loads with no error', async ({ page }) => {
    const errors: string[] = [];
    page.on('console', (message) => {
        if (message.type() === 'error') errors.push(message.text());
    });
    page.on('pageerror', (error) => errors.push(error.message));

    await page.goto('/', { waitUntil: 'networkidle' });

    await expect(page).toHaveTitle('EVCore');
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('EVCore');
    expect(errors).toEqual([]);
});
