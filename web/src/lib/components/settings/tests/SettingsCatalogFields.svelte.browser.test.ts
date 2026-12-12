import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction, mountComponent } from '$lib/components/shared/actions/actionTestHarness';
import { tag, subtitleProvider } from '$lib/components/rendered/appShellTestValues';
import { emptyIndexerForm } from '$lib/settings/forms';
import CustomFormatImportModal from '../custom-formats/CustomFormatImportModal.svelte';
import CustomFormatTestParsingModal from '../custom-formats/CustomFormatTestParsingModal.svelte';
import IndexerDynamicField from '../indexers/IndexerDynamicField.svelte';
import IndexerScopeFields from '../indexers/IndexerScopeFields.svelte';
import SubtitleProviderCard from '../subtitles/SubtitleProviderCard.svelte';

const parse = vi.hoisted(() => vi.fn());
vi.mock('$lib/settings/api', () => ({ testCustomFormatParsing: parse }));

describe('Custom format dialogs', () => {
	it('reports malformed input, previews a sample, and leaves failed imports open for retry', async () => {
		const onClose = vi.fn();
		const onImport = vi
			.fn()
			.mockRejectedValueOnce(new Error('Name taken'))
			.mockResolvedValue(undefined);
		mountAction(CustomFormatImportModal, { onImport, onClose });
		const submit = page.getByRole('button', { name: 'Import', exact: true });
		await expect.element(submit).toBeDisabled();
		await page.getByRole('textbox').fill('{');
		await expect.element(page.getByRole('alert')).toBeVisible();
		await page.getByRole('button', { name: 'Use sample' }).click();
		await expect.element(page.getByText('DSNP', { exact: true })).toBeVisible();
		await submit.click();
		await expect.element(page.getByRole('alert')).toHaveTextContent('Name taken');
		expect(onClose).not.toHaveBeenCalled();
		await submit.click();
		expect(onImport).toHaveBeenLastCalledWith(
			expect.objectContaining({ name: 'DSNP', includeSpecs: expect.any(Array) })
		);
		expect(onClose).toHaveBeenCalledOnce();
	});
	it('parses only the latest title and clears its results from the keyboard', async () => {
		parse.mockResolvedValue({
			release: { movieTitle: 'Arrival' },
			quality: { quality: 'WEB-DL' },
			details: { releaseType: 'movie' },
			languages: ['English'],
			matchedCustomFormats: []
		});
		mountAction(CustomFormatTestParsingModal, { onClose: vi.fn() });
		const field = page.getByLabelText('Release title');
		await field.fill('Arr');
		await field.fill('  Arrival.2016  ');
		await expect.element(page.getByText('Arrival', { exact: true })).toBeVisible();
		expect(parse).toHaveBeenCalledExactlyOnceWith('Arrival.2016');
		page.getByRole('button', { name: 'Clear file name' }).element().focus();
		await userEvent.keyboard('{Enter}');
		await expect.element(field).toHaveValue('');
		await expect.element(page.getByText('Enter a release title in the input above')).toBeVisible();
	});
});

describe('Provider configuration', () => {
	it('displays numeric units and warnings, accepts fractional values, and preserves a cleared field', async () => {
		const onValueChange = vi.fn();
		mountAction(IndexerDynamicField, {
			field: {
				type: 'number',
				label: 'Delay',
				name: 'delay',
				advanced: false,
				isFloat: true,
				unit: 'seconds',
				helpTextWarning: 'May slow searches',
				helpLink: 'https://example.test/help'
			},
			value: null,
			onValueChange
		});
		const field = page.getByLabelText('Delay (seconds)');
		await expect.element(page.getByRole('status')).toHaveTextContent('May slow searches');
		await field.fill('1.25');
		expect(onValueChange).toHaveBeenLastCalledWith(1.25);
		await field.fill('');
		expect(onValueChange).toHaveBeenLastCalledWith('');
	});
	it('uses the provider option ID for a labelled choice', async () => {
		const onValueChange = vi.fn();
		mountAction(IndexerDynamicField, {
			field: {
				name: 'mode',
				label: 'Search mode',
				advanced: false,
				type: 'select',
				selectOptions: [
					{ value: 'auto', name: 'Automatic' },
					{ value: 'manual', name: 'Manual' }
				]
			},
			value: 'auto',
			onValueChange
		});
		await page.getByLabelText('Search mode').click();
		await page.getByRole('option', { name: 'Manual' }).click();
		expect(onValueChange).toHaveBeenCalledWith('manual');
	});
	it('turns the string value of an enabled setting into a boolean when toggled', async () => {
		const onValueChange = vi.fn();
		mountAction(IndexerDynamicField, {
			field: { type: 'checkbox', name: 'rss', label: 'RSS updates', advanced: false },
			value: 'true',
			onValueChange
		});
		const toggle = page.getByRole('switch', { name: 'RSS updates' });
		await expect.element(toggle).toHaveAttribute('aria-checked', 'true');
		await toggle.click();
		expect(onValueChange).toHaveBeenCalledWith(false);
	});

	it('keeps at least one media scope while permitting tags to be cleared', async () => {
		const form = $state(emptyIndexerForm());
		form.mediaTypeScopes = ['movie'];
		form.tagScopes = [];
		mountComponent(IndexerScopeFields, { form, tags: [tag({ name: 'Family' })] });
		const movies = page.getByRole('checkbox', { name: 'Movies' });
		await movies.click();
		expect(form.mediaTypeScopes).toEqual(['movie']);
		await page.getByRole('checkbox', { name: 'Series' }).click();
		await movies.click();
		expect(form.mediaTypeScopes).toEqual(['serie']);
		const family = page.getByRole('checkbox', { name: 'Family' });
		await family.click();
		expect(form.tagScopes).toEqual(['Family']);
		await family.click();
		expect(form.tagScopes).toEqual([]);
	});
	it('saves edited credentials separately and asks for confirmation before removing a provider', async () => {
		const onSave = vi.fn(),
			onTest = vi.fn(),
			onDelete = vi.fn();
		const provider = subtitleProvider();
		mountAction(SubtitleProviderCard, { provider, onSave, onTest, onDelete });
		await page.getByRole('button', { name: 'Test', exact: true }).click();
		expect(onTest).toHaveBeenCalledWith(provider.id);
		await page.getByLabelText('API key').fill('api-value');
		await page.getByLabelText('Password').fill('pass-value');
		await page.getByLabelText('Priority').fill('25');
		await page.getByRole('checkbox', { name: 'Enabled' }).click();
		await page.getByRole('button', { name: 'Save' }).click();
		expect(onSave).toHaveBeenCalledWith(
			expect.objectContaining({
				apiKey: 'api-value',
				password: 'pass-value',
				priority: 25,
				enabled: false
			})
		);
		await page.getByRole('button', { name: 'Delete OpenSubtitles' }).click();
		expect(onDelete).not.toHaveBeenCalled();
		await page.getByRole('button', { name: 'Delete provider' }).click();
		expect(onDelete).toHaveBeenCalledWith(provider.id);
	});
});
