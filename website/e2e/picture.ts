/** Takes the picture of a shared link, static/preview.png. */
import { chromium } from '@playwright/test';
import { preview } from 'vite';

const server = await preview({ preview: { host: '127.0.0.1', port: 4176 } });
const browser = await chromium.launch();
try {
    const page = await browser.newPage({
        viewport: { width: 1200, height: 630 },
    });
    await page.addInitScript(() => {
        const answer = { accepted: false, time: Date.now() };
        localStorage.setItem('analytics-consent', JSON.stringify(answer));
    });
    await page.goto('http://127.0.0.1:4176/');
    await page.screenshot({ path: 'static/preview.png' });
} finally {
    await browser.close();
    await server.close();
}
