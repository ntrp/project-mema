<script lang="ts">
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import { resolve } from '$app/paths';
	import MediaProfileTable from '$lib/components/settings/profiles/MediaProfileTable.svelte';
	import AddButton from '$lib/components/shared/actions/AddButton.svelte';
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import { Card } from '$lib/components/ui/card';
	import { createQualitySizeResources } from '$lib/components/settings/quality/resources.svelte';
	import type { MediaProfile } from '$lib/settings/types';

	interface Props {
		profiles: MediaProfile[];
		deletingId?: string;
		onDelete: (_id: string) => void | Promise<void>;
	}

	let { profiles, deletingId, onDelete }: Props = $props();

	const qualitySizes = createQualitySizeResources();
	const qualities = $derived(qualitySizes.query.data ?? []);
	const qualityError = $derived(qualitySizes.query.error?.message ?? '');
</script>

<Card class="p-5" aria-label="Profiles">
	<SectionHeading>
		{#snippet actions()}
			<AddButton label="Add profile" href={resolve('/settings/profiles/new')} />
		{/snippet}
	</SectionHeading>

	{#if qualityError}
		<Notice>{qualityError}</Notice>
	{/if}
	<MediaProfileTable {profiles} {qualities} {deletingId} {onDelete} />
</Card>
