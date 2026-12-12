<script lang="ts">
	import { onMount } from 'svelte';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import { Card } from '$lib/components/ui/card';
	import { Label } from '$lib/components/ui/label';
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import { Input } from '$lib/components/ui/input';
	import type {
		MediaAdvancedSearchRequest,
		MediaSearchGroup,
		MediaSearchResult,
		MetadataProvider
	} from '$lib/settings/types';
	import AdvancedSearchResults from './AdvancedSearchResults.svelte';

	type SearchTarget = 'all' | 'movie' | 'series' | 'people';

	interface Props {
		initialQuery: string;
		metadataProviders: MetadataProvider[];
		groups: MediaSearchGroup[];
		searching: boolean;
		addingKey?: string;
		actionLabel: string;
		onSearch: (_request: MediaAdvancedSearchRequest) => void | Promise<void>;
		onAdd: (_candidate: MediaSearchResult) => void;
	}

	let {
		initialQuery,
		metadataProviders,
		groups,
		searching,
		addingKey,
		actionLabel,
		onSearch,
		onAdd
	}: Props = $props();

	const id = $props.id();
	let submitted = $state(false);
	let query = $state('');
	let target = $state<SearchTarget>('all');
	let year = $state('');
	let selectedProviderIds = $state<string[]>([]);

	const targetOptions: { value: SearchTarget; label: string }[] = [
		{ value: 'all', label: 'All' },
		{ value: 'movie', label: 'Movies' },
		{ value: 'series', label: 'Series' },
		{ value: 'people', label: 'People' }
	];
	const enabledProviders = $derived(metadataProviders.filter((provider) => provider.enabled));
	const resultCount = $derived(
		groups.reduce((count, group) => count + group.results.length + (group.people?.length ?? 0), 0)
	);
	const includeMedia = $derived(target !== 'people');
	const includePeople = $derived(target === 'all' || target === 'people');

	onMount(() => {
		query = initialQuery;
		selectedProviderIds = enabledProviders.map((provider) => provider.id);
	});

	function toggleProvider(id: string) {
		selectedProviderIds = selectedProviderIds.includes(id)
			? selectedProviderIds.filter((providerId) => providerId !== id)
			: [...selectedProviderIds, id];
	}

	function submit(event: SubmitEvent) {
		event.preventDefault();
		if (searching || !query.trim()) return;
		submitted = true;
		void submitSearch();
	}

	async function submitSearch() {
		const parsedYear = Number.parseInt(year, 10);
		const request: MediaAdvancedSearchRequest = {
			query: query.trim(),
			type: target === 'movie' ? 'movie' : target === 'series' ? 'serie' : undefined,
			includeMedia,
			includePeople,
			year: includeMedia && Number.isFinite(parsedYear) ? parsedYear : undefined,
			providerIds: selectedProviderIds.length > 0 ? selectedProviderIds : undefined,
			limit: 30
		};
		await onSearch(request);
	}
</script>

<section class="grid min-w-0 gap-5" aria-labelledby="{id}-heading">
	<PageHeading eyebrow="Search" title="Advanced search" titleId="{id}-heading" class="mb-0" />
	<Card class="p-5">
		<form class="grid min-w-0 gap-4 md:grid-cols-[minmax(0,1fr)_11rem_8rem]" onsubmit={submit}>
			<div class="grid min-w-0 gap-2">
				<Label for="{id}-query">Title or person name</Label>
				<Input
					id="{id}-query"
					bind:value={query}
					placeholder="Title or person name"
					autocomplete="off"
				/>
			</div>
			<div class="grid min-w-0 gap-2">
				<Label for="{id}-target">Search in</Label>
				<Choice
					id="{id}-target"
					label="Search in"
					value={target}
					options={targetOptions}
					onValueChange={(value) => (target = value as SearchTarget)}
				/>
			</div>
			<div class="grid min-w-0 gap-2">
				<Label for="{id}-year">Year</Label>
				<Input
					id="{id}-year"
					bind:value={year}
					inputmode="numeric"
					placeholder="Optional"
					disabled={!includeMedia}
				/>
			</div>
			<fieldset class="min-w-0 md:col-span-3">
				<legend class="mb-2 font-medium">Metadata providers</legend>
				{#if enabledProviders.length}
					<div class="flex flex-wrap gap-4">
						{#each enabledProviders as provider (provider.id)}
							<Label class="min-h-7"
								><Checkbox
									checked={selectedProviderIds.includes(provider.id)}
									onCheckedChange={() => toggleProvider(provider.id)}
								/>{provider.name}</Label
							>
						{/each}
					</div>
				{:else}
					<Notice tone="info">No enabled metadata providers are configured.</Notice>
				{/if}
			</fieldset>
			<div class="flex items-center gap-3 md:col-span-3">
				<Button type="submit" disabled={searching || !query.trim()} aria-busy={searching}>
					{#if searching}<InlineSpinner label="Searching" />{:else}Search{/if}
				</Button>
				<span role="status" class="text-sm text-muted-foreground"
					>{resultCount} {resultCount === 1 ? 'result' : 'results'}</span
				>
			</div>
		</form>
	</Card>
	{#if submitted && !searching && !resultCount}
		<EmptyState title="No results" description="Try a different title, year or provider." />
	{:else}
		<AdvancedSearchResults {groups} {addingKey} {actionLabel} {onAdd} />
	{/if}
</section>
