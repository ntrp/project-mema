<script lang="ts">
	import type { Snippet } from 'svelte';
	let { children, controls }: { children: Snippet; controls?: Snippet } = $props();
</script>

<section aria-label="Live preview" class="rounded-xl border bg-card">
	<div
		class="canvas flex min-h-52 flex-wrap items-center justify-center gap-4 rounded-[inherit] px-5 py-10 sm:px-8"
	>
		{@render children()}
	</div>
	{#if controls}
		<div class="flex flex-wrap items-center gap-x-8 gap-y-5 border-t px-5 py-5 sm:px-7">
			{@render controls()}
		</div>
	{/if}
</section>

<style>
	.canvas {
		background: radial-gradient(circle, var(--border) 0.8px, transparent 1px) center / 18px 18px;
	}
</style>
