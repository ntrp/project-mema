import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import AppNav from '$lib/components/app/navigation/AppNav.svelte';
import MetadataDetailArea from '$lib/components/app/media/metadata/MetadataDetailArea.svelte';
import ProfileAvatarPreview from '$lib/components/profile/ProfileAvatarPreview.svelte';
import RenderWithSidebar from '$lib/components/rendered/RenderWithSidebar.svelte';
import StyleGuide from '../StyleGuide.svelte';
import '../../../../styles.css';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));

afterEach(() => {
	vi.clearAllMocks();
});

describe('Style guide integration', () => {
	it('links to the guide from the development menu', async () => {
		mountAction(
			AppNav,
			{
				searchQuery: '',
				groups: [],
				loading: false,
				onSearch: vi.fn(),
				onSelect: vi.fn(),
				onAdvancedSearch: vi.fn(),
				onProfile: vi.fn(),
				onLogout: vi.fn()
			},
			RenderWithSidebar
		);
		await page.getByRole('button', { name: 'User menu' }).click();
		await page.getByRole('menuitem', { name: 'Style guide' }).click();
		expect(goto).toHaveBeenCalledWith('/style-guide');
	});

	it('preserves metadata when the shared add button is used in the app', async () => {
		const onAdd = vi.fn();
		const detail = {
			title: 'Moon Valley',
			type: 'movie' as const,
			externalProvider: 'local',
			externalId: 'moon',
			year: 2025
		};
		mountAction(MetadataDetailArea, { detail, actionLabel: 'Add movie', loading: false, onAdd });
		await page.getByRole('button', { name: 'Add movie' }).click();
		expect(onAdd).toHaveBeenCalledWith(expect.objectContaining(detail));
	});

	it('exposes an avatar as a named image even when it uses a fallback initial', () => {
		mountAction(ProfileAvatarPreview, { name: '', username: 'alex', pictureUrl: '' });
		expect(page.getByRole('img', { name: 'Profile picture preview' }).element().textContent).toBe(
			'A'
		);
	});

	it('renders provided avatar artwork inside a single named image', () => {
		const pictureUrl = 'data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg"/>';
		mountAction(ProfileAvatarPreview, { name: 'Alex', username: 'alex', pictureUrl });
		const avatar = page.getByRole('img', { name: 'Profile picture preview' });
		expect(avatar.element().querySelector('img')?.getAttribute('src')).toBe(pictureUrl);
	});

	it('retries and cancels a sample download and confirms deletion', async () => {
		mountAction(StyleGuide, { example: 'progress' });
		const button = (name: string) => page.getByRole('button', { name, exact: true });
		button('Retry Moon Valley').element().focus();
		await userEvent.keyboard('{Enter}');
		await expect
			.element(page.getByRole('progressbar', { name: 'Download progress' }))
			.toHaveAttribute('aria-valuenow', '64');
		await expect.element(page.getByText('Moon Valley · downloading')).toHaveFocus();
		await button('Cancel Moon Valley').click();
		await button('Delete Moon Valley').click();
		await button('Delete activity').click();
		await expect.element(page.getByText('Moon Valley · removed')).toHaveFocus();
		await button('Reset').click();
		await button('Manual import Moon Valley').click();
		await expect.element(page.getByText('Moon Valley · completed')).toBeVisible();
	});

	it('uses keyboard navigation with sample suggestions without opening app routes', async () => {
		mountAction(StyleGuide, { example: 'navigation' });
		const search = page.getByRole('combobox', { name: 'Search' });
		await search.fill('moon');
		await userEvent.keyboard('{ArrowDown}{Enter}');
		await expect.element(page.getByText('Selected Moon Valley')).toBeVisible();
		await userEvent.keyboard('{Enter}');
		await expect.element(page.getByText('Advanced search for Moon Valley')).toBeVisible();
		expect(goto).not.toHaveBeenCalled();
	});
});
