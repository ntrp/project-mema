<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import * as Table from '$lib/components/ui/table';
	import { Badge } from '$lib/components/ui/badge';
	import {
		categoryBadges,
		privacyBadgeClass,
		protocolBadgeClass
	} from '$lib/components/settings/indexers/indexerCatalogPresentation';
	import { flattenCategories, privacyLabel } from './indexerCatalogFilters';
	import IndexerCatalogSupportIcons from './IndexerCatalogSupportIcons.svelte';
	import type { IndexerCatalogEntry } from '$lib/settings/types';

	interface Props {
		entries: IndexerCatalogEntry[];
		hasMore?: boolean;
		onEndReached?: () => void;
		onSelect: (_entry: IndexerCatalogEntry) => void;
	}

	let { entries, hasMore = false, onEndReached, onSelect }: Props = $props();
	let requested = $state.raw<IndexerCatalogEntry[]>();

	function requestMore() {
		if (!hasMore || requested === entries) return;
		requested = entries;
		onEndReached?.();
	}

	function handleScroll(event: Event) {
		const target = event.currentTarget as HTMLDivElement;
		if (target.scrollTop + target.clientHeight >= target.scrollHeight - 160) {
			requestMore();
		}
	}

	function observeEnd(sentinel: HTMLTableRowElement) {
		const observer = new IntersectionObserver(
			(observed) => {
				if (observed.some((entry) => entry.isIntersecting)) {
					requestMore();
				}
			},
			{ root: sentinel.closest('[data-catalog-scroll]'), rootMargin: '160px' }
		);
		observer.observe(sentinel);
		return () => observer.disconnect();
	}
</script>

<div
	data-catalog-scroll
	data-testid="indexer-catalog-table"
	class="max-h-[min(560px,calc(100vh-300px))] overflow-auto rounded-md border border-border"
	onscroll={handleScroll}
>
	<Table.Root containerClass="overflow-visible" aria-label="Indexer catalog" class="min-w-215">
		<Table.Header
			class="sticky top-0 z-10 bg-card text-left text-xs font-extrabold text-muted-foreground"
		>
			<Table.Row>
				<Table.Head class="w-px px-3 py-2">Protocol</Table.Head>
				<Table.Head class="w-px px-3 py-2">Name</Table.Head>
				<Table.Head class="px-3 py-2">Description</Table.Head>
				<Table.Head class="w-px px-3 py-2">Privacy</Table.Head>
				<Table.Head class="w-px px-3 py-2">Language</Table.Head>
				<Table.Head class="w-px px-3 py-2">Supports</Table.Head>
				<Table.Head class="w-px px-3 py-2">Categories</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each entries as entry (entry.definitionId)}
				<Table.Row class="cursor-pointer focus-within:bg-muted" onclick={() => onSelect(entry)}>
					<Table.Cell class="w-px px-3 py-2">
						<Badge variant="outline" class={protocolBadgeClass(entry.protocol)}
							>{entry.protocol}</Badge
						>
					</Table.Cell>
					<Table.Cell class="w-px px-3 py-2">
						<Button type="button" variant="link" class="h-auto p-0 font-bold">{entry.name}</Button>
					</Table.Cell>
					<Table.Cell class="px-3 py-2 whitespace-normal">
						<div class="line-clamp-2 text-xs text-muted-foreground">{entry.description}</div>
					</Table.Cell>
					<Table.Cell class="w-px px-3 py-2">
						<Badge variant="outline" class={'uppercase ' + privacyBadgeClass(entry.privacy)}
							>{privacyLabel(entry.privacy)}</Badge
						>
					</Table.Cell>
					<Table.Cell class="w-px px-3 py-2 whitespace-nowrap">{entry.language}</Table.Cell>
					<Table.Cell class="w-px px-3 py-2">
						<IndexerCatalogSupportIcons {entry} />
					</Table.Cell>
					<Table.Cell class="w-px px-3 py-2">
						<div class="flex max-w-72 flex-nowrap gap-1">
							{#each categoryBadges(entry, flattenCategories) as category (category.id)}
								<Badge variant="info">
									{category.name}
								</Badge>
							{/each}
						</div>
					</Table.Cell>
				</Table.Row>
			{:else}
				<Table.Row>
					<Table.Cell class="px-3 py-8 text-center text-muted-foreground" colspan={7}>
						No catalog indexers match the selected filters.
					</Table.Cell>
				</Table.Row>
			{/each}
			{#if hasMore}
				<Table.Row {@attach observeEnd} aria-hidden="true">
					<Table.Cell class="h-2 p-0" colspan={7}></Table.Cell>
				</Table.Row>
			{/if}
		</Table.Body>
	</Table.Root>
</div>
