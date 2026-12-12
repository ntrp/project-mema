import { mount, unmount, type Component, type ComponentProps } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import RenderWithTooltip from '$lib/components/rendered/RenderWithTooltip.svelte';
import MediaPosterCard from './MediaPosterCard.svelte';
import '../../../../../styles.css';

const result = {
	title: 'The Crossing',
	type: 'movie',
	externalProvider: 'tmdb',
	externalId: '4'
} as const;
const target = document.createElement('div');
let instance: ReturnType<typeof mount>;

function renderPoster(props: Omit<ComponentProps<typeof MediaPosterCard>, 'result'>) {
	target.style.width = '132px';
	document.body.append(target);
	instance = mount(RenderWithTooltip, {
		target,
		props: {
			component: MediaPosterCard as unknown as Component<Record<string, unknown>>,
			componentProps: { result, ...props } satisfies ComponentProps<typeof MediaPosterCard>
		}
	});
}

afterEach(async () => {
	await unmount(instance);
	target.remove();
});

describe('media posters', () => {
	it('reveals actions on keyboard focus and names them by title', async () => {
		const onAdd = vi.fn();
		const onBlacklist = vi.fn();
		renderPoster({ actionLabel: 'Add to library', onAdd, onBlacklist, showBlacklistAction: true });
		const link = page.getByRole('link', { name: 'Open The Crossing details' }).element();
		link.focus();
		const hide = page.getByRole('button', { name: 'Hide The Crossing from discover' }).element();
		const add = page.getByRole('button', { name: 'Add to library — The Crossing' }).element();
		await vi.waitFor(() => {
			expect(add.checkVisibility({ checkOpacity: true })).toBe(true);
			const bounds = add.getBoundingClientRect();
			expect(bounds.left).toBeGreaterThanOrEqual(target.getBoundingClientRect().left);
			expect(bounds.right).toBeLessThanOrEqual(target.getBoundingClientRect().right);
		});
		await userEvent.keyboard('{Tab}');
		expect(document.activeElement).toBe(hide);
		await userEvent.keyboard('{Enter}');
		expect(onBlacklist).toHaveBeenCalledWith(result);
		await userEvent.keyboard('{Tab}');
		expect(document.activeElement).toBe(add);
		await userEvent.keyboard('{Enter}');
		expect(onAdd).toHaveBeenCalledWith(result);
	});

	it('asks before removing a blacklisted title and exposes no detail or add action', async () => {
		const onRestore = vi.fn();
		renderPoster({ onRestore });
		expect(target.querySelector('a')).toBeNull();
		expect(target.querySelectorAll('button')).toHaveLength(1);
		const remove = page
			.getByRole('button', { name: 'Remove The Crossing from blacklist' })
			.element();
		remove.focus();
		await userEvent.keyboard('{Enter}');
		const dialog = page.getByRole('dialog', { name: 'Remove from blacklist' });
		await expect.element(dialog).toBeVisible();
		expect(onRestore).not.toHaveBeenCalled();
		await dialog.getByRole('button', { name: 'Remove', exact: true }).click();
		expect(onRestore).toHaveBeenCalledOnce();
	});
});
