import { expect, it } from 'vitest';
import { catalog, matches } from '../catalog';

it('makes every UI family and shared component discoverable by its public name', () => {
	const families = Object.keys(import.meta.glob('/src/lib/components/ui/*/index.ts'));
	const shared = Object.keys(
		import.meta.glob([
			'/src/lib/components/shared/**/*.svelte',
			'/src/lib/components/settings/shared/*.svelte'
		])
	);
	const names = [
		...families.map((path) => path.split('/').at(-2)!),
		...shared.map((path) => path.split('/').at(-1)!.replace('.svelte', ''))
	];
	expect(names).toContain('button');
	expect(names).toContain('IconButton');
	expect(names.filter((name) => !matches(name).length)).toEqual([]);
});

it('registers a single route and code sample per example', () => {
	const files = Object.keys(import.meta.glob('../examples/*/*.svelte'));
	expect(new Set(catalog.map((story) => story.id)).size).toBe(catalog.length);
	expect(files.sort()).toEqual(
		catalog.map(({ group, id }) => `../examples/${group.toLowerCase()}/${id}.svelte`).sort()
	);
});

it('uses the shared controls in application screens and examples', () => {
	const files = import.meta.glob<string>(
		[
			'/src/lib/components/{app,profile,settings,shared}/**/*.svelte',
			'/src/lib/features/**/*.svelte',
			'/src/routes/**/*.svelte'
		],
		{ eager: true, query: '?raw', import: 'default' }
	);
	const rawControl = /<(?:button|label|input|textarea|select|table|progress|dialog)\b/;
	expect(Object.keys(files).length).toBeGreaterThan(0);
	const unnamedColumn = /<Table\.Head\b[^>]*?(?:\/>|>\s*<\/Table\.Head>)/;
	const violations: string[] = [];
	for (const [file, source] of Object.entries(files)) {
		if (rawControl.test(source) || unnamedColumn.test(source)) violations.push(file);
	}
	expect(violations).toEqual([]);
});

it('leaves the main landmark to the application shell on detail pages', () => {
	const views = import.meta.glob<string>('/src/lib/components/app/**/*.svelte', {
		eager: true,
		query: '?raw',
		import: 'default'
	});
	expect(Object.keys(views).length).toBeGreaterThan(0);
	expect(Object.keys(views).filter((file) => /<main\b/.test(views[file]))).toEqual([]);
});
