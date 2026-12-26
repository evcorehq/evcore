import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
    plugins: [
        sveltekit({
            compilerOptions: { runes: true },
            // Static files, which csms serves. The host needs no Node.
            adapter: adapter(),
            // The browser runs only the scripts of this build.
            csp: {
                mode: 'hash',
                directives: {
                    'default-src': ['none'],
                    'script-src': ['self'],
                    'style-src': ['self'],
                    // SvelteKit hides its text for screen readers with a
                    // style attribute.
                    'style-src-attr': ['unsafe-inline'],
                    'img-src': ['self'],
                    'connect-src': ['self'],
                    'base-uri': ['none'],
                    'form-action': ['self'],
                },
            },
        }),
    ],
    // "npm run dev" shows the data of the csms on this host. Open it as
    // http://localhost:5173, because the sign-in is for localhost.
    server: {
        proxy: Object.fromEntries(
            ['/api', '/auth'].map((path) => [path, 'http://localhost:8081']),
        ),
    },
    // The licences of the packages in the build ship with it.
    build: { license: { fileName: 'licenses.md' } },
});
