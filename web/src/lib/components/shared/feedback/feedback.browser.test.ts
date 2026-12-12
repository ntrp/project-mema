import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '../actions/actionTestHarness';
import ProfilePage from '$lib/components/profile/ProfilePage.svelte';
import NoticeStack from '$lib/components/settings/shared/NoticeStack.svelte';
import Choice from '../fields/Choice.svelte';
import AddButton from '../actions/AddButton.svelte';
import '../../../../styles.css';

describe('Shared controls in context', () => {
	it('announces profile errors and allows a retry', async () => {
		const onRetry = vi.fn();
		mountAction(ProfilePage, {
			saving: false,
			loading: true,
			errorMessage: 'Not connected',
			onSave: vi.fn(),
			onRetry
		});
		await expect.element(page.getByRole('status')).toHaveTextContent('Loading profile');
		await expect.element(page.getByRole('alert')).toHaveTextContent('Not connected');
		await page.getByRole('button', { name: 'Retry' }).click();
		expect(onRetry).toHaveBeenCalledOnce();
	});

	it('preserves the entered name on disabled actions', async () => {
		mountAction(AddButton, { label: 'Add profile', disabled: true });
		await expect.element(page.getByRole('button', { name: 'Add profile' })).toBeDisabled();
	});

	it('selects by keyboard, skips unavailable values and reports the data value', async () => {
		const onValueChange = vi.fn();
		mountAction(Choice, {
			label: 'Quality',
			options: [
				'Automatic',
				{ label: 'Standard', value: 'sd', disabled: true },
				{ label: 'High', value: 'hd' }
			],
			value: 'Automatic',
			onValueChange
		});
		const choice = page.getByRole('button', { name: 'Quality' });
		choice.element().focus();
		await userEvent.keyboard('{Enter}');
		await expect
			.element(page.getByRole('option', { name: 'Standard' }))
			.toHaveAttribute('aria-disabled', 'true');
		await userEvent.keyboard('{End}{Enter}');
		expect(onValueChange).toHaveBeenCalledWith('hd');
		await expect.element(choice).toHaveTextContent('High');
		await expect.element(choice).toHaveAccessibleName('Quality, High');
	});

	it('keeps a notice visible during keyboard review and resumes dismissal on blur', async () => {
		const onDismiss = vi.fn();
		mountAction(NoticeStack, { message: 'Saved', errorMessage: '', onDismiss });
		const notice = page.getByRole('button', { name: 'Saved' });
		const progress = () => document.querySelector('.notice-progress');
		expect(progress()).toBeTruthy();
		notice.element().focus();
		await vi.waitFor(() => expect(progress()).toBeNull());
		notice.element().blur();
		await vi.waitFor(() => expect(progress()).toBeTruthy());
		await notice.click();
		expect(onDismiss).toHaveBeenCalledOnce();
	});
});
