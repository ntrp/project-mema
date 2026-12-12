<script lang="ts">
	import InfoIcon from '@lucide/svelte/icons/info';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { Button } from '$lib/components/ui/button';
	import {
		provenanceFields,
		type MediaFileTrackProvenance
	} from '$lib/components/app/media/files/provenance/mediaFileTrackProvenance';

	interface Props {
		provenance?: MediaFileTrackProvenance;
	}

	let { provenance }: Props = $props();
	const fields = $derived(provenance ? provenanceFields(provenance) : []);
	const hasProvenance = $derived(fields.length > 0);
</script>

<Tooltip.Root>
	<Tooltip.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				type="button"
				variant="ghost"
				size="icon-xs"
				aria-label="Track provenance"
				class={hasProvenance ? 'text-info' : 'text-muted-foreground'}
			>
				<InfoIcon class="size-4" aria-hidden="true" />
			</Button>
		{/snippet}
	</Tooltip.Trigger>
	<Tooltip.Content class="max-h-[min(520px,calc(100vh-96px))] max-w-128 overflow-auto">
		<div class="grid gap-2 text-left">
			<span class="font-bold">Provenance</span>
			{#if hasProvenance}
				{#each fields as field (field.label)}
					<div class="grid grid-cols-[104px_minmax(0,1fr)] gap-3">
						<span class="text-muted-foreground">{field.label}</span>
						{#if field.multiline}
							<pre class="break-anywhere whitespace-pre-wrap font-mono text-xs">{field.value}</pre>
						{:else}
							<span class="break-anywhere font-mono text-xs">{field.value}</span>
						{/if}
					</div>
				{/each}
			{:else}
				<span class="text-muted-foreground">No provenance recorded for this track.</span>
			{/if}
		</div>
	</Tooltip.Content>
</Tooltip.Root>
