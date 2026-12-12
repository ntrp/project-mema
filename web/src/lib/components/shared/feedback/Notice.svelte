<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '$lib/utils';
	import CircleAlert from '@lucide/svelte/icons/circle-alert';
	import CircleCheck from '@lucide/svelte/icons/circle-check';
	import Info from '@lucide/svelte/icons/info';
	import TriangleAlert from '@lucide/svelte/icons/triangle-alert';

	const tones = {
		error: { icon: CircleAlert, style: 'border-danger/40 bg-danger/10 text-danger' },
		success: { icon: CircleCheck, style: 'border-success/40 bg-success/10 text-success' },
		info: { icon: Info, style: 'border-info/40 bg-info/10 text-info' },
		warning: { icon: TriangleAlert, style: 'border-warning/40 bg-warning/10 text-warning' }
	};

	let {
		tone = 'error',
		class: className,
		children
	}: {
		tone?: keyof typeof tones;
		class?: string;
		children: Snippet;
	} = $props();
	const Icon = $derived(tones[tone].icon);
</script>

<div
	role={tone === 'error' ? 'alert' : 'status'}
	class={cn(
		'flex min-w-0 items-start gap-2 rounded-md border p-3 text-sm leading-5',
		tones[tone].style,
		className
	)}
>
	<Icon class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
	<div class="min-w-0 flex-1 wrap-anywhere">{@render children()}</div>
</div>
