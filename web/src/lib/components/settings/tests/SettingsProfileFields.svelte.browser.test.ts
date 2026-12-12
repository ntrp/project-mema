import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { emptyMediaProfileForm } from '$lib/settings/forms';
import type { MediaProfileForm, CustomFormat } from '$lib/settings/types';
import MediaProfileCustomFormatScores from '../profiles/MediaProfileCustomFormatScores.svelte';
import MediaProfileQualitySelector from '../profiles/MediaProfileQualitySelector.svelte';
import MediaProfileRules from '../profiles/MediaProfileRules.svelte';

const qualities = ['WEB-1080p', 'Bluray-1080p', 'WEB-720p'].map((name, index) => ({
	name,
	qualityId: 'q' + index,
	sortOrder: index,
	minimumSizeMbPerMinute: 0,
	createdAt: '',
	updatedAt: ''
}));

function profile() {
	const form = $state(emptyMediaProfileForm());
	form.qualityIds = ['q0'];
	form.upgradesAllowed = true;
	form.upgradeUntilQualityId = 'q0';
	return {
		form,
		onChange: (next: MediaProfileForm) => {
			Object.assign(form, next);
		}
	};
}

async function choose(field: string, name: string) {
	await page.getByLabelText(field, { exact: true }).click();
	await page.getByRole('option', { name, exact: true }).click();
}

describe('Media profile settings', () => {
	it('edits and removes a custom format score using its name', async () => {
		const props = profile();
		mountAction(MediaProfileCustomFormatScores, {
			...props,
			customFormats: [{ name: 'HDR', id: 'hdr' }] as CustomFormat[]
		});
		const add = page.getByRole('button', { name: 'Add score' });
		await expect.element(add).toBeDisabled();
		await choose('Custom format, Select custom format', 'HDR');
		await add.click();
		expect(props.form.customFormatScores).toEqual([{ customFormatId: 'hdr', score: 0 }]);
		const score = page.getByLabelText('Score for HDR');
		await score.fill('-5');
		expect(props.form.customFormatScores[0].score).toBe(-5);
		await score.fill('');
		expect(props.form.customFormatScores[0].score).toBe(0);
		const remove = page.getByRole('button', { name: 'Remove custom format HDR' });
		remove.element().focus();
		await userEvent.keyboard('{Enter}');
		expect(props.form.customFormatScores).toEqual([]);
	});

	it('preserves selected qualities across groups and clears a removed upgrade cutoff', async () => {
		const props = profile();
		mountAction(MediaProfileQualitySelector, { ...props, qualities, loading: false, error: '' });
		const group = page.getByRole('region', { name: '1080p' });
		await group.getByRole('button', { name: 'Select', exact: true }).click();
		expect(props.form.qualityIds).toEqual(['q0', 'q1']);
		expect(props.form.upgradeUntilQualityId).toBe('q0');
		await page.getByRole('checkbox', { name: 'WEB-720p' }).click();
		await group.getByRole('button', { name: 'Clear' }).click();
		expect(props.form.qualityIds).toEqual(['q2']);
		expect(props.form.upgradeUntilQualityId).toBeUndefined();
		await page.getByRole('button', { name: 'Select all' }).click();
		expect(props.form.qualityIds).toEqual(['q0', 'q1', 'q2']);
		await page.getByRole('checkbox', { name: 'WEB-720p' }).click();
		expect(props.form.qualityIds).toEqual(['q0', 'q1']);
	});

	it('uses only selected quality names in the cutoff and disables it when upgrades are off', async () => {
		const props = profile();
		props.form.qualityIds = ['q0', 'q1'];
		mountAction(MediaProfileRules, { ...props, qualities });
		await page.getByLabelText('Name', { exact: true }).fill('Living room');
		await choose('Target container', 'MP4');
		await choose('Upgrade until', 'Bluray-1080p');
		await page.getByLabelText('Minimum custom format score').fill('40');
		await page.getByLabelText('Minimum score increment').fill('10');
		expect(props.form).toMatchObject({
			name: 'Living room',
			finalContainer: 'mp4',
			upgradeUntilQualityId: 'q1',
			minimumCustomFormatScore: 40,
			minimumCustomFormatScoreIncrement: 10
		});
		await page.getByRole('checkbox', { name: /Allow replacing/ }).click();
		await expect.element(page.getByLabelText('Upgrade until', { exact: true })).toBeDisabled();
	});
});
