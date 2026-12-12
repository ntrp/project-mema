import { playwright } from '@vitest/browser-playwright';
import { defineConfig } from 'vitest/config';
import { coverageSources } from './coverage.sources';
import viteConfig from './vite.config';

export default defineConfig({
	...viteConfig,
	optimizeDeps: {
		...viteConfig.optimizeDeps,
		include: [
			...(viteConfig.optimizeDeps?.include ?? []),
			'@lucide/svelte/icons/archive',
			'@lucide/svelte/icons/archive-restore',
			'@lucide/svelte/icons/folder-plus',
			'@lucide/svelte/icons/key-round',
			'@lucide/svelte/icons/shield-check',
			'svelte/server'
		]
	},
	test: {
		include: ['src/**/*.browser.test.ts'],
		browser: {
			enabled: true,
			headless: true,
			provider: playwright(),
			instances: [{ browser: 'chromium' }]
		},
		coverage: {
			provider: 'v8',
			reportsDirectory: 'coverage/browser',
			reporter: ['text', 'html', 'lcov'],
			...coverageSources
		}
	}
});
