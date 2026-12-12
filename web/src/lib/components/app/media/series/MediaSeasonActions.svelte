<script lang="ts">
	import SearchIcon from '@lucide/svelte/icons/search';
	import UserIcon from '@lucide/svelte/icons/user';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';

	interface Props {
		canManage: boolean;
		busy: boolean;
		onAutoSearch: () => void;
		onManualSearch: () => void;
	}

	let { canManage, busy, onAutoSearch, onManualSearch }: Props = $props();

	function stopActionClick(event: Event) {
		event.stopPropagation();
	}

	function stopActionKeydown(event: KeyboardEvent) {
		event.stopPropagation();
	}
</script>

<div
	role="presentation"
	class="flex shrink-0 items-center justify-end gap-2"
	onclick={stopActionClick}
	onkeydown={stopActionKeydown}
>
	<IconButton
		icon={SearchIcon}
		label="Automatic season search"
		disabled={!canManage || busy}
		onclick={onAutoSearch}
	/>
	<IconButton
		icon={UserIcon}
		label="Manual season search"
		disabled={busy}
		onclick={onManualSearch}
	/>
</div>
