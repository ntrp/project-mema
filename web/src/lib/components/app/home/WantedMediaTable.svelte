<script lang="ts">
	import SearchIcon from '@lucide/svelte/icons/search';
	import UserIcon from '@lucide/svelte/icons/user';
	import { resolve } from '$app/paths';
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import MediaFileSearchModal from '$lib/components/app/media/files/MediaFileSearchModal.svelte';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import { Card } from '$lib/components/ui/card';
	import * as Table from '$lib/components/ui/table';

	import { releaseSearchQuery } from '$lib/components/app/media/release-search/releaseSearchQuery';
	import { Badge } from '$lib/components/ui/badge';
	import { wantedDisplayRows } from '$lib/components/app/home/wanted/wantedRows';
	import type {
		Language,
		MediaItem,
		ReleaseCandidate,
		ReleaseOverrideDetails
	} from '$lib/settings/types';

	interface Props {
		items: MediaItem[];
		languages: Language[];
		searchingItemId?: string;
		grabbingKey?: string;
		canManage: boolean;
		onFindReleases: (_item: MediaItem, _query?: string) => void;
		onGrabRelease: (
			_item: MediaItem,
			_release: ReleaseCandidate,
			_overrideMatch?: boolean,
			_details?: ReleaseOverrideDetails
		) => void;
	}

	let {
		items,
		languages,
		searchingItemId,
		grabbingKey,
		canManage,
		onFindReleases,
		onGrabRelease
	}: Props = $props();
	let manualSearchItem = $state<MediaItem | undefined>();
	const rows = $derived(wantedDisplayRows(items));
	const kindLabels = { media: 'Media', target: 'Target', custom_format_upgrade: 'Upgrade' };

	function monitorLabel(item: MediaItem) {
		if (!item.monitored || item.monitorMode === 'none') {
			return 'None';
		}
		return item.monitorMode === 'collection' ? 'Entire collection' : 'This media only';
	}
</script>

<PageHeading eyebrow="Library" title="Wanted" titleId="home-title" />

{#if rows.length}
	<Card class="overflow-hidden p-0">
		<Table.Root class="wanted-table" aria-label="Wanted media">
			<Table.Header>
				<Table.Row>
					<Table.Head>Kind</Table.Head>
					<Table.Head>Title</Table.Head>
					<Table.Head>Context</Table.Head>
					<Table.Head>State</Table.Head>
					<Table.Head>Monitor</Table.Head>
					<Table.Head>Profile</Table.Head>
					<Table.Head>Operation</Table.Head>
					{#if canManage}<Table.Head class="text-right">Actions</Table.Head>{/if}
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#each rows as row (row.key)}
					<Table.Row>
						<Table.Cell
							><Badge variant={row.kind === 'media' ? 'destructive' : 'secondary'}
								>{kindLabels[row.kind]}</Badge
							></Table.Cell
						>
						<Table.Cell>
							<a
								class="rounded-sm font-medium hover:underline focus-visible:outline-2 focus-visible:outline-ring"
								href={row.item.type === 'movie'
									? resolve('/movies/[id]', { id: row.item.id })
									: resolve('/series/[id]', { id: row.item.id })}
							>
								{row.title}
							</a>
						</Table.Cell>
						<Table.Cell>{row.context}</Table.Cell>
						<Table.Cell>{row.state}</Table.Cell>
						<Table.Cell>{monitorLabel(row.item)}</Table.Cell>
						<Table.Cell>{row.item.qualityProfileName ?? '-'}</Table.Cell>
						<Table.Cell>{row.operation ?? row.item.minimumAvailability}</Table.Cell>
						{#if canManage}
							<Table.Cell class="text-right">
								<div class="flex items-center justify-end gap-2">
									<IconButton
										icon={SearchIcon}
										label={`Automatic search ${row.item.title}`}
										tooltip="Automatic search"
										disabled={searchingItemId === row.item.id}
										onclick={() => onFindReleases(row.item, releaseSearchQuery(row.item))}
									/>
									<IconButton
										icon={UserIcon}
										label={`Manual search ${row.item.title}`}
										tooltip="Manual search"
										disabled={searchingItemId === row.item.id}
										onclick={() => (manualSearchItem = row.item)}
									/>
								</div>
							</Table.Cell>
						{/if}
					</Table.Row>
				{/each}
			</Table.Body>
		</Table.Root>
	</Card>
{:else}
	<EmptyState title="No missing media." />
{/if}

{#if manualSearchItem}
	<MediaFileSearchModal
		item={manualSearchItem}
		{languages}
		searchContext={{ type: 'title' }}
		{grabbingKey}
		{canManage}
		onGrab={onGrabRelease}
		onClose={() => (manualSearchItem = undefined)}
	/>
{/if}
