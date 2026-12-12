import { createRawSnippet, mount, unmount } from 'svelte';
import { expect, it, vi } from 'vitest';
import Layout from '../../../../routes/+layout.svelte';

const { appShell, route } = vi.hoisted(() => ({ appShell: vi.fn(), route: { id: '' } }));
vi.mock('$app/state', () => ({ page: { route } }));
vi.mock('$lib/components/app/shell/AppShell.svelte', () => ({ default: appShell }));

it.each(['/style-guide/[[example]]', '/movies'])(
	'isolates only the demo from the session and API shell on %s',
	async (id) => {
		route.id = id;
		appShell.mockClear();
		const target = document.createElement('div');
		const children = createRawSnippet(() => ({ render: () => '<span>Page content</span>' }));
		const layout = mount(Layout, { target, props: { children } });
		try {
			const demo = id.startsWith('/style-guide');
			expect(appShell).toHaveBeenCalledTimes(demo ? 0 : 1);
			expect(target.textContent).toBe(demo ? 'Page content' : '');
		} finally {
			await unmount(layout);
		}
	}
);
