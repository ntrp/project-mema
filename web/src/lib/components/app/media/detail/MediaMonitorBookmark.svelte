<script lang="ts">
	import BookmarkIcon from '@lucide/svelte/icons/bookmark';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';

	interface Props {
		monitored?: boolean;
		status: string;
		hint: string;
		disabled?: boolean;
		size?: number;
		onToggle: () => void;
	}

	let { monitored = false, status, hint, disabled = false, size = 32, onToggle }: Props = $props();

	function handleClick(event: globalThis.MouseEvent) {
		event.stopPropagation();
		onToggle();
	}

	function handleKeydown(event: globalThis.KeyboardEvent) {
		if (event.key !== 'Enter' && event.key !== ' ') return;
		event.stopPropagation();
	}
</script>

<IconButton
	icon={BookmarkIcon}
	label={`${status}. ${hint}`}
	aria-pressed={monitored}
	variant="ghost"
	class={monitored
		? 'text-foreground [&_svg]:fill-current [&_svg]:size-(--bookmark-size)!'
		: 'text-muted-foreground [&_svg]:size-(--bookmark-size)!'}
	style={`width: ${size}px; height: ${size}px; --bookmark-size: ${size}px`}
	size={size > 32 ? 'icon-lg' : 'icon-sm'}
	{disabled}
	onclick={handleClick}
	onkeydown={handleKeydown}
/>
