import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
    plugins: [
        sveltekit({
            compilerOptions: { runes: true },
            adapter: adapter(),
            // GitHub Pages shows 404.html in every folder.
            paths: { relative: false },
        }),
    ],
});
