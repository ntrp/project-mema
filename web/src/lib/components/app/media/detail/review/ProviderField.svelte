<script lang="ts">
	import ConfirmActionButton from '$lib/components/shared/ConfirmActionButton.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { imageUrl } from '../mediaDetail';
	import { sourceChoice, sourceName, type Field, type Save } from './review';

	interface Props {
		row: Field;
		choose?: Save;
	}

	let { row, choose }: Props = $props();
	const aliases = $derived(row.field === 'aliases');
	const artwork = $derived(row.field === 'posterPath' || row.field === 'backdropPath');
</script>

<section aria-label={row.label} class="min-w-0 overflow-hidden rounded-xl border bg-card">
	<div class="grid min-w-0 gap-1 bg-muted/50 px-3 py-2">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<h3 class="min-w-0 font-semibold wrap-anywhere">{row.label}</h3>
			{#if row.conflict}<Badge variant="outline">Conflict</Badge>{/if}
		</div>
		{#if row.effectiveValue}
			<p class="text-xs wrap-anywhere text-muted-foreground">
				Current value · <bdi>{row.effectiveValue}</bdi>
			</p>
		{/if}
	</div>
	<ul class="divide-y">
		{#each row.values as value, index (`${value.mappingId ?? value.providerName}-${index}`)}
			{@const source = sourceName(value)}
			{@const selection = sourceChoice(row, value)}
			<li class="flex flex-wrap items-center gap-3 px-3 py-2.5">
				{#if artwork}
					<img
						src={imageUrl(value.value, 'w342')}
						alt=""
						loading="lazy"
						referrerpolicy="no-referrer"
						class="h-16 w-16 rounded bg-muted object-contain"
					/>
				{/if}
				<div class="grid min-w-0 flex-1 basis-36 gap-0.5">
					{#if row.field === 'canonical'}
						<bdi class="font-medium wrap-anywhere">{source}</bdi>
					{:else}
						<p class="text-xs wrap-anywhere text-muted-foreground">{source}</p>
						<bdi class="font-medium wrap-anywhere">{value.value}</bdi>
					{/if}
				</div>
				{#if aliases}
					<Badge variant={value.selected ? 'secondary' : 'outline'}>
						{value.selected ? 'Enabled' : 'Disabled'}
					</Badge>
				{:else if value.mappingId && row.selectedMappingId === value.mappingId}
					<Badge>Library choice</Badge>
				{:else if value.selected}
					<Badge variant="secondary">Current</Badge>
				{/if}
				{#if choose && selection}
					<ConfirmActionButton
						label={`Use ${source} for ${row.label}`}
						title={`Change ${row.label}?`}
						description={`Use ${source} for this field across the library? The original sources will be preserved.`}
						confirmLabel="Use source"
						confirmingLabel="Saving…"
						size="sm"
						variant="outline"
						onConfirm={() => choose?.(selection)}
					>
						Use source
					</ConfirmActionButton>
				{/if}
			</li>
		{/each}
	</ul>
</section>
