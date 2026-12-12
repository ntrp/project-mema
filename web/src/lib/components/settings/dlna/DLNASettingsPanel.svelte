<script lang="ts">
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import RotateCwIcon from '@lucide/svelte/icons/rotate-cw';
	import { Button } from '$lib/components/ui/button';
	import * as Card from '$lib/components/ui/card';
	import ConfirmActionButton from '$lib/components/shared/ConfirmActionButton.svelte';
	import type { DLNASettingsRequest } from '$lib/settings/types';
	import { createDLNASettingsForm, allowedCidrsText } from './dlnaSettingsFormState';
	import { createDLNAResources } from './dlnaResources.svelte';
	import DLNADeviceProfilesPanel from './profiles/DLNADeviceProfilesPanel.svelte';
	import DLNASettingsForm from './DLNASettingsForm.svelte';

	let errorMessage = $state('');
	const resources = createDLNAResources();
	let message = $state('');

	const loading = $derived(resources.settings.isFetching);
	const saving = $derived(resources.updateSettings.isPending);
	const status = $derived(resources.settings.data?.status);

	let form = $derived(createDraft(resources.settings.data));
	let allowedText = $derived(allowedCidrsText(form.allowedCidrs));

	function createDraft(settings?: DLNASettingsRequest) {
		const draft = $state(createDLNASettingsForm(settings));
		return draft;
	}

	async function load() {
		errorMessage = '';
		try {
			const result = await resources.settings.refetch();
			syncSettings(result.data);
		} catch (error) {
			errorMessage = error instanceof Error ? error.message : 'Could not load DLNA settings';
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		await persistSettings('DLNA settings saved');
	}

	async function setEnabled(enabled: boolean) {
		const previous = form.enabled;
		form.enabled = enabled;
		if (!(await persistSettings(enabled ? 'DLNA enabled' : 'DLNA disabled'))) {
			form.enabled = previous;
		}
	}

	async function persistSettings(successMessage: string) {
		errorMessage = '';
		message = '';
		try {
			const saved = await resources.updateSettings.mutateAsync(normalizedForm());
			syncSettings(saved);
			message = successMessage;
			return true;
		} catch (error) {
			errorMessage = error instanceof Error ? error.message : 'Could not save DLNA settings';
			return false;
		}
	}

	async function restart() {
		errorMessage = '';
		message = '';
		try {
			await resources.restart.mutateAsync();
			message = 'DLNA restarted';
		} catch (error) {
			errorMessage = error instanceof Error ? error.message : 'Could not restart DLNA';
		}
	}

	function syncSettings(settings?: DLNASettingsRequest) {
		form = createDraft(settings);
		allowedText = allowedCidrsText(form.allowedCidrs);
	}

	function normalizedForm(): DLNASettingsRequest {
		return {
			...form,
			allowedCidrs: lines(allowedText),
			announceIntervalSeconds: Number(form.announceIntervalSeconds)
		};
	}

	function lines(value: string) {
		return value
			.split('\n')
			.map((line) => line.trim())
			.filter(Boolean);
	}
</script>

<div class="grid gap-6">
	<Card.Root aria-label="DLNA server configuration">
		<Card.Header class="border-b border-border">
			<Card.Title>Server</Card.Title>
			<Card.Action class="flex gap-2">
				<Button type="button" variant="secondary" size="sm" disabled={loading} onclick={load}>
					<RefreshCwIcon class={loading ? 'animate-spin' : ''} />
					Refresh
				</Button>
				<ConfirmActionButton
					label="Restart DLNA"
					title="Restart DLNA"
					description="Active DLNA discovery and subscriptions will be restarted."
					confirmLabel="Restart"
					confirmingLabel="Restarting"
					variant="outline"
					size="sm"
					disabled={loading || saving}
					tooltip="Restart DLNA"
					onConfirm={restart}
				>
					<RotateCwIcon />
					Restart
				</ConfirmActionButton>
			</Card.Action>
		</Card.Header>
		<Card.Content class="grid gap-5 pt-5">
			{#if errorMessage}
				<Notice>{errorMessage}</Notice>
			{/if}
			{#if message}
				<Notice tone="success">{message}</Notice>
			{/if}
			<DLNASettingsForm
				bind:form
				bind:allowedText
				availableInterfaces={status?.availableInterfaces ?? []}
				profiles={resources.profiles.data ?? []}
				{saving}
				onEnabledChange={setEnabled}
				onSave={save}
			/>
		</Card.Content>
	</Card.Root>
	<Card.Root aria-label="DLNA device profiles"
		><Card.Header class="border-b border-border"
			><Card.Title>Device Profiles</Card.Title>
		</Card.Header>
		<Card.Content class="grid gap-5 pt-5">
			<DLNADeviceProfilesPanel />
		</Card.Content>
	</Card.Root>
</div>
