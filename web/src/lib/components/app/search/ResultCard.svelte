<script lang="ts">
	import UserIcon from '@lucide/svelte/icons/user';
	import type { Snippet } from 'svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { Card } from '$lib/components/ui/card';
	import PosterPlaceholder from '$lib/components/app/media/posters/PosterPlaceholder.svelte';
	import { cn } from '$lib/utils';
	interface Props {
		title: string;
		subtitle: string;
		href?: string;
		image?: string;
		overview?: string;
		tags?: string[];
		unreleased?: boolean;
		person?: boolean;
		actions?: Snippet;
	}
	let {
		title,
		subtitle,
		href,
		image,
		overview,
		tags = [],
		unreleased = false,
		person = false,
		actions
	}: Props = $props();
</script>

<Card
	class={cn(
		'relative grid min-w-0 grid-cols-[4rem_minmax(0,1fr)] items-center gap-3 p-3 sm:grid-cols-[5rem_minmax(0,1fr)_auto] sm:gap-4',
		href && 'has-[a:focus-visible]:ring-2 has-[a:focus-visible]:ring-ring hover:bg-accent/40',
		unreleased && 'ring-warning'
	)}
>
	<div class="aspect-2/3 overflow-hidden rounded-md bg-muted">
		{#if image}
			<img class="size-full object-cover" src={image} alt="" loading="lazy" />
		{:else if person}
			<div class="grid h-full place-items-center text-muted-foreground">
				<UserIcon class="size-8" aria-hidden="true" />
			</div>
		{:else}
			<PosterPlaceholder label={title} class="min-h-0 p-1 text-xs" />
		{/if}
	</div>
	<div class="grid min-w-0 gap-1.5">
		<strong class="text-base leading-tight wrap-anywhere">
			{#if href}
				<a {href} class="after:absolute after:inset-0 hover:underline focus-visible:outline-none"
					>{title}</a
				>
			{:else}
				{title}
			{/if}
		</strong>
		<p class="text-muted-foreground">{subtitle}</p>
		{#if overview}<p class="line-clamp-2 text-muted-foreground">{overview}</p>{/if}
		{#if unreleased || tags.length}
			<div class="flex flex-wrap gap-1.5">
				{#if unreleased}<Badge variant="pending">Unreleased</Badge>{/if}
				{#each tags.slice(0, 3) as tag (tag)}<Badge variant="muted" class="max-w-24"
						><span class="truncate">{tag}</span></Badge
					>{/each}
			</div>
		{/if}
	</div>
	{#if actions}
		<div
			class="pointer-events-none relative col-span-2 flex flex-wrap items-center justify-end gap-2 sm:col-span-1 [&_a]:pointer-events-auto [&_button]:pointer-events-auto"
		>
			{@render actions()}
		</div>
	{/if}
</Card>
