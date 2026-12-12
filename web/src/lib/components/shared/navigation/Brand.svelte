<script lang="ts">
	let { title = 'mema', large = false }: { title?: string; large?: boolean } = $props();
</script>

<span class="inline-flex min-w-0 items-center gap-3 text-foreground">
	<span
		class={[
			'grid shrink-0 place-items-center rounded-lg bg-primary font-black text-primary-foreground',
			large ? 'size-12 text-2xl' : 'size-9 text-lg group-data-[collapsible=icon]:size-8'
		]}
		aria-hidden="true"
		><svg class="size-[1em]" viewBox="0 0 20 20" fill="currentColor">
			<path d="M1 18V2h5l4 9 4-9h5v16h-4V9l-3.6 8H8.6L5 9v9z" />
		</svg></span
	>
	<span
		class={[
			'truncate font-bold tracking-tight group-data-[collapsible=icon]:hidden',
			large ? 'text-4xl' : 'text-xl'
		]}>{title}</span
	>
</span>
