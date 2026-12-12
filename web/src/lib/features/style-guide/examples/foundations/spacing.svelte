<script lang="ts">
	import { Card } from '$lib/components/ui/card';
	import { Separator } from '$lib/components/ui/separator';
	import Examples from '../../Examples.svelte';

	const steps = [1, 2, 3, 4, 5, 6, 8, 10, 12];
	const corners = ['rounded-sm', 'rounded-md', 'rounded-lg', 'rounded-xl', 'rounded-2xl'];
</script>

<Card class="grid gap-4 p-6">
	<h2 class="text-xl font-semibold">Spacing scale</h2>
	<Separator />
	{#each steps as step (step)}
		<div class="flex items-center gap-6 font-mono text-sm">
			<span class="w-12">gap-{step}</span>
			<span class="w-12 text-muted-foreground">{step * 4}px</span>
			<span class="h-5 rounded-xs bg-link" style:width={`calc(var(--spacing) * ${step})`}></span>
		</div>
	{/each}
</Card>
<Examples
	title="Corner radius"
	description="Buttons, fields and menus share the medium radius. Use larger radii on outer containers."
>
	{#each corners as corner (corner)}
		<div class="grid gap-3 text-center font-mono text-xs">
			<div class={['h-16 w-24 border border-link bg-link/15', corner]}></div>
			{corner}
		</div>
	{/each}
</Examples>
