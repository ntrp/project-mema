<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import PanelLeftIcon from '@lucide/svelte/icons/panel-left';
	import { cn } from '$lib/utils.js';
	import type { ComponentProps } from 'svelte';
	import { useSidebar } from './context.svelte.js';

	let {
		ref = $bindable(null),
		class: className,
		onclick,
		...restProps
	}: ComponentProps<typeof Button> & {
		onclick?: ComponentProps<typeof Button>['onclick'];
	} = $props();

	const sidebar = useSidebar();
</script>

<Button
	bind:ref
	data-sidebar="trigger"
	data-slot="sidebar-trigger"
	aria-expanded={sidebar.isMobile ? sidebar.openMobile : sidebar.open}
	variant="ghost"
	size="icon-sm"
	class={cn('cn-sidebar-trigger', className)}
	type="button"
	onclick={(e) => {
		(onclick as ((event: typeof e) => void) | undefined)?.(e);
		sidebar.toggle();
	}}
	{...restProps}
>
	<PanelLeftIcon aria-hidden="true" />
	<span class="sr-only">Toggle Sidebar</span>
</Button>
