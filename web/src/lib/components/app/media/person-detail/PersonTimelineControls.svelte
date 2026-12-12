<script lang="ts">
	import ChevronLeftIcon from '@lucide/svelte/icons/chevron-left';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import ChevronsLeftIcon from '@lucide/svelte/icons/chevrons-left';
	import ChevronsRightIcon from '@lucide/svelte/icons/chevrons-right';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';

	interface Props {
		onStep: (_direction: -1 | 1) => void;
		onEdge: (_direction: -1 | 1) => void;
	}

	let { onStep, onEdge }: Props = $props();
</script>

<div class="flex justify-center gap-2">
	<IconButton
		icon={ChevronsLeftIcon}
		label="Scroll timeline to beginning"
		onclick={() => onEdge(-1)}
	/>
	<IconButton icon={ChevronLeftIcon} label="Scroll timeline left" onclick={() => onStep(-1)} />
	<IconButton icon={ChevronRightIcon} label="Scroll timeline right" onclick={() => onStep(1)} />
	<IconButton icon={ChevronsRightIcon} label="Scroll timeline to end" onclick={() => onEdge(1)} />
</div>
