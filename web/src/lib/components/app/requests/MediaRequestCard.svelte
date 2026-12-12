<script lang="ts">
	import { resolve } from '$app/paths';
	import { Badge } from '$lib/components/ui/badge';
	import type { MediaRequest } from '$lib/settings/types';
	import ResultCard from '$lib/components/app/search/ResultCard.svelte';
	import { mediaImageUrl } from '$lib/components/app/media/shared/mediaImage';
	import { requestStatusVariant } from './requestStatus';

	let { request }: { request: MediaRequest } = $props();
</script>

<ResultCard
	title={request.title}
	image={mediaImageUrl(request.posterPath, 'w185')}
	href={resolve('/requests/[id]', { id: request.id })}
	subtitle={`${request.type}${request.year ? ` · ${request.year}` : ''} · Requested by ${request.requestedByUsername}`}
	overview={request.overview}
	tags={request.tags}
>
	{#snippet actions()}
		<Badge variant={requestStatusVariant(request.status)}>{request.status}</Badge>
	{/snippet}
</ResultCard>
