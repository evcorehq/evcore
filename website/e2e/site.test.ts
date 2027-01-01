import { expect, type Page, test } from '@playwright/test';

const pages = [
    '',
    'platform/',
    'security/',
    'solutions/',
    'open-source/',
    'roadmap/',
    'company/',
    'get-started/',
    'privacy/',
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

test('a menu closes after a link to a section of the same page', async ({
    page,
}) => {
    await page.setViewportSize({ width: 1440, height: 800 });
    await page.goto('platform/');
    await page.getByRole('button', { name: 'Platform' }).click();
    await page.getByRole('link', { name: 'Charging sessions' }).click();
    await expect(page).toHaveURL(/platform\/#sessions$/);
    await expect(page.locator('header .panel:popover-open')).toHaveCount(0);

    await page.setViewportSize({ width: 360, height: 800 });
    await page.getByRole('button', { name: 'Menu' }).click();
    const menu = page.getByRole('navigation', { name: 'All pages' });
    await menu.getByRole('link', { name: 'Charging sessions' }).click();
    await expect(menu).toBeHidden();
});

test('an address without a page shows the page 404', async ({ page }) => {
    await page.goto('404.html');
    await expect(
        page.getByRole('link', { name: 'Go to the start' }),
    ).toBeVisible();
});

test.describe('the measurement of visits', () => {
    const google = 'https://www.googletagmanager.com/gtag/js?id=G-PSLQERM1TT';

    /** Shows the site on its real host, and lists the requests to others. */
    async function visit(page: Page, baseURL: string | undefined) {
        const others: string[] = [];
        await page.route('**', async (route) => {
            const url = new URL(route.request().url());
            if (url.host === 'evcore.co') {
                const local = new URL(url.pathname, baseURL);
                await route.fulfill({
                    response: await route.fetch({ url: local.href }),
                });
                return;
            }
            others.push(url.href);
            await route.fulfill({ body: '' });
        });
        await page.goto('https://evcore.co/');
        return others;
    }

    test('starts only after a yes', async ({ page, baseURL }) => {
        const others = await visit(page, baseURL);
        await page.getByRole('button', { name: 'Resources' }).click();
        expect(others).toEqual([]);
        await page.keyboard.press('Escape');

        await page.getByRole('button', { name: 'Accept' }).click();
        await expect.poll(() => others).toEqual([google]);
        await page.reload();
        await expect.poll(() => others).toEqual([google, google]);
        await expect(page.getByText('May we use the cookies')).toBeHidden();
    });

    test('does not start after a no', async ({ page, baseURL }) => {
        const others = await visit(page, baseURL);
        await page.getByRole('button', { name: 'Refuse' }).click();
        await page.reload();
        await expect(page.getByText('May we use the cookies')).toBeHidden();
        expect(others).toEqual([]);
    });

    test('stops when the visitor changes the answer', async ({
        page,
        baseURL,
    }) => {
        const others = await visit(page, baseURL);
        await page.getByRole('button', { name: 'Accept' }).click();
        await expect.poll(() => others).toEqual([google]);
        await page.evaluate(() => {
            document.cookie = '_ga=GA1.1.1; path=/';
        });
        await page.getByRole('button', { name: 'Cookie settings' }).click();
        await Promise.all([
            page.waitForEvent('load'),
            page.getByRole('button', { name: 'Refuse' }).click(),
        ]);
        expect(await page.evaluate(() => document.cookie)).toBe('');
        expect(others).toEqual([google]);
    });

    test('deletes old cookies after a no', async ({ page, baseURL }) => {
        await visit(page, baseURL);
        await page.evaluate(() => {
            document.cookie = '_ga=GA1.1.1; path=/';
        });
        await page.getByRole('button', { name: 'Refuse' }).click();
        expect(await page.evaluate(() => document.cookie)).toBe('');
    });

    test('does not keep an old yes when the browser cannot save the no', async ({
        page,
        baseURL,
    }) => {
        const others = await visit(page, baseURL);
        await page.getByRole('button', { name: 'Accept' }).click();
        await expect.poll(() => others).toEqual([google]);
        await page.evaluate(() => {
            Storage.prototype.setItem = () => {
                throw new DOMException('full', 'QuotaExceededError');
            };
        });
        await page.getByRole('button', { name: 'Cookie settings' }).click();
        await Promise.all([
            page.waitForEvent('load'),
            page.getByRole('button', { name: 'Refuse' }).click(),
        ]);
        await expect(page.getByText('May we use the cookies')).toBeVisible();
        expect(others).toEqual([google]);
    });

    test('sends the events of the site', async ({ page, baseURL }) => {
        await visit(page, baseURL);
        await page.getByRole('button', { name: 'Accept' }).click();
        await page.goto('https://evcore.co/get-started/');
        await page.evaluate(() => {
            // Stay on the page, to read the events.
            addEventListener('click', (event) => {
                if ((event.target as Element).closest('a'))
                    event.preventDefault();
            });
        });
        await page.getByRole('button', { name: 'Platform' }).click();
        await expect(
            page.getByRole('link', { name: 'Explore the platform' }),
        ).toBeVisible();
        // The browser reports an opened menu a moment later.
        await page.waitForTimeout(100);
        await page.keyboard.press('Escape');
        await page.getByRole('link', { name: 'GitHub', exact: true }).click();
        await page.getByText('git clone').selectText();
        await page.keyboard.press('ControlOrMeta+c');
        await page
            .getByRole('heading', { name: 'Get the packages' })
            .scrollIntoViewIfNeeded();
        await page.waitForTimeout(1200);

        const events = await page.evaluate(() =>
            (window.dataLayer ?? [])
                .map((command) => Array.from(command as ArrayLike<unknown>))
                .filter(([name]) => name === 'event')
                .map(([, name, values]) => [name, values]),
        );
        expect(events).toEqual(
            expect.arrayContaining([
                ['open_menu', { menu_name: 'Platform' }],
                [
                    'open_github',
                    {
                        link_text: 'GitHub',
                        link_url: 'https://github.com/evcorehq/evcore',
                        link_place: 'header',
                    },
                ],
                [
                    'copy_code',
                    {
                        code_text:
                            'git clone https://github.com/evcorehq/evcore',
                    },
                ],
                ['read_section', { section_name: 'Get the packages' }],
            ]),
        );
    });
});
