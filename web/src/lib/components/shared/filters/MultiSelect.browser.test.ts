import { mount, unmount } from 'svelte';
import { SvelteSet } from 'svelte/reactivity';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import SystemJobsFilters from '$lib/components/settings/system/jobs/SystemJobsFilters.svelte';
import MultiSelect from './MultiSelect.svelte';
import ReleaseOverrideEpisodeSelect from '$lib/components/app/media/release-override/ReleaseOverrideEpisodeSelect.svelte';

const target = document.createElement('div');
let instance: ReturnType<typeof mount>;

afterEach(async () => {
	await unmount(instance);
	target.remove();
});

function renderFilter() {
	const selected = new SvelteSet<string>();
	document.body.append(target);
	instance = mount(MultiSelect, {
		target,
		props: {
			id: 'audio-language',
			label: 'Language',
			placeholder: 'Any language',
			options: [
				{ value: 'en', label: 'English', menuLabel: 'English (EN)' },
				{ value: 'de', label: 'German', class: 'uppercase' },
				{ value: 'es', label: 'Spanish' }
			],
			get values() {
				return [...selected];
			},
			onChange(values) {
				selected.clear();
				for (const value of values) selected.add(value);
			}
		}
	});
	return page.getByRole('button', { name: 'Language', exact: true }).element();
}

describe('MultiSelect', () => {
	it('supports keyboard selection without losing focus, announces the value and restores focus on Escape', async () => {
		const trigger = renderFilter();
		expect(trigger.getAttribute('aria-describedby')).toBe('audio-language-value');
		expect(document.getElementById('audio-language-value')?.textContent).toContain('Any language');
		trigger.focus();
		await userEvent.keyboard('{Enter}');
		const choices = page.getByRole('menuitemcheckbox');
		await vi.waitFor(() => expect(document.activeElement).toBe(choices.first().element()));
		expect(choices.first().element().textContent).toContain('English (EN)');
		await userEvent.keyboard('{ArrowDown}{Space}');
		const german = page.getByRole('menuitemcheckbox', { name: 'German' });
		expect(german.element().getAttribute('aria-checked')).toBe('true');
		expect(document.activeElement).toBe(german.element());
		expect(choices.first().element().textContent).toContain('English');
		expect(trigger.textContent).toContain('German');
		await userEvent.keyboard('{ArrowDown}{Enter}{Escape}');
		await vi.waitFor(() => expect(document.activeElement).toBe(trigger));
		expect(trigger.textContent).toContain('Spanish');
		await userEvent.click(trigger);
		expect(choices.first().element()).toBe(german.element());
		await german.click();
		expect(trigger.textContent).not.toContain('German');
		await page.getByRole('menuitem', { name: 'Clear' }).click();
		expect(trigger.textContent).toContain('Any language');
	});

	it('preserves independent compact summaries and clear actions in job filters', async () => {
		document.body.append(target);
		instance = mount(SystemJobsFilters, {
			target,
			props: {
				selectedStatuses: [],
				selectedKinds: [],
				selectedQueues: [],
				queueOptions: [
					{ value: 'background', label: 'Background' },
					{ value: 'critical', label: 'Critical' }
				],
				kindOptions: [
					{ value: 'sync', label: 'Sync' },
					{ value: 'scan', label: 'Scan' }
				],
				query: '',
				includeRoutine: false
			}
		});
		const trigger = page.getByRole('button', { name: 'Status', exact: true });
		await trigger.click();
		for (const [option, summary] of [
			['completed', 'completed'],
			['discarded', '2 selected'],
			['cancelled', 'All']
		]) {
			await page.getByRole('menuitemcheckbox', { name: option }).click();
			expect(trigger.element().textContent?.trim()).toBe(summary);
		}
		await page.getByRole('menuitem', { name: 'All' }).click();
		for (const [field, option] of [
			['Queue', 'Background'],
			['Kind', 'Scan']
		]) {
			const button = page.getByRole('button', { name: field, exact: true });
			await button.click();
			await page.getByRole('menuitemcheckbox', { name: option }).click();
			await userEvent.keyboard('{Escape}');
			expect(button.element().textContent).toContain(option);
		}
		expect(trigger.element().textContent).toContain('All statuses');
	});

	it('converts selected episodes back to a sorted numeric override', async () => {
		const onChange = vi.fn();
		document.body.append(target);
		instance = mount(ReleaseOverrideEpisodeSelect, {
			target,
			props: {
				value: '10',
				episodes: [
					{ episodeNumber: 1, name: 'Pilot' },
					{ episodeNumber: 10, name: 'Finale' }
				],
				onChange
			}
		});
		await page.getByRole('button', { name: 'Episodes' }).click();
		await page.getByRole('menuitemcheckbox', { name: 'E01 Pilot' }).click();
		expect(onChange).toHaveBeenCalledWith('1, 10');
	});
});
