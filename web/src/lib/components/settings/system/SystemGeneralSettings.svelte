<script lang="ts">
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import { onMount } from 'svelte';
	import { Button } from '$lib/components/ui/button';
	import { Card } from '$lib/components/ui/card';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import { createEventSettingsResource } from '$lib/features/settings/resources/systemGeneral.svelte';
	import SystemLogFileGeneralSettings from './logs/SystemLogFileGeneralSettings.svelte';

	let retentionDays = $state(7);
	const resource = createEventSettingsResource();
	const loading = $derived(resource.query.isPending || resource.query.isFetching);
	const saving = $derived(resource.save.isPending);
	let errorMessage = $state('');
	let message = $state('');

	onMount(() => {
		void load();
	});

	async function load() {
		errorMessage = '';
		try {
			const { data: eventSettings } = await resource.query.refetch();
			if (!eventSettings) return;
			retentionDays = eventSettings.retentionDays;
		} catch (error) {
			errorMessage = error instanceof Error ? error.message : 'Could not load general settings';
		} finally {
			/* query owns loading state */
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		errorMessage = '';
		message = '';
		try {
			retentionDays = (await resource.save.mutateAsync({ retentionDays })).retentionDays;
			message = 'General settings saved';
		} catch (error) {
			errorMessage = error instanceof Error ? error.message : 'Could not save general settings';
		} finally {
			/* mutation owns saving state */
		}
	}
</script>

<PageHeading eyebrow="Settings" title="General" titleId="settings-title" />

<Card class="gap-4 p-5" aria-label="General">
	<SectionHeading>
		{#snippet actions()}
			<Button type="button" variant="outline" size="sm" disabled={loading} onclick={load}>
				Refresh
			</Button>
		{/snippet}
	</SectionHeading>

	{#if errorMessage}
		<Notice>{errorMessage}</Notice>
	{/if}
	{#if message}
		<p class="m-0 text-sm leading-6 text-muted-foreground">{message}</p>
	{/if}

	<form class="grid gap-4 sm:grid-cols-2" onsubmit={save}>
		<div class="space-y-2">
			<Label for="event-retention-days">Event retention days</Label>
			<Input id="event-retention-days" type="number" min="1" max="365" bind:value={retentionDays} />
		</div>
		<div class="flex items-end justify-end">
			<Button type="submit" disabled={saving}>{saving ? 'Saving' : 'Save settings'}</Button>
		</div>
	</form>

	<SystemLogFileGeneralSettings />
</Card>
