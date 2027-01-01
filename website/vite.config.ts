import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
    plugins: [
        sveltekit({
            compilerOptions: { runes: true },
            adapter: adapter({ fallback: '404.html' }),
            // GitHub Pages serves the site in this folder.
            paths: { base: '/evcore' },
        }),
    ],
});
