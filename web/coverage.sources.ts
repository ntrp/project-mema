export const coverageSources = {
	include: ['src/**/*.{ts,svelte}'],
	exclude: [
		'src/lib/api/generated/**',
		'src/**/*.d.ts',
		'src/**/*.test.ts',
		'src/lib/components/ui/!(slider)/**'
	]
};
