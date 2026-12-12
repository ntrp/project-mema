<script lang="ts">
	import { useQueryClient } from '@tanstack/svelte-query';
	import { Button } from '$lib/components/ui/button';
	import ConfirmActionButton from '$lib/components/shared/ConfirmActionButton.svelte';
	import { mediaRatingProvider } from '../../detail/mediaDetail';
	import {
		formatNumber,
		effectiveSource,
		type EpisodeNumbers,
		type NumberInput
	} from './episodeNumbers';
	import { changeOverride } from './numberingApi';
	import NumberingEditor from './NumberingEditor.svelte';

	let { numbers, canManage }: { numbers: EpisodeNumbers; canManage: boolean } = $props();
	const cache = useQueryClient();
	let editing = $state(false);
	let saving = $state(false);
	let error = $state('');
	const action = $derived(numbers.local ? 'Edit override' : 'Add override');

	function toggleEditor(open: boolean) {
		if (saving) return;
		editing = open;
		error = '';
	}

	async function save(value?: NumberInput) {
		if (saving || !canManage) return;
		saving = true;
		error = '';
		try {
			await changeOverride(cache, numbers.path, value);
			editing = false;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'Could not update episode numbering.';
		} finally {
			saving = false;
		}
	}
</script>

<section
	aria-label={`Numbering for ${numbers.label}`}
	class="mb-3 flex min-w-0 flex-wrap items-center justify-between gap-3 rounded-xl border bg-muted/30 p-3 text-sm"
>
	<div class="grid min-w-0 flex-1 basis-56 gap-1 wrap-anywhere">
		<p class="font-semibold">
			Effective · {formatNumber(numbers.effective ?? numbers.library)}
			<span class="font-normal text-muted-foreground">({effectiveSource(numbers.effective)})</span>
		</p>
		{#each numbers.providers as fact (fact.id)}
			<p class="text-muted-foreground">
				{mediaRatingProvider(fact.providerName)} · {formatNumber(fact)}
			</p>
		{:else}
			<p class="text-muted-foreground">No provider numbers recorded.</p>
		{/each}
		{#if numbers.local}
			{#if numbers.effective?.source !== 'local'}<p>
					Saved override · {formatNumber(numbers.local)}
				</p>{/if}
			{#if numbers.local.note}<p class="whitespace-pre-wrap text-muted-foreground">
					Note · <bdi>{numbers.local.note}</bdi>
				</p>{/if}
			{#if !numbers.manual}<p>Inactive until the series uses manual numbering.</p>{/if}
		{/if}
		{#if error && !editing}<p role="alert" class="text-destructive">{error}</p>{/if}
	</div>
	{#if canManage}
		<div class="flex flex-wrap gap-2">
			<Button
				size="sm"
				variant="outline"
				aria-label={`${action} for ${numbers.label}`}
				disabled={saving}
				onclick={() => toggleEditor(true)}>{action}</Button
			>
			{#if numbers.local}
				<ConfirmActionButton
					label={`Clear override for ${numbers.label}`}
					title="Clear numbering override?"
					description={`Remove the saved number and note for ${numbers.label}? Provider numbers will be preserved.`}
					confirmLabel="Clear override"
					confirmingLabel="Clearing…"
					size="sm"
					disabled={saving}
					onConfirm={() => save()}>Clear</ConfirmActionButton
				>
			{/if}
		</div>
		{#if editing}
			<NumberingEditor {numbers} {saving} {error} {save} close={() => toggleEditor(false)} />
		{/if}
	{/if}
</section>
