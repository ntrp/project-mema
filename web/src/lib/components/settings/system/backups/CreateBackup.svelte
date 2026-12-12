<script lang="ts">
	import { onMount } from 'svelte';
	import DownloadIcon from '@lucide/svelte/icons/download';
	import ShieldCheckIcon from '@lucide/svelte/icons/shield-check';
	import { Button } from '$lib/components/ui/button';
	import * as Card from '$lib/components/ui/card';
	import { Input } from '$lib/components/ui/input';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import { formatDateTime } from '$lib/settings/dateFormat';
	import {
		createBackup,
		downloadBackup,
		failureMessage,
		getJob,
		latestJob,
		passphraseError,
		type BackupJob
	} from './api';

	let passphrase = $state('');
	let repeat = $state('');
	let job = $state<BackupJob>();
	let error = $state('');
	let validationError = $state('');
	let checking = $state(true);
	let creating = $state(false);
	let downloading = $state(false);
	const busy = $derived(checking || creating || downloading || job?.status === 'running');
	const lifetime = new AbortController();
	let timer: number;

	onMount(() => {
		void refresh();
		return () => {
			lifetime.abort();
			window.clearTimeout(timer);
		};
	});

	function track(next?: BackupJob) {
		if (lifetime.signal.aborted) return;
		job = next;
		if (next?.status === 'running') {
			timer = window.setTimeout(() => void refresh(next.id), 1000);
		}
	}

	async function refresh(id?: string) {
		checking = true;
		error = '';
		try {
			track(await (id ? getJob(id, lifetime.signal) : latestJob(lifetime.signal)));
		} catch (cause) {
			job = undefined;
			error = failureMessage(cause);
		} finally {
			checking = false;
		}
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (busy) return;
		validationError =
			passphraseError(passphrase) || (repeat !== passphrase ? 'The passphrases do not match.' : '');
		if (validationError) return;
		error = '';
		creating = true;
		try {
			const pending = createBackup(passphrase);
			passphrase = repeat = '';
			track(await pending);
		} catch (cause) {
			error = failureMessage(cause);
		} finally {
			creating = false;
		}
	}

	async function download() {
		if (!job || busy) return;
		error = '';
		downloading = true;
		try {
			await downloadBackup(job);
		} catch (cause) {
			error = failureMessage(cause);
		} finally {
			downloading = false;
		}
	}
</script>

<Card.Root>
	<Card.Header>
		<h2 class="flex items-center gap-2 text-lg font-semibold">
			<ShieldCheckIcon class="size-5 text-primary" aria-hidden="true" />
			Create backup
		</h2>
		<Card.Description>
			Save users, settings, profiles and library records in an encrypted file. Back up media files
			and host configuration separately.
		</Card.Description>
	</Card.Header>
	<Card.Content class="grid gap-4">
		<form class="grid gap-4" onsubmit={submit}>
			<label class="grid gap-1.5 font-medium">
				Backup passphrase
				<Input
					type="password"
					autocomplete="new-password"
					bind:value={passphrase}
					disabled={busy}
					placeholder="At least 12 characters"
					required
				/>
			</label>
			<label class="grid gap-1.5 font-medium">
				Confirm passphrase
				<Input
					type="password"
					autocomplete="new-password"
					bind:value={repeat}
					disabled={busy}
					required
				/>
			</label>
			{#if validationError}<p role="alert" class="text-destructive">{validationError}</p>{/if}
			<Button class="justify-self-start" type="submit" disabled={busy}>Create backup</Button>
		</form>

		{#if creating || job?.status === 'running' || checking}
			<div role="status">
				<InlineSpinner
					label={creating || job ? 'Creating encrypted backup…' : 'Checking for backups…'}
				/>
			</div>
		{:else if job?.status === 'ready'}
			<div class="grid gap-3 border-t pt-4">
				<div role="status">
					<p class="font-medium">Backup ready · {formatDateTime(job.createdAt)}</p>
					<p class="text-muted-foreground">
						Download within 15 minutes, before creating another backup.
					</p>
				</div>
				<Button class="justify-self-start" variant="outline" onclick={download} disabled={busy}>
					<DownloadIcon aria-hidden="true" />{downloading ? 'Downloading…' : 'Download backup'}
				</Button>
			</div>
		{:else if job?.status === 'failed' && !error}
			<p role="alert" class="text-destructive">
				{job.message || 'Backup failed. Please try again.'}
			</p>
		{/if}
		{#if error}
			<div role="alert" class="grid justify-items-start gap-2">
				<p class="text-destructive">{error}</p>
				<Button size="sm" variant="outline" disabled={busy} onclick={() => refresh()}
					>Check status</Button
				>
			</div>
		{/if}
	</Card.Content>
</Card.Root>
