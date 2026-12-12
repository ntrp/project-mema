<script lang="ts">
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import type { MediaSearchGroup, MediaSearchResult } from '$lib/settings/types';
	import AdvancedMediaResultItem from './AdvancedMediaResultItem.svelte';
	import ResultCard from './ResultCard.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import { mediaResultKey, personResultKey, personHref, imageUrl } from './advancedSearchResults';

	interface Props {
		groups: MediaSearchGroup[];
		addingKey?: string;
		actionLabel: string;
		onAdd: (_candidate: MediaSearchResult) => void;
	}

	let { groups, addingKey, actionLabel, onAdd }: Props = $props();

	function groupDomId(group: MediaSearchGroup) {
		return `advanced-${group.sourceType}-${group.sourceName.toLowerCase().replace(/[^a-z0-9]+/g, '-')}`;
	}
</script>

<section class="grid gap-6" aria-label="Advanced search results">
	{#each groups as group (`${group.sourceType}:${group.sourceName}`)}
		{#if group.results.length > 0 || (group.people?.length ?? 0) > 0}
			{@const headingId = groupDomId(group)}
			<section aria-labelledby={headingId}>
				<SectionHeading title={group.sourceName} titleId={headingId}>
					{#snippet actions()}
						<Badge variant="muted">{group.sourceType}</Badge>
					{/snippet}
				</SectionHeading>
				<div class="grid gap-2.5">
					{#each group.results as result (mediaResultKey(result))}
						<AdvancedMediaResultItem
							{result}
							inLibrary={group.sourceType === 'library'}
							{addingKey}
							{actionLabel}
							{onAdd}
						/>
					{/each}
					{#each group.people ?? [] as person (personResultKey(person))}
						{@const knownFor = person.knownFor?.slice(0, 4).join(', ')}
						<ResultCard
							person
							title={person.name}
							image={imageUrl(person.profilePath)}
							subtitle={`Person${person.popularity ? ` · popularity ${person.popularity.toFixed(1)}` : ''}`}
							overview={knownFor ? `Known for ${knownFor}` : undefined}
						>
							{#snippet actions()}
								<Button
									variant="outline"
									size="sm"
									href={personHref(person)}
									aria-label={`View person ${person.name}`}>View person</Button
								>
							{/snippet}
						</ResultCard>
					{/each}
				</div>
			</section>
		{/if}
	{/each}
</section>
