import { defineConfig } from 'vitest/config';
import { coverageSources } from './coverage.sources';
import viteConfig from './vite.config';

export default defineConfig({
	...viteConfig,
	test: {
		include: ['src/**/*.test.ts'],
		exclude: ['src/**/*.browser.test.ts'],
		coverage: {
			provider: 'v8',
			reportsDirectory: 'coverage',
			reporter: ['text', 'html', 'lcov'],
			...coverageSources
		}
	}
});
