<script lang="ts">
	import { Card } from '$lib/components/ui/card';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import MediaMetadataHero from '$lib/components/app/media/metadata/MediaMetadataHero.svelte';
	import MediaMetadataShell from '$lib/components/app/media/metadata/MediaMetadataShell.svelte';
	import MediaPersonCard from '$lib/components/app/media/people/MediaPersonCard.svelte';
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import {
		castPeople,
		crewPersonGroups,
		mediaPersonHref,
		type MediaPersonCardData,
		type MediaPersonGroup
	} from '$lib/components/app/media/people/mediaPeople';
	import type { MediaMetadataDetails } from '$lib/settings/types';

	interface Props {
		detail?: MediaMetadataDetails;
		kind?: 'cast' | 'crew';
		loading: boolean;
	}

	let { detail, kind = 'cast', loading }: Props = $props();

	const groups = $derived(detail ? peopleGroups(detail, kind) : []);
	const pageTitle = $derived(kind === 'crew' ? 'Crew' : 'Cast');

	function peopleGroups(
		details: MediaMetadataDetails,
		sectionKind: 'cast' | 'crew'
	): MediaPersonGroup[] {
		const cast = castPeople(details.cast ?? []);
		const crew = crewPersonGroups(details.crew ?? [], details.facts ?? []);
		return (sectionKind === 'cast' ? [{ title: 'Cast', people: cast }] : crew).filter(
			(group) => group.people.length > 0
		);
	}

	function personHref(person: MediaPersonCardData) {
		return mediaPersonHref(person);
	}
</script>

{#if loading}
	<Card class="min-h-[220px] p-5">
		<InlineSpinner label={`Loading ${pageTitle.toLowerCase()}`} />
	</Card>
{:else if !detail}
	<EmptyState
		title={`${pageTitle} not available`}
		description="Could not load people for this item."
	/>
{:else}
	<MediaMetadataShell labelledby="media-people-title">
		<MediaMetadataHero
			{detail}
			titleId="media-people-title"
			showMonitorBookmark={false}
			showTrailerButton={false}
		/>

		<div class="grid items-start gap-7">
			<div class="grid min-w-0 gap-6 [&>section]:grid [&>section]:min-w-0 [&>section]:gap-2.5">
				{#each groups as group (group.title)}
					<section aria-labelledby={`people-${group.title.toLowerCase().replaceAll(' ', '-')}`}>
						<SectionHeading
							title={group.title}
							titleId={`people-${group.title.toLowerCase().replaceAll(' ', '-')}`}
						>
							{#snippet actions()}
								<span>{group.people.length}</span>
							{/snippet}
						</SectionHeading>
						<div class="grid grid-cols-[repeat(auto-fill,minmax(231px,1fr))] gap-4">
							{#each group.people as person, index (`${group.title}:${person.externalProvider ?? ''}:${person.externalId ?? person.name}:${person.role ?? ''}:${index}`)}
								<MediaPersonCard
									name={person.name}
									role={person.role}
									image={person.image}
									href={personHref(person)}
								/>
							{/each}
						</div>
					</section>
				{/each}
			</div>
		</div>
	</MediaMetadataShell>
{/if}
