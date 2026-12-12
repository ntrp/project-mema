import { tick } from 'svelte';
import { expect, it, onTestFinished, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import Timeline from '../PersonAppearancesTimeline.svelte';
import '../../../../../../styles.css';

const appearances = [2005, 2016, 2022].map((year) => ({
	title: 'Release ' + year,
	year,
	role: 'Pilot',
	type: 'movie' as const,
	externalProvider: 'tmdb' as const,
	externalId: String(year)
}));

function renderTimeline() {
	const target = mountAction(Timeline, { appearances, actionLabel: 'Add', onAdd: vi.fn() });
	target.style.width = '360px';
	return target.querySelector<HTMLDivElement>('.timeline-scroll')!;
}

it('respects reduced motion for keyboard navigation between releases', async () => {
	const node = renderTimeline();
	const match = window.matchMedia.bind(window);
	const motion = vi
		.spyOn(window, 'matchMedia')
		.mockImplementation((query) => match(query.includes('prefers-reduced-motion') ? 'all' : query));
	onTestFinished(() => {
		motion.mockRestore();
	});
	const scroll = vi.spyOn(node, 'scrollTo');
	const right = page.getByRole('button', { name: 'Scroll timeline right' });
	right.element().focus();
	await userEvent.keyboard('{Enter}');
	expect(scroll).toHaveBeenCalledWith(expect.objectContaining({ behavior: 'instant' }));
	expect(node.scrollLeft).toBeGreaterThan(0);
	await page.getByRole('button', { name: 'Scroll timeline to beginning' }).click();
	expect(node.scrollLeft).toBe(0);
});

it('lets page scroll and zoom continue when the timeline cannot advance', async () => {
	const node = renderTimeline();
	await tick();
	function wheel(deltaY: number, ctrlKey = false) {
		const event = new WheelEvent('wheel', { deltaY, ctrlKey, cancelable: true, bubbles: true });
		node.dispatchEvent(event);
		return event.defaultPrevented;
	}
	expect(wheel(-100)).toBe(false);
	expect(wheel(100, true)).toBe(false);
	expect(wheel(100)).toBe(true);
	node.scrollTo({ left: node.scrollWidth, behavior: 'instant' });
	expect(wheel(100)).toBe(false);
});
