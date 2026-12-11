import { defineConfig, devices } from '@playwright/test';

const baseURL = 'http://127.0.0.1:15173';

export default defineConfig({
	testDir: 'e2e',
	timeout: 30_000,
	expect: { timeout: 10_000 },
	use: {
		baseURL,
		trace: 'retain-on-failure'
	},
	webServer: [
		{
			command: 'sh scripts/e2e-api.sh',
			cwd: '..',
			url: 'http://127.0.0.1:18080/api/health',
			reuseExistingServer: false,
			stdout: 'pipe',
			stderr: 'pipe',
			timeout: 180_000
		},
		{
			command: 'pnpm exec vite dev --host 127.0.0.1 --port 15173 --strictPort',
			url: baseURL,
			reuseExistingServer: false,
			timeout: 120_000
		}
	],
	projects: [
		{
			name: 'chromium',
			use: { ...devices['Desktop Chrome'] }
		}
	]
});
