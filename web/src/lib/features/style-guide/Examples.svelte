<script lang="ts">
	import type { Snippet } from 'svelte';

	let { title, description, children }: { title: string; description?: string; children: Snippet } =
		$props();
</script>

<section class="mt-8 grid min-w-0 gap-4">
	<div>
		<h2 class="text-xl font-semibold tracking-tight">{title}</h2>
		{#if description}
			<p class="mt-1 text-sm leading-6 text-muted-foreground">{description}</p>
		{/if}
	</div>
	<div
		class="flex min-w-0 flex-wrap items-center gap-x-6 gap-y-5 rounded-xl border bg-card px-5 py-6 sm:px-7"
	>
		{@render children()}
	</div>
</section>
