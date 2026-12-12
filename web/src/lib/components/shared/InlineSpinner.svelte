<script lang="ts">
	import LoaderCircleIcon from '@lucide/svelte/icons/loader-circle';

	interface Props {
		label: string;
	}

	let { label }: Props = $props();
</script>

<span
	role="status"
	class="inline-flex items-center gap-2 text-sm font-medium text-muted-foreground"
>
	<LoaderCircleIcon class="size-4 text-link motion-safe:animate-spin" aria-hidden="true" />
	{label}
</span>
