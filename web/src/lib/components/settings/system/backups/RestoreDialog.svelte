<script lang="ts">
	import { resolve } from '$app/paths';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { Input } from '$lib/components/ui/input';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import BackupSummary from './BackupSummary.svelte';
	import {
		failureMessage,
		passphraseError,
		previewBackup,
		restoreBackup,
		type BackupPreview
	} from './api';

	let files = $state<globalThis.FileList>();
	let passphrase = $state('');
	let preview = $state<BackupPreview>();
	let confirm = $state('');
	let error = $state('');
	let busy = $state(false);
	let restored = $state(false);
	const locked = $derived(busy || restored);

	function reset() {
		files = undefined;
		passphrase = '';
		preview = undefined;
		confirm = '';
		error = '';
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		const file = files?.[0];
		if (!file || locked || (preview && !preview.canRestore)) return;
		error = passphraseError(passphrase);
		if (error) return;
		busy = true;
		try {
			if (!preview) {
				preview = await previewBackup(file, passphrase);
				if (!preview.canRestore) passphrase = '';
			} else if (confirm === 'RESTORE') {
				await restoreBackup(file, passphrase, preview.digest, confirm);
				reset();
				restored = true;
			}
		} catch (cause) {
			error = failureMessage(cause);
			confirm = '';
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Content
	class="max-h-[90dvh] gap-4 overflow-y-auto sm:max-w-lg"
	showCloseButton={!locked}
	escapeKeydownBehavior={locked ? 'ignore' : 'close'}
	interactOutsideBehavior={locked ? 'ignore' : 'close'}
>
	<Dialog.Header class="min-w-0">
		<Dialog.Title class="text-xl">
			{restored ? 'Backup restored' : preview ? 'Backup preview' : 'Restore backup'}
		</Dialog.Title>
		<Dialog.Description>
			{#if restored}
				All sessions have ended. Restart Mema to apply restored logging and DLNA settings. Sign in
				with an administrator account from the backup.
			{:else if preview}
				<span class="wrap-anywhere">{files?.[0]?.name}</span> · Your installation is unchanged.
			{:else}
				Select a trusted encrypted .mema file up to 128 MiB. Previewing checks the backup without
				changing your installation.
			{/if}
		</Dialog.Description>
	</Dialog.Header>
	{#if restored}
		<Dialog.Footer>
			<Button href={resolve('/')} data-sveltekit-reload>Sign in</Button>
		</Dialog.Footer>
	{:else}
		<form class="grid min-w-0 gap-4" onsubmit={submit} aria-busy={busy}>
			{#if preview}
				<BackupSummary {preview} />
				{#if preview.canRestore}
					<p class="rounded-md border border-destructive/30 bg-destructive/5 p-3">
						Restoring replaces the temporary administrator and settings and ends all sessions.
						Integrations may resume immediately. Keep media files at their original paths. Confirm
						within 15 minutes.
					</p>
					<label class="grid gap-1.5 font-medium">
						Type RESTORE to confirm
						<Input
							autocomplete="off"
							spellcheck={false}
							bind:value={confirm}
							disabled={busy}
							required
						/>
					</label>
				{:else}
					<p role="status" class="rounded-md bg-muted p-3">
						This installation already has data. Restore on a fresh installation immediately after
						creating the temporary administrator, before changing settings or adding folders.
					</p>
				{/if}
			{:else}
				<label class="grid min-w-0 gap-1.5 font-medium">
					Backup file
					<Input type="file" accept=".mema" bind:files disabled={busy} required />
				</label>
				<label class="grid gap-1.5 font-medium">
					Backup passphrase
					<Input
						type="password"
						autocomplete="off"
						bind:value={passphrase}
						disabled={busy}
						required
					/>
				</label>
			{/if}
			{#if error}<p role="alert" class="text-destructive">{error}</p>{/if}
			{#if busy}
				<div role="status">
					<InlineSpinner label={preview ? 'Restoring backup…' : 'Checking backup…'} />
				</div>
			{/if}
			<Dialog.Footer>
				{#if preview}
					<Button onclick={reset} variant="outline" disabled={busy}>Choose another file</Button>
				{/if}
				<Dialog.Close disabled={busy}>
					{#snippet child({ props })}
						<Button {...props} variant="outline"
							>{preview && !preview.canRestore ? 'Done' : 'Cancel'}</Button
						>
					{/snippet}
				</Dialog.Close>
				{#if !preview}
					<Button type="submit" disabled={busy || !files?.length || !passphrase}
						>Preview backup</Button
					>
				{:else if preview.canRestore}
					<Button type="submit" variant="destructive" disabled={busy || confirm !== 'RESTORE'}>
						Restore now
					</Button>
				{/if}
			</Dialog.Footer>
		</form>
	{/if}
</Dialog.Content>
