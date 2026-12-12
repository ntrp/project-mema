<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import type { components } from '$lib/api/generated/schema';
	import { dependencyLabels, runtimeLabel, runtimeVariant } from './subtitleProviderCatalogFilters';
	type SubtitleProviderCatalogEntry = components['schemas']['SubtitleProviderCatalogEntry'];

	interface Props {
		entries: SubtitleProviderCatalogEntry[];
		onSelect: (_entry: SubtitleProviderCatalogEntry) => void;
	}

	let { entries, onSelect }: Props = $props();
</script>

<Table.Root
	containerClass="max-h-[min(560px,calc(100vh-300px))] overflow-auto rounded-md border border-border"
	aria-label="Subtitle provider catalog"
	class="min-w-190"
>
	<Table.Header
		class="sticky top-0 z-10 bg-card text-left text-xs font-extrabold text-muted-foreground"
	>
		<Table.Row>
			<Table.Head class="px-3 py-2">Provider</Table.Head>
			<Table.Head class="px-3 py-2">Support</Table.Head>
			<Table.Head class="px-3 py-2">Media</Table.Head>
			<Table.Head class="px-3 py-2">Requirements</Table.Head>
			<Table.Head class="w-px px-3 py-2">Action</Table.Head>
		</Table.Row>
	</Table.Header>
	<Table.Body>
		{#each entries as entry (entry.key)}
			<Table.Row>
				<Table.Cell class="px-3 py-2 whitespace-normal">
					<div class="font-bold text-foreground">{entry.displayName}</div>
					<div class="line-clamp-2 text-xs text-muted-foreground">{entry.runtimeMessage}</div>
				</Table.Cell>
				<Table.Cell class="px-3 py-2 whitespace-normal">
					<Badge variant={runtimeVariant(entry.runtimeStatus)}>
						{runtimeLabel(entry.runtimeStatus)}
					</Badge>
				</Table.Cell>
				<Table.Cell class="px-3 py-2 text-xs uppercase text-muted-foreground">
					{entry.mediaTypes.join(', ')}
				</Table.Cell>
				<Table.Cell class="px-3 py-2 whitespace-normal">
					<div class="flex flex-wrap gap-1">
						{#each dependencyLabels(entry) as label (label)}
							<Badge variant="info">
								{label}
							</Badge>
						{:else}
							<span class="text-xs text-muted-foreground">None</span>
						{/each}
					</div>
				</Table.Cell>
				<Table.Cell class="px-3 py-2 whitespace-normal">
					{#if entry.runtimeStatus === 'supported'}
						<Button
							type="button"
							size="sm"
							aria-label={`Configure ${entry.displayName}`}
							onclick={() => onSelect(entry)}>Configure</Button
						>
					{:else}
						<span class="text-xs text-muted-foreground">Unavailable</span>
					{/if}
				</Table.Cell>
			</Table.Row>
		{:else}
			<Table.Row>
				<Table.Cell class="px-3 py-8 text-center text-muted-foreground" colspan={5}>
					No subtitle providers match the selected filters.
				</Table.Cell>
			</Table.Row>
		{/each}
	</Table.Body>
</Table.Root>
