import { mount, unmount, type Component } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { emptyMediaProfileForm } from '$lib/settings/forms';
import MediaProfileVideoTarget from '$lib/components/settings/profiles/MediaProfileVideoTarget.svelte';
import MediaProfileLanguageSelector from '$lib/components/settings/profiles/MediaProfileLanguageSelector.svelte';
import MediaProfileSubtitleSelector from '$lib/components/settings/profiles/MediaProfileSubtitleSelector.svelte';
import ReleaseOverrideDetailsStep from '$lib/components/app/media/release-override/ReleaseOverrideDetailsStep.svelte';
import RenderWithTooltip from '$lib/components/rendered/RenderWithTooltip.svelte';

const languages = [
	['EN', 'English'],
	['DE', 'German']
].map(([code, displayName]) => ({
	code,
	displayName,
	aliases: [],
	createdAt: '',
	updatedAt: ''
}));

const target = document.createElement('div');
let instance: ReturnType<typeof mount>;

afterEach(async () => {
	await unmount(instance);
	target.remove();
});

async function select(label: string, name: string) {
	await page.getByRole('button', { name: label, exact: true }).click();
	await page.getByRole('menuitemcheckbox', { name, exact: true }).click();
	await userEvent.keyboard('{Escape}');
}

describe('media multi-selects', () => {
	it('routes each selection to the corresponding video target', async () => {
		const onChange = vi.fn();
		document.body.append(target);
		instance = mount(MediaProfileVideoTarget, {
			target,
			props: {
				form: emptyMediaProfileForm(),
				qualities: [],
				loadingQualities: false,
				qualityError: '',
				onChange
			}
		});
		for (const [label, name, key, value] of [
			['Video codec', 'AV1', 'codecs', 'av1'],
			['HDR', 'HDR10', 'hdrFormats', 'hdr10'],
			['Pixel format', 'YUV 4:2:0 10-bit', 'pixelFormats', 'yuv420p10le']
		]) {
			await select(label, name);
			expect(onChange.mock.lastCall?.[0].videoTarget[key]).toEqual([value]);
		}
	});

	it.each([
		['Target channels', '5.1', 'audioTargets', 'targetChannels', '5.1'],
		['Format', 'WebVTT', 'subtitleTargets', 'formats', 'vtt']
	])(
		'identifies the language for %s and changes only the chosen row',
		async (label, name, key, field, value) => {
			const onChange = vi.fn();
			const targets = languages.map(({ code }) => ({ languageId: code, score: 0 }));
			const form = { ...emptyMediaProfileForm(), [key]: targets };
			const props = { form, languages, onChange };
			document.body.append(target);
			instance =
				key === 'audioTargets'
					? mount(MediaProfileLanguageSelector, { target, props })
					: mount(MediaProfileSubtitleSelector, { target, props });
			await select(label + ' for German (DE)', name);
			expect(onChange.mock.lastCall?.[0][key]).toEqual([
				targets[0],
				{ ...targets[1], [field]: [value] }
			]);
		}
	);

	it('preserves selected subtitle formats when adding another format', async () => {
		const onChange = vi.fn();
		const subtitleTargets = [{ languageId: 'EN', score: 5, formats: ['subrip'] }];
		document.body.append(target);
		instance = mount(MediaProfileSubtitleSelector, {
			target,
			props: {
				form: { ...emptyMediaProfileForm(), subtitleMode: 'embedded', subtitleTargets },
				languages,
				onChange
			}
		});
		await select('Format for English (EN)', 'WebVTT');
		expect(onChange.mock.lastCall?.[0].subtitleTargets).toEqual([
			{ ...subtitleTargets[0], formats: ['subrip', 'vtt'] }
		]);
	});

	it('keeps language codes in release choices and submits their display names', async () => {
		const onConfirm = vi.fn();
		document.body.append(target);
		instance = mount(RenderWithTooltip, {
			target,
			props: {
				component: ReleaseOverrideDetailsStep as unknown as Component<Record<string, unknown>>,
				componentProps: {
					item: { type: 'movie', title: 'Solar' },
					release: { title: 'Solar', match: { languages: ['English'] } },
					languages,
					qualityOptions: [],
					onBack: vi.fn(),
					onConfirm
				}
			}
		});
		await select('Languages', 'German (DE)');
		await page.getByRole('button', { name: 'Grab with override' }).click();
		expect(onConfirm.mock.lastCall?.[3].languages).toEqual(['English', 'German']);
	});
});
