<script lang="ts">
	import { cn } from '$lib/utils';
	import * as Tooltip from '$lib/components/ui/tooltip';

	interface Props {
		text: string;
		class?: string;
	}

	let { text, class: className = '' }: Props = $props();
	let open = $state(false);
</script>

<Tooltip.Root bind:open>
	<Tooltip.Trigger
		type="button"
		class={cn(
			'block min-h-6 w-full min-w-0 truncate rounded-sm text-left focus-visible:outline-2 focus-visible:outline-ring',
			className
		)}>{text}</Tooltip.Trigger
	>
	{#if open}
		<Tooltip.Content class="max-w-160 break-all">{text}</Tooltip.Content>
	{/if}
</Tooltip.Root>
