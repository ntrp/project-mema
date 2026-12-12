<script lang="ts">
	import type { HTMLTableAttributes } from 'svelte/elements';
	import { cn, elementRef, type WithElementRef } from '$lib/utils.js';

	let {
		ref = $bindable(null),
		class: className,
		containerClass,
		children,
		...restProps
	}: WithElementRef<HTMLTableAttributes> & { containerClass?: string } = $props();
	const setRef = elementRef(
		() => ref,
		(node) => (ref = node)
	);
	let scrollable = $state(false);

	function observeOverflow(node: HTMLDivElement) {
		const observer = new window.ResizeObserver(() => {
			const style = window.getComputedStyle(node);
			scrollable =
				(style.overflowX === 'auto' && node.scrollWidth > node.clientWidth) ||
				(style.overflowY === 'auto' && node.scrollHeight > node.clientHeight);
		});
		observer.observe(node);
		if (node.firstElementChild) observer.observe(node.firstElementChild);
		return () => observer.disconnect();
	}
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex (Only overflowing regions need a focus stop for keyboard scrolling.) -->
<div
	data-slot="table-container"
	{@attach observeOverflow}
	role={scrollable ? 'group' : undefined}
	aria-label={scrollable ? (restProps['aria-label'] ?? 'Scrollable table') : undefined}
	tabindex={scrollable ? 0 : undefined}
	class={cn(
		'relative min-w-0 w-full overflow-x-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring',
		containerClass
	)}
>
	<table
		{@attach setRef}
		data-slot="table"
		class={cn('w-full caption-bottom text-sm', className)}
		{...restProps}
	>
		{@render children?.()}
	</table>
</div>
