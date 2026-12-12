<script lang="ts">
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import AddButton from '$lib/components/shared/actions/AddButton.svelte';
	import ResultCard from './ResultCard.svelte';
	import { isUnreleasedMedia } from '$lib/components/app/media/shared/mediaRelease';
	import { providerDisplayName } from '$lib/settings/providerLinks';
	import type { MediaSearchResult } from '$lib/settings/types';
	import {
		externalMediaUrl,
		imageUrl,
		mediaCandidateKey,
		mediaHref
	} from './advancedSearchResults';

	interface Props {
		result: MediaSearchResult;
		inLibrary: boolean;
		addingKey?: string;
		actionLabel: string;
		onAdd: (_candidate: MediaSearchResult) => void;
	}

	let { result, inLibrary, addingKey, actionLabel, onAdd }: Props = $props();
	const href = $derived(mediaHref(result));
	const externalUrl = $derived(externalMediaUrl(result));
	const externalLabel = $derived(providerDisplayName(result.externalProvider));
	const isUnreleased = $derived(isUnreleasedMedia(result));
</script>

<ResultCard
	title={result.title}
	{href}
	image={imageUrl(result.posterPath)}
	unreleased={isUnreleased}
	subtitle={`${result.type}${result.year ? ` · ${result.year}` : ''}`}
	overview={result.overview}
>
	{#snippet actions()}
		{#if externalUrl}
			<Button
				variant="outline"
				size="sm"
				href={externalUrl}
				target="_blank"
				rel="noreferrer"
				aria-label={`Open ${externalLabel} page in a new tab`}
			>
				<ExternalLinkIcon aria-hidden="true" />
				<span>{externalLabel}</span>
			</Button>
		{/if}
		{#if inLibrary}
			<Badge variant="success">In library</Badge>
		{:else}
			<AddButton
				aria-label={`${actionLabel} — ${result.title}`}
				adding={addingKey === mediaCandidateKey(result)}
				label={actionLabel}
				onclick={() => onAdd(result)}
			/>
		{/if}
	{/snippet}
</ResultCard>
