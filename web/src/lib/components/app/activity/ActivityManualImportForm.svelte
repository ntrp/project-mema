<script lang="ts">
	import { untrack } from 'svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import type { DownloadActivity, ManualImportRequest, ImportMode } from '$lib/settings/types';
	import { initialManualImportForm, manualImportRequestFromForm } from './activityManualImportForm';

	interface Props {
		activity: DownloadActivity;
		importing: boolean;
		error?: string;
		onImport: (_request: ManualImportRequest) => void;
		onClose: () => void;
	}
	let { activity, importing, error, onImport, onClose }: Props = $props();
	const id = $props.id();
	let form = $state(untrack(() => initialManualImportForm(activity)));
	const modes = [
		{ value: 'hardlink', label: 'Hardlink' },
		{ value: 'copy', label: 'Copy' },
		{ value: 'move', label: 'Move' }
	];
	const details = [
		['releaseGroup', 'Release group'],
		['edition', 'Edition'],
		['quality', 'Quality'],
		['languagesText', 'Languages']
	] as const;

	function submit(event: SubmitEvent) {
		event.preventDefault();
		if (!importing) onImport(manualImportRequestFromForm(form));
	}
</script>

<div class="mb-4 grid gap-1">
	<p class="text-xs font-semibold uppercase text-muted-foreground">Manual import</p>
	<p class="text-sm wrap-anywhere text-muted-foreground">{activity.releaseTitle}</p>
</div>

<form class="grid min-w-0 gap-4 md:grid-cols-2" onsubmit={submit} aria-busy={importing}>
	<div class="grid min-w-0 gap-2 md:col-span-2">
		<Label for="{id}-source">Source path</Label>
		<Input
			id="{id}-source"
			bind:value={form.sourcePath}
			required
			placeholder="/downloads/release/file.mkv"
		/>
	</div>
	<div class="grid min-w-0 gap-2">
		<Label for="{id}-mode">Import mode</Label>
		<Choice
			id="{id}-mode"
			label="Import mode"
			options={modes}
			value={form.importMode}
			onValueChange={(value) => (form.importMode = value as ImportMode)}
		/>
	</div>
	<div class="grid min-w-0 gap-2">
		<Label for="{id}-target">Target filename override</Label>
		<Input
			id="{id}-target"
			bind:value={form.targetFileName}
			placeholder="Leave empty to build from params"
		/>
	</div>
	<div class="grid min-w-0 gap-2">
		<Label for="{id}-title">{activity.mediaType === 'serie' ? 'Series' : 'Movie'}</Label>
		<Input id="{id}-title" bind:value={form.movieTitle} />
	</div>
	<div class="grid min-w-0 gap-2">
		<Label for="{id}-year">Year</Label>
		<Input id="{id}-year" bind:value={form.year} min="0" type="number" />
	</div>
	{#if activity.mediaType === 'serie'}
		<div class="grid min-w-0 gap-2">
			<Label for="{id}-season">Season</Label>
			<Input id="{id}-season" bind:value={form.seasonNumber} min="0" type="number" required />
		</div>
		<div class="grid min-w-0 gap-2">
			<Label for="{id}-episode">Episode</Label>
			<Input id="{id}-episode" bind:value={form.episodeNumber} min="0" type="number" required />
		</div>
		<div class="grid min-w-0 gap-2 md:col-span-2">
			<Label for="{id}-episode-title">Episode title</Label>
			<Input id="{id}-episode-title" bind:value={form.episodeTitle} />
		</div>
	{/if}
	{#each details as [key, label] (key)}
		<div class="grid min-w-0 gap-2">
			<Label for="{id}-{key}">{label}</Label>
			<Input
				id="{id}-{key}"
				bind:value={form[key]}
				placeholder={key === 'languagesText' ? 'English, German' : undefined}
			/>
		</div>
	{/each}
	{#if error}<Notice class="md:col-span-2">{error}</Notice>{/if}
	<div class="flex flex-wrap justify-end gap-3 md:col-span-2">
		<Button variant="outline" onclick={onClose}>Cancel</Button>
		<Button type="submit" disabled={importing}>{importing ? 'Importing' : 'Import'}</Button>
	</div>
</form>
