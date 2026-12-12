import PencilIcon from '@lucide/svelte/icons/pencil';
import TrashIcon from '@lucide/svelte/icons/trash-2';
import type { ComponentProps } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from './actionTestHarness';
import IconButton from './IconButton.svelte';

function renderAction(props: ComponentProps<typeof IconButton>) {
	mountAction(IconButton, props);
}

describe('IconButton', () => {
	it('exposes an accessible name, a keyboard tooltip and a single click action', async () => {
		const onclick = vi.fn();
		renderAction({ icon: PencilIcon, label: 'Edit Movies', tooltip: 'Edit profile', onclick });

		const button = page.getByRole('button', { name: 'Edit Movies' }).element();
		expect(button.querySelector('svg')?.getAttribute('aria-hidden')).toBe('true');
		expect(button.hasAttribute('title')).toBe(false);
		await userEvent.keyboard('{Tab}');
		expect(document.activeElement).toBe(button);
		await expect.element(page.getByRole('tooltip')).toHaveTextContent('Edit profile');
		expect(button.getAttribute('aria-describedby')).toBe(page.getByRole('tooltip').element().id);
		await userEvent.keyboard('{Enter}');
		expect(onclick).toHaveBeenCalledOnce();
		await expect.element(page.getByRole('tooltip')).not.toBeInTheDocument();
		expect(document.activeElement).toBe(button);
	});

	it('provides a native link and uses its label for the default tooltip', async () => {
		renderAction({ icon: PencilIcon, label: 'Edit Movies', href: '/settings/profiles/movies' });
		const link = page.getByRole('link', { name: 'Edit Movies' }).element();
		expect(link.getAttribute('href')).toBe('/settings/profiles/movies');
		await userEvent.keyboard('{Tab}');
		expect(document.activeElement).toBe(link);
		await expect.element(page.getByRole('tooltip')).toHaveTextContent('Edit Movies');
		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByRole('tooltip')).not.toBeInTheDocument();
	});

	it('keeps disabled actions out of the tab order and suppresses activation', () => {
		const onclick = vi.fn();
		renderAction({ icon: PencilIcon, label: 'Edit Movies', disabled: true, onclick });
		const button = page.getByRole('button', { name: 'Edit Movies' }).element();
		if (!(button instanceof globalThis.HTMLButtonElement)) throw new Error('Missing native button');
		button.focus();
		button.click();
		expect(document.activeElement).not.toBe(button);
		expect(onclick).not.toHaveBeenCalled();
	});

	it('only runs a destructive action after confirmation', async () => {
		const onclick = vi.fn();
		renderAction({
			icon: TrashIcon,
			label: 'Delete Movies',
			variant: 'destructive',
			confirm: { title: 'Delete profile', description: 'Remove Movies?' },
			onclick
		});
		const trigger = page.getByRole('button', { name: 'Delete Movies' });
		await userEvent.keyboard('{Tab}');
		await expect.element(trigger).toHaveFocus();
		await userEvent.keyboard('{Enter}');
		await expect.element(page.getByRole('button', { name: 'Cancel' })).toHaveFocus();
		const dialog = page.getByRole('dialog', { name: 'Delete profile' });
		await expect.element(dialog).toHaveTextContent('Remove Movies?');
		await userEvent.keyboard('{Escape}');
		await expect.element(dialog).not.toBeInTheDocument();
		await expect.element(trigger).toHaveFocus();
		expect(onclick).not.toHaveBeenCalled();

		await userEvent.keyboard('{Enter}');
		await expect.element(page.getByRole('button', { name: 'Cancel' })).toHaveFocus();
		await dialog.getByRole('button', { name: 'Delete', exact: true }).click();
		expect(onclick).toHaveBeenCalledOnce();
		await expect.element(dialog).not.toBeInTheDocument();
		await expect.element(trigger).toHaveFocus();
	});
});
