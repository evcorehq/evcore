import { expect, test } from '@playwright/test';

const pages = [
    '',
    'platform/',
    'security/',
    'solutions/',
    'open-source/',
    'roadmap/',
    'company/',
    'get-started/',
];

for (const width of [1440, 768, 360]) {
    test(`each page loads and fits at ${String(width)} pixels`, async ({
        page,
        baseURL,
    }) => {
        const wrong: string[] = [];
        page.on('request', (request) => {
            if (!request.url().startsWith(String(baseURL)))
                wrong.push(`another host: ${request.url()}`);
        });
        page.on('response', (response) => {
            if (!response.ok()) wrong.push(`missing: ${response.url()}`);
        });
        await page.setViewportSize({ width, height: 800 });
        for (const path of pages) {
            await page.goto(path);
            await expect(page.locator('h1')).toHaveCount(1);
            const wide = await page.evaluate(
                () => document.documentElement.scrollWidth - innerWidth,
            );
            if (wide > 0) wrong.push(`${path} is ${String(wide)} px too wide`);
        }
        expect(wrong).toEqual([]);
    });
}

test('each link inside the site has its page and its section', async ({
    page,
    baseURL,
}) => {
    const links = new Set<string>();
    for (const path of pages) {
        await page.goto(path);
        for (const link of await page.locator('a').all()) {
            const href = await link.evaluate(
                (element) => (element as HTMLAnchorElement).href,
            );
            if (href.startsWith(String(baseURL))) links.add(href);
        }
    }
    for (const link of links) {
        const { hash, href } = new URL(link);
        const response = await page.request.get(href);
        expect(response.status(), link).toBe(200);
        if (hash)
            expect(await response.text(), link).toContain(
                `id="${hash.slice(1)}"`,
            );
    }
});

test('the menus open below the header', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 800 });
    await page.goto('');
    await page.getByRole('button', { name: 'Platform' }).click();
    await page.getByRole('link', { name: 'Charging sessions' }).click();
    await expect(page).toHaveURL(/platform\/#sessions$/);

    await page.setViewportSize({ width: 360, height: 800 });
    await page.getByRole('button', { name: 'Menu' }).click();
    const menu = page.getByRole('navigation', { name: 'All pages' });
    await menu.getByRole('link', { name: 'About EVcore' }).click();
    await expect(
        page.getByRole('heading', { name: 'About EVcore' }),
    ).toBeVisible();
});
