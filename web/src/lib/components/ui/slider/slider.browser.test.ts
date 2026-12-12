import { expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountComponent } from '$lib/components/shared/actions/actionTestHarness';
import { Slider } from './index';
import '../../../../styles.css';

it('commits a track click once, even with a long playback range', async () => {
	const onValueChange = vi.fn();
	const onValueCommit = vi.fn();
	mountComponent(Slider, {
		ariaLabel: 'Position',
		value: [0],
		max: 7200,
		onValueChange,
		onValueCommit
	});
	const track = page.getByRole('group', { name: 'Position' });
	await track.click();
	const [[values, index]] = onValueChange.mock.calls;
	expect(index).toBe(0);
	expect(values[0]).toBeGreaterThan(3500);
	expect(values[0]).toBeLessThan(3700);
	expect(onValueCommit).toHaveBeenCalledExactlyOnceWith(values);
});

it('does not snap a fractional limit on press or cross the next handle', async () => {
	const onValueChange = vi.fn();
	mountComponent(Slider, {
		ariaLabel: 'Range',
		thumbLabels: ['low', 'high'],
		value: [0.47, 0.5],
		step: 0.1,
		onValueChange
	});
	const low = page.getByRole('slider', { name: 'Range low' });
	await low.click();
	expect(onValueChange).not.toHaveBeenCalled();
	await expect.element(low).toHaveFocus();
	await userEvent.keyboard('{ArrowRight}');
	expect(onValueChange).toHaveBeenCalledExactlyOnceWith([0.5, 0.5], 0);
});

it('excludes disabled handles from tab order and ignores programmatic key presses', async () => {
	const onValueChange = vi.fn();
	mountComponent(Slider, { ariaLabel: 'Position', value: [20], disabled: true, onValueChange });
	const handle = page.getByRole('slider', { name: 'Position' });
	await expect.element(handle).toHaveAttribute('tabindex', '-1');
	await expect.element(handle).toHaveAttribute('aria-disabled', 'true');
	handle.element().focus();
	await userEvent.keyboard('{ArrowRight}');
	expect(onValueChange).not.toHaveBeenCalled();
});
