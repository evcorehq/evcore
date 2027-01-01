import path from 'node:path';
import js from '@eslint/js';
import prettier from 'eslint-config-prettier';
import svelte from 'eslint-plugin-svelte';
import { defineConfig, includeIgnoreFile } from 'eslint/config';
import globals from 'globals';
import ts from 'typescript-eslint';

export default defineConfig(
    includeIgnoreFile(path.resolve(import.meta.dirname, '.gitignore')),
    js.configs.recommended,
    svelte.configs.recommended,
    {
        files: ['**/*.ts', '**/*.svelte'],
        extends: [
            ts.configs.strictTypeChecked,
            ts.configs.stylisticTypeChecked,
        ],
        languageOptions: {
            globals: globals.browser,
            parserOptions: {
                projectService: true,
                extraFileExtensions: ['.svelte'],
            },
        },
        // TypeScript finds an unknown name itself.
        rules: { 'no-undef': 'off' },
    },
    {
        files: ['**/*.svelte', '**/*.svelte.ts'],
        languageOptions: { parserOptions: { parser: ts.parser } },
    },
    {
        // ESLint sees a component of another file as "any". svelte-check knows
        // its types, and checks them.
        files: ['**/*.svelte'],
        rules: {
            '@typescript-eslint/no-unsafe-argument': 'off',
            '@typescript-eslint/no-unsafe-assignment': 'off',
            '@typescript-eslint/no-unsafe-call': 'off',
            '@typescript-eslint/no-unsafe-member-access': 'off',
            '@typescript-eslint/no-unsafe-return': 'off',
        },
    },
    {
        files: ['static/*.js'],
        languageOptions: { globals: globals.browser },
    },
    prettier,
    svelte.configs.prettier,
);
