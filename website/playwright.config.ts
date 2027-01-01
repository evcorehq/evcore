import { defineConfig } from '@playwright/test';

export default defineConfig({
    testDir: 'e2e',
    forbidOnly: true,
    workers: 2,
    fullyParallel: true,
    use: { baseURL: 'http://127.0.0.1:4175/evcore/' },
    webServer: {
        command:
            'npm run build && npm run preview -- --host 127.0.0.1 --port 4175',
        url: 'http://127.0.0.1:4175/evcore/',
    },
});
