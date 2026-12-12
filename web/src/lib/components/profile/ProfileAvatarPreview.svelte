<script lang="ts">
	interface Props {
		name: string;
		pictureUrl: string;
		username: string;
		compact?: boolean;
	}

	let { name, pictureUrl, username, compact = false }: Props = $props();
	const fallback = $derived((name || username || '?').slice(0, 1).toUpperCase());
</script>

<span
	class={[
		'grid shrink-0 place-items-center overflow-hidden rounded-md font-bold',
		compact ? 'size-full' : 'size-24 border bg-muted text-3xl text-muted-foreground'
	]}
	role={compact ? undefined : 'img'}
	aria-hidden={compact || undefined}
	aria-label={compact ? undefined : 'Profile picture preview'}
>
	{#if pictureUrl}
		<img class="h-full w-full object-cover" src={pictureUrl} alt="" />
	{:else}
		<span aria-hidden="true">{fallback}</span>
	{/if}
</span>
