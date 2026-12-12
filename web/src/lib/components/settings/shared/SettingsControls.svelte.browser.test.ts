import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { emptyMediaProfileForm, emptySubtitleProviderForm } from '$lib/settings/forms';
import type { CustomFormat, DLNARendererProfile } from '$lib/settings/types';
import AuthPanel from '../AuthPanel.svelte';
import CustomFormatCard from '../custom-formats/CustomFormatCard.svelte';
import DLNASettingsForm from '../dlna/DLNASettingsForm.svelte';
import { createDLNASettingsForm } from '../dlna/dlnaSettingsFormState';
import MediaProfileDecisionSettings from '../profiles/MediaProfileDecisionSettings.svelte';
import MockSubtitleRows from '../subtitles/MockSubtitleRows.svelte';
import SubtitleProviderDynamicField from '../subtitles/form/SubtitleProviderDynamicField.svelte';

async function choose(field: string, label: string) {
	await page.getByLabelText(field).click();
	await page.getByRole('option', { name: label }).click();
}

describe('Settings controls', () => {
	it('reveals and conceals the login password without submitting the form', async () => {
		const onLogin = vi.fn((event: SubmitEvent) => event.preventDefault());
		mountAction(AuthPanel, { username: 'test', password: '', onLogin });
		const password = page.getByLabelText('Password');
		await password.fill('example');
		await page.getByRole('button', { name: 'Show secret' }).click();
		await expect.element(password).toHaveAttribute('type', 'text');
		await expect.element(password).toHaveValue('example');
		await page.getByRole('button', { name: 'Hide secret' }).click();
		await expect.element(password).toHaveAttribute('type', 'password');
		expect(onLogin).not.toHaveBeenCalled();
		await page.getByRole('button', { name: 'Log in' }).click();
		expect(onLogin).toHaveBeenCalledOnce();
	});
	it('keeps focus on the same disclosure control when showing and hiding overflow conditions', async () => {
		const format = {
			id: 'format',
			name: 'WEB',
			includeInRenameTemplate: false,
			createdAt: '',
			updatedAt: '',
			excludeSpecs: [],
			includeSpecs: Array.from({ length: 7 }, (_, i) => ({
				id: String(i),
				name: 'Source ' + i,
				type: 'source',
				value: 'WEB',
				required: true
			}))
		} as CustomFormat;
		mountAction(CustomFormatCard, { format, onDelete: vi.fn(), onEdit: vi.fn(), deleting: false });
		const button = page.getByRole('button', { name: 'Show 1 more specs for WEB' }).element();
		button.focus();
		await userEvent.keyboard('{Enter}');
		await expect.element(page.getByText('Source 6')).toBeVisible();
		expect(document.activeElement).toBe(button);
		expect(button.getAttribute('aria-expanded')).toBe('true');
		await userEvent.keyboard('{Enter}');
		expect(button.getAttribute('aria-expanded')).toBe('false');
		expect(page.getByText('Source 6').query()).toBeNull();
	});
	it('updates the correct rule for each labelled profile preference', async () => {
		const onChange = vi.fn();
		mountAction(MediaProfileDecisionSettings, { form: emptyMediaProfileForm(), onChange });
		await choose('Preferred protocol', 'Prefer Usenet');
		expect(onChange).toHaveBeenCalledWith(expect.objectContaining({ preferredProtocol: 'usenet' }));
		await choose('Series pack preference', 'Prefer episodes');
		expect(onChange).toHaveBeenLastCalledWith(
			expect.objectContaining({ seriesPackPreference: 'preferEpisodes' })
		);
	});
	it('stores the renderer ID when selecting by its friendly name', async () => {
		let form = $state(createDLNASettingsForm());
		mountAction(DLNASettingsForm, {
			get form() {
				return form;
			},
			set form(value) {
				form = value;
			},
			allowedText: '',
			profiles: [{ id: 'custom', name: 'TV' }] as DLNARendererProfile[],
			onEnabledChange: vi.fn(),
			onSave: vi.fn()
		});
		await choose('Default renderer profile', 'TV');
		await expect.poll(() => form.defaultRendererProfile).toBe('custom');
	});
	it('preserves neighbouring mock subtitle rows when editing and removing a row', async () => {
		const rows = [
			{ title: 'One', languageId: 'english', format: 'subrip' },
			{ title: 'Two', languageId: 'german', format: 'subrip' }
		];
		const onChange = vi.fn();
		mountAction(MockSubtitleRows, { rows, onChange });
		await choose('Mock subtitle format 2', 'VTT');
		expect(onChange).toHaveBeenCalledWith([rows[0], { ...rows[1], format: 'vtt' }]);
		await page.getByLabelText('Mock subtitle title 2').fill('Edited');
		expect(onChange).toHaveBeenLastCalledWith([rows[0], { ...rows[1], title: 'Edited' }]);
		await page.getByRole('button', { name: 'Remove mock subtitle Two' }).click();
		expect(onChange).toHaveBeenLastCalledWith([rows[0]]);
		await page.getByRole('button', { name: 'Add row to mock subtitles' }).click();
		expect(onChange).toHaveBeenLastCalledWith([...rows, expect.objectContaining({ title: '' })]);
	});
	it('updates dynamically supplied subtitle provider settings by key', async () => {
		const onChange = vi.fn();
		const form = emptySubtitleProviderForm();
		mountAction(SubtitleProviderDynamicField, {
			field: {
				type: 'select',
				key: 'language',
				label: 'Language',
				persisted: true,
				options: ['EN', 'DE']
			},
			form,
			onChange
		});
		await choose('Language', 'DE');
		expect(onChange).toHaveBeenCalledWith({
			...form,
			settings: { ...form.settings, language: { stringValue: 'DE' } }
		});
	});
	it('trims provider language lists and preserves the other settings', async () => {
		const onChange = vi.fn();
		const form = emptySubtitleProviderForm();
		mountAction(SubtitleProviderDynamicField, {
			field: { type: 'chips', key: 'languages', label: 'Language filters', persisted: true },
			form,
			onChange
		});
		await page.getByLabelText('Language filters').fill(' eng, fra , , ger');
		expect(onChange).toHaveBeenLastCalledWith({
			...form,
			settings: { ...form.settings, languages: { stringValues: ['eng', 'fra', 'ger'] } }
		});
	});

	it('keeps a legacy provider URL in sync with its dynamic field', async () => {
		const onChange = vi.fn();
		const form = emptySubtitleProviderForm();
		const url = 'https://subtitles.test';
		mountAction(SubtitleProviderDynamicField, {
			field: { type: 'text', key: 'baseUrl', label: 'Base URL', persisted: true },
			form,
			onChange
		});
		await page.getByLabelText('Base URL').fill(url);
		expect(onChange).toHaveBeenLastCalledWith({
			...form,
			baseUrl: url,
			settings: { ...form.settings, baseUrl: { stringValue: url } }
		});
	});

	it('marks a stored subtitle credential for removal only when cleared', async () => {
		const onChange = vi.fn();
		const form = {
			...emptySubtitleProviderForm(),
			apiKeySet: true,
			secretSettings: { apiKey: 'example' }
		};
		mountAction(SubtitleProviderDynamicField, {
			field: { type: 'password', key: 'apiKey', label: 'API key', persisted: true, secret: true },
			form,
			onChange
		});
		const input = page.getByLabelText('API key');
		expect(input.element().closest('label')).toBeNull();
		expect(
			page.getByRole('button', { name: 'Show secret' }).element().getAttribute('aria-controls')
		).toBe(input.element().id);
		await input.fill('');
		expect(onChange).toHaveBeenCalledWith(
			expect.objectContaining({ apiKey: '', clearSecretFields: ['apiKey'] })
		);
	});
});
