<script lang="ts">
	import { Label } from '$lib/components/ui/label';
	import { Input } from '$lib/components/ui/input';
	import MultiSelect from '$lib/components/shared/filters/MultiSelect.svelte';
	import IndexerCatalogTable from './IndexerCatalogTable.svelte';
	import {
		entryHasCategory,
		matchesAny,
		privacyLabel,
		textMatchRank,
		unique,
		uniqueCategories
	} from '$lib/components/settings/indexers/indexerCatalogFilters';
	import {
		privacyBadgeClass,
		protocolBadgeClass
	} from '$lib/components/settings/indexers/indexerCatalogPresentation';
	import type { IndexerCatalogEntry } from '$lib/settings/types';
	interface Props {
		catalog: IndexerCatalogEntry[];
		onSelect: (_entry: IndexerCatalogEntry) => void;
	}
	let { catalog, onSelect }: Props = $props();
	let protocolFilter = $state<string[]>([]);
	let languageFilter = $state<string[]>([]);
	let privacyFilter = $state<string[]>([]);
	let categoryFilter = $state<string[]>([]);
	let textFilter = $state('');

	const pageSize = 25;
	const protocols = $derived(
		unique(catalog.map((entry) => entry.protocol)).map((value) => ({
			value,
			label: value,
			class: protocolBadgeClass(value)
		}))
	);
	const languages = $derived(
		unique(catalog.map((entry) => entry.language)).map((value) => ({
			value,
			label: value,
			class: 'uppercase border-border bg-muted text-muted-foreground'
		}))
	);
	const privacy = $derived(
		unique(catalog.map((entry) => privacyLabel(entry.privacy))).map((value) => ({
			value,
			label: value,
			class: privacyBadgeClass(value)
		}))
	);
	const categories = $derived(
		uniqueCategories(catalog).map((category) => ({
			value: String(category.id),
			label: category.name,
			class: 'border-info/50 bg-info/10 text-info'
		}))
	);
	const filteredCatalog = $derived(filterCatalog());
	let visibleCount = $derived(Math.min(pageSize, filteredCatalog.length));
	const visibleCatalog = $derived(filteredCatalog.slice(0, visibleCount));

	function filterCatalog() {
		const query = textFilter.trim();
		const facetMatches = catalog.filter(matchesFacets);
		if (!query) return facetMatches;
		return facetMatches
			.map((entry) => ({ entry, rank: textMatchRank(query, [entry.name]) }))
			.filter(({ rank }) => rank >= 0)
			.sort(
				(left, right) => left.rank - right.rank || left.entry.name.localeCompare(right.entry.name)
			)
			.map(({ entry }) => entry);
	}

	function matchesFacets(entry: IndexerCatalogEntry) {
		return (
			matchesAny(protocolFilter, entry.protocol) &&
			matchesAny(languageFilter, entry.language) &&
			matchesAny(privacyFilter, privacyLabel(entry.privacy)) &&
			(categoryFilter.length === 0 ||
				categoryFilter.some((category) => entryHasCategory(entry, Number(category))))
		);
	}

	function loadMore() {
		if (visibleCount >= filteredCatalog.length) return;
		visibleCount = Math.min(visibleCount + pageSize, filteredCatalog.length);
	}
</script>

<div class="grid gap-4">
	<div class="grid gap-3 sm:grid-cols-4">
		<MultiSelect
			id="indexer-catalog-protocol-filter"
			label="Protocol"
			values={protocolFilter}
			options={protocols}
			placeholder="All protocols"
			onChange={(values) => (protocolFilter = values)}
		/>
		<MultiSelect
			id="indexer-catalog-language-filter"
			label="Language"
			values={languageFilter}
			options={languages}
			placeholder="All languages"
			onChange={(values) => (languageFilter = values)}
		/>
		<MultiSelect
			id="indexer-catalog-privacy-filter"
			label="Privacy"
			values={privacyFilter}
			options={privacy}
			placeholder="All privacy"
			onChange={(values) => (privacyFilter = values)}
		/>
		<MultiSelect
			id="indexer-catalog-category-filter"
			label="Category"
			values={categoryFilter}
			options={categories}
			placeholder="All categories"
			onChange={(values) => (categoryFilter = values)}
		/>
	</div>

	<Label class="grid gap-1.5">
		Filter
		<Input bind:value={textFilter} placeholder="Search catalog by name" />
	</Label>

	<IndexerCatalogTable
		entries={visibleCatalog}
		hasMore={visibleCatalog.length < filteredCatalog.length}
		onEndReached={loadMore}
		{onSelect}
	/>
	{#if visibleCatalog.length < filteredCatalog.length}
		<p class="m-0 text-xs text-muted-foreground">
			Showing {visibleCatalog.length} of {filteredCatalog.length}
		</p>
	{/if}
</div>
