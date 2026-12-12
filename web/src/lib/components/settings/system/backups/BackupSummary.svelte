<script lang="ts">
	import { formatDateTime } from '$lib/settings/dateFormat';
	import type { BackupPreview } from './api';

	let { preview }: { preview: BackupPreview } = $props();
	const rows = $derived([
		['Created', formatDateTime(preview.createdAt)],
		['Backup format', `Version ${preview.version}`],
		['Setup', preview.setupComplete ? 'Complete' : 'Incomplete'],
		['Users', preview.users],
		['Profiles', preview.profiles],
		['Providers', preview.providers],
		['Library folders', preview.libraryFolders],
		['Media items', preview.mediaItems]
	]);
</script>

<dl class="divide-y rounded-lg border px-4 py-1">
	{#each rows as [label, value] (label)}
		<div class="flex flex-wrap justify-between gap-1 py-1.5">
			<dt class="text-muted-foreground">{label}</dt>
			<dd class="font-medium tabular-nums">{value}</dd>
		</div>
	{/each}
</dl>
