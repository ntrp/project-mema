<script lang="ts">
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import type { components } from '$lib/api/generated/schema';
	import {
		dependencyLabels,
		runtimeLabel,
		runtimeVariant
	} from '../catalog/subtitleProviderCatalogFilters';
	type SubtitleProviderCatalogEntry = components['schemas']['SubtitleProviderCatalogEntry'];

	interface Props {
		entry?: SubtitleProviderCatalogEntry;
	}

	let { entry }: Props = $props();
	const dependencies = $derived(entry ? dependencyLabels(entry) : []);
	const status = $derived(entry?.runtimeStatus ?? 'unsupported');
	const message = $derived(entry?.runtimeMessage ?? 'Provider details are unavailable.');
	const warning = $derived(entry?.warning ?? '');
</script>

<div class="rounded-md border border-border bg-muted/30 p-3 text-sm">
	<div class="mb-2 flex flex-wrap items-center gap-2">
		<Badge variant={runtimeVariant(status)}>{runtimeLabel(status)}</Badge>
		{#each dependencies as dependency (dependency)}
			<Badge variant="info">
				{dependency}
			</Badge>
		{/each}
	</div>
	<p class="m-0 text-muted-foreground">{message}</p>
	{#if warning}
		<Notice tone="warning" class="mt-2">{warning}</Notice>
	{/if}
	{#if status !== 'supported'}
		<p class="m-0 mt-2 text-muted-foreground">
			Configuration, tests, searches and downloads are unavailable for this provider.
		</p>
	{/if}
</div>
