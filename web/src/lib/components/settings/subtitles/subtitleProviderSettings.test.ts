import { render } from 'svelte/server';
import { describe, expect, it, vi } from 'vitest';

import {
	matchesAny,
	runtimeLabel,
	runtimeVariant,
	textMatchRank,
	unique
} from './catalog/subtitleProviderCatalogFilters';
import SubtitleProviderCatalogPicker from './catalog/SubtitleProviderCatalogPicker.svelte';
import SubtitleProviderForm from './form/SubtitleProviderForm.svelte';
import SubtitleProviderSettings from './SubtitleProviderSettings.svelte';
import { subtitleProvider } from '$lib/components/rendered/appShellTestValues';
import { renderWithTooltip } from '$lib/components/rendered/renderHelpers';
import { emptySubtitleProviderForm } from '$lib/settings/forms';
import type { SubtitleProviderCatalogEntry } from '$lib/settings/types';

const openSubtitlesEntry: SubtitleProviderCatalogEntry = {
	key: 'opensubtitlescom',
	displayName: 'OpenSubtitles.com',
	provenanceCommit: 'e54edd769b7062280118a14aa0fef3808829714d',
	runtimeStatus: 'supported',
	runtimeMessage: 'Runtime supported through the OpenSubtitles.com HTTP API.',
	mediaTypes: ['movie', 'serie'],
	dependencies: {},
	outboundPolicy: {},
	fields: [
		{ key: 'baseUrl', label: 'Base URL', type: 'text', required: true, persisted: true },
		{ key: 'username', label: 'Username', type: 'text', persisted: true },
		{ key: 'apiKey', label: 'API key', type: 'password', secret: true, persisted: true },
		{ key: 'password', label: 'Password', type: 'password', secret: true, persisted: true }
	]
};

const whisperEntry: SubtitleProviderCatalogEntry = {
	key: 'whisperai',
	displayName: 'Whisper',
	runtimeStatus: 'unsupported',
	runtimeMessage: 'Requires a reviewed local Whisper service integration before runtime use.',
	mediaTypes: ['movie', 'serie'],
	dependencies: { local_http_endpoint: true, anti_captcha: false },
	outboundPolicy: { allowLocalHosts: true },
	fields: []
};

describe('subtitle provider settings (SCN-SETTINGS-024)', () => {
	it('renders configured providers as a table without marking unsaved entries as testing', () => {
		const { body } = renderWithTooltip(SubtitleProviderSettings, {
			providers: [subtitleProvider()],
			onSave: vi.fn(),
			onDelete: vi.fn(),
			onTest: vi.fn(),
			onTestConfig: vi.fn(),
			testResults: {}
		});

		expect(body).toContain('Add subtitle provider');
		expect(body).toContain('OpenSubtitles');
		expect(body).toContain('Supported');
		expect(body).not.toContain('Testing');
	});

	it('shows catalog picker runtime states and dependencies', () => {
		const { body } = render(SubtitleProviderCatalogPicker, {
			props: { catalog: [openSubtitlesEntry, whisperEntry], onSelect: vi.fn() }
		});

		expect(body).toContain('OpenSubtitles.com');
		expect(body).toContain('Whisper');
		expect(body).toContain('Unsupported');
		expect(body).toContain('local http endpoint');
		expect(body).not.toContain('anti captcha');
		expect(body).toContain('aria-label="Subtitle provider catalog"');
	});

	it('keeps catalog-only and unsupported providers read-only and explains why', () => {
		const entry = { ...whisperEntry, runtimeStatus: 'catalog_only' as const };
		const { body } = render(SubtitleProviderCatalogPicker, {
			props: {
				catalog: [openSubtitlesEntry, entry, { ...whisperEntry, key: 'unavailable' }],
				onSelect: vi.fn()
			}
		});
		expect(body).toContain('Catalog only');
		expect(body).toContain(entry.runtimeMessage);
		expect(body.match(/aria-label="Configure [^"]*"/g)).toEqual([
			'aria-label="Configure OpenSubtitles.com"'
		]);
		expect(body.match(/Unavailable/g)).toHaveLength(2);
	});

	it('shows a disabled legacy row without offering runtime actions', () => {
		const { body } = renderWithTooltip(SubtitleProviderSettings, {
			providers: [
				subtitleProvider({
					name: 'Old Whisper',
					type: 'whisperai',
					catalogKey: 'whisperai',
					runtimeStatus: 'catalog_only',
					runtimeMessage: whisperEntry.runtimeMessage,
					enabled: true
				})
			],
			onSave: vi.fn(),
			onDelete: vi.fn(),
			onTest: vi.fn(),
			onTestConfig: vi.fn(),
			testResults: {}
		});
		expect(body).toContain(whisperEntry.runtimeMessage);
		expect(body).toContain('Disabled');
		expect(body).toContain('Unavailable');
		expect(body).not.toContain('Edit');
		expect(body).not.toContain('scenario-user');
	});

	it('does not solicit credentials for unavailable providers', () => {
		const entry = { ...openSubtitlesEntry, runtimeStatus: 'catalog_only' as const };
		const form = emptySubtitleProviderForm('opensubtitlescom', entry);
		const { body } = render(SubtitleProviderForm, {
			props: { form, entry, onSave: vi.fn(), onCancel: vi.fn(), onTest: vi.fn() }
		});
		expect(body).not.toContain('type="password"');
		expect(body).toMatch(/<button[^>]*type="submit"[^>]*disabled/);
		expect(body).toContain('downloads are unavailable');
	});

	it('does not render saved subtitle provider secret values in dynamic fields', () => {
		const form = emptySubtitleProviderForm('opensubtitlescom', openSubtitlesEntry);
		form.apiKeySet = true;
		form.passwordSet = true;
		form.secretFieldsSet = ['apiKey', 'password'];
		const { body } = render(SubtitleProviderForm, {
			props: {
				form,
				entry: openSubtitlesEntry,
				onSave: vi.fn(),
				onCancel: vi.fn(),
				onTest: vi.fn()
			}
		});

		expect(body).toContain('Saved secret');
		expect(body).toContain('type="password"');
		expect(body).not.toContain('scenario-key');
		expect(body).not.toContain('scenario-password');
	});

	it('preserves mock subtitle provider rows in the form', () => {
		const entry = { ...openSubtitlesEntry, key: 'mock', displayName: 'Mock', fields: [] };
		const form = emptySubtitleProviderForm('mock', entry);
		form.mockSubtitles = [{ title: 'Scenario Movie', languageId: 'english', format: 'vtt' }];
		const { body } = render(SubtitleProviderForm, {
			props: { form, entry, onSave: vi.fn(), onCancel: vi.fn(), onTest: vi.fn() }
		});

		expect(body).toContain('value="Scenario Movie"');
		expect(body).toContain('value="english"');
		expect(body).toContain('VTT');
	});
});

describe('subtitle provider catalog filters', () => {
	it.each([
		['supported', 'Supported', 'success'],
		['catalog_only', 'Catalog only', 'pending'],
		['unsupported', 'Unsupported', 'destructive']
	] as const)(
		'uses the same label and badge meaning for %s providers',
		(status, label, variant) => {
			expect(runtimeLabel(status)).toBe(label);
			expect(runtimeVariant(status)).toBe(variant);
		}
	);

	it('sorts distinct requirements and treats an empty selection as unrestricted', () => {
		expect(unique(['ffmpeg', '', 'archive', 'ffmpeg'])).toEqual(['archive', 'ffmpeg']);
		expect(matchesAny([], 'Unsupported')).toBe(true);
		const selection = ['Supported', 'Catalog only'];
		expect(matchesAny(selection, 'Catalog only')).toBe(true);
		expect(matchesAny(selection, 'Unsupported')).toBe(false);
	});

	it('ranks the earliest match across the display name, key and runtime message', () => {
		const fields = ['OpenSubtitles.com', 'opensubtitlescom', 'Subtitles service'];
		expect(textMatchRank('  SUBTITLES ', fields)).toBe(0);
		expect(textMatchRank('titles', fields)).toBe(3);
		expect(textMatchRank('   ', fields)).toBe(0);
		expect(textMatchRank('Whisper', fields)).toBe(-1);
	});
});
