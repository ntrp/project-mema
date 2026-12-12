<script lang="ts">
	import ClapperboardIcon from '@lucide/svelte/icons/clapperboard';
	import DiscIcon from '@lucide/svelte/icons/disc-3';
	import MonitorPlayIcon from '@lucide/svelte/icons/monitor-play';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';

	interface Props {
		kind: 'cinema' | 'digital' | 'physical';
		label: string;
		date: string;
	}

	let { kind, label, date }: Props = $props();

	const tooltipLabel = $derived(`${label} release date`);
	const Icon = $derived(releaseDateIcon(kind));

	function releaseDateIcon(kind: Props['kind']) {
		switch (kind) {
			case 'cinema':
				return ClapperboardIcon;
			case 'physical':
				return DiscIcon;
			default:
				return MonitorPlayIcon;
		}
	}
</script>

<span class="inline-flex items-center justify-end gap-1.5">
	<IconButton icon={Icon} variant="ghost" size="icon-xs" label={tooltipLabel} />
	<span>{date}</span>
</span>
