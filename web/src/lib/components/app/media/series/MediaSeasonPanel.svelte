<script lang="ts">
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import { Card } from '$lib/components/ui/card';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import type { Snippet } from 'svelte';

	interface Props {
		summary: string;
		size?: string;
		tone: 'success' | 'active' | 'missing' | 'neutral';
		title: Snippet;
		leading?: Snippet;
		actions?: Snippet;
		children: Snippet;
	}

	let { summary, size, tone, title, leading, actions, children }: Props = $props();
	let open = $state(false);

	function toggle() {
		open = !open;
	}

	const variants = {
		success: 'success',
		active: 'info',
		missing: 'destructive',
		neutral: 'muted'
	} as const;
</script>

<Card class="overflow-hidden bg-sidebar/80 p-0">
	<div class="flex flex-wrap items-center gap-2 bg-muted/50 px-3 py-2">
		{@render leading?.()}
		<Button
			variant="ghost"
			aria-expanded={open}
			class="h-auto min-h-10 min-w-0 flex-1 flex-wrap justify-start gap-2 text-left whitespace-normal"
			onclick={toggle}
		>
			{@render title()}
			<Badge variant={variants[tone]}>{summary}</Badge>
			{#if size}<Badge variant="secondary">{size}</Badge>{/if}
			<ChevronDownIcon class={open ? 'ml-auto rotate-180' : 'ml-auto'} aria-hidden="true" />
		</Button>
		{@render actions?.()}
	</div>
	{#if open}
		<div class="border-t border-border">
			{@render children()}
		</div>
	{/if}
</Card>
