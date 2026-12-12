import { mount, tick, unmount, type Component } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';
import RenderWithTooltip from '$lib/components/rendered/RenderWithTooltip.svelte';
import { subtitleProvider } from '$lib/components/rendered/appShellTestValues';
import type { SubtitleProviderCatalogEntry } from '$lib/settings/types';
import SubtitleProviderSettings from './SubtitleProviderSettings.svelte';

const api = vi.hoisted(() => ({ listSubtitleProviderCatalog: vi.fn() }));
vi.mock('$lib/settings/api', () => api);
const target = document.createElement('div');
let mounted: ReturnType<typeof mount> | undefined;
const provider: SubtitleProviderCatalogEntry = {
	key: 'opensubtitlescom',
	displayName: 'OpenSubtitles.com',
	runtimeStatus: 'supported',
	runtimeMessage: 'Online provider',
	mediaTypes: ['movie'],
	dependencies: {},
	outboundPolicy: {},
	fields: []
};
const unavailable: SubtitleProviderCatalogEntry = {
	...provider,
	key: 'whisperai',
	displayName: 'Whisper',
	runtimeStatus: 'catalog_only',
	runtimeMessage: 'Audio extraction is unavailable.',
	dependencies: { ffmpeg: true }
};

afterEach(async () => {
	if (mounted) await unmount(mounted);
	mounted = undefined;
	target.remove();
	vi.resetAllMocks();
});

function button(label: string) {
	const node = [...document.querySelectorAll('button')].find(
		(item) => item.textContent?.trim() === label
	);
	if (!node) throw new Error(`Missing button ${label}`);
	return node;
}

async function setup() {
	const onSave = vi.fn();
	const onTest = vi.fn();
	const onTestConfig = vi.fn().mockResolvedValue({ success: true, message: 'Connected' });
	const providers = [
		subtitleProvider(),
		subtitleProvider({
			id: 'legacy',
			name: 'Legacy',
			type: 'whisperai',
			catalogKey: 'whisperai',
			runtimeStatus: 'catalog_only',
			runtimeMessage: unavailable.runtimeMessage
		})
	];
	document.body.append(target);
	mounted = mount(RenderWithTooltip, {
		target,
		props: {
			component: SubtitleProviderSettings as unknown as Component<Record<string, unknown>>,
			componentProps: {
				providers,
				onSave,
				onTest,
				onTestConfig,
				onDelete: vi.fn(),
				testResults: {}
			}
		}
	});
	await tick();
	return { onSave, onTest, onTestConfig };
}

describe('subtitle provider runtime controls', () => {
	it('only offers a form for supported catalog rows and validates the draft before saving', async () => {
		api.listSubtitleProviderCatalog.mockResolvedValue({ providers: [provider, unavailable] });
		const { onSave, onTestConfig } = await setup();
		await userEvent.click(button('Add subtitle provider'));
		await vi.waitFor(() => expect(document.body.textContent).toContain('OpenSubtitles.com'));
		await vi.waitFor(() => expect(button('Configure')).toBeDefined());
		const row = [...document.querySelectorAll('[role="dialog"] tr')].find((el) =>
			el.textContent?.includes('Whisper')
		);
		expect(row?.textContent).toContain(unavailable.runtimeMessage);
		expect(row?.querySelector('button')).toBeNull();
		await userEvent.click(button('Configure'));
		await tick();
		const name = document.querySelector<HTMLInputElement>('input[maxlength="120"]')!;
		name.value = 'Preferred';
		name.dispatchEvent(new Event('input', { bubbles: true }));
		await userEvent.click(document.getElementById('subtitle-provider-enabled')!);
		await tick();
		await userEvent.click(button('Test configuration'));
		await vi.waitFor(() => expect(onTestConfig).toHaveBeenCalledOnce());
		await userEvent.click(button('Save'));
		await vi.waitFor(() => expect(onSave).toHaveBeenCalledOnce());
		expect(onSave).toHaveBeenCalledWith(
			expect.objectContaining({ name: 'Preferred', type: 'opensubtitlescom', enabled: false })
		);
	});

	it('prevents stale legacy controls and keeps a failed draft open', async () => {
		api.listSubtitleProviderCatalog.mockResolvedValue({ providers: [provider, unavailable] });
		const { onTest, onSave, onTestConfig } = await setup();
		await vi.waitFor(() => expect(button('Edit').disabled).toBe(false));
		const legacy = target.querySelectorAll('tbody tr')[1];
		expect(legacy.textContent).toContain('Unavailable');
		expect(legacy.textContent).not.toContain('Edit');
		await userEvent.click(button('Test'));
		expect(onTest).toHaveBeenCalledWith('subtitle-1');
		await userEvent.click(button('Edit'));
		await vi.waitFor(() => expect(button('Save')).toBeDefined());
		onTestConfig.mockResolvedValue({ success: false, message: 'Check credentials' });
		await userEvent.click(button('Save'));
		await vi.waitFor(() => expect(onTestConfig).toHaveBeenCalledOnce());
		expect(onSave).not.toHaveBeenCalled();
		await userEvent.click(button('Cancel'));
		await tick();
		expect(document.querySelector('form')).toBeNull();
	});

	it('blocks editing without a catalog', async () => {
		api.listSubtitleProviderCatalog.mockRejectedValue(new Error('Catalog offline'));
		await setup();
		await vi.waitFor(() => expect(target.textContent).toContain('Catalog offline'));
		expect(button('Edit').disabled).toBe(true);
	});
});
