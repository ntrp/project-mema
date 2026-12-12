<script lang="ts">
	import { Button } from '$lib/components/ui/button';

	interface Props {
		message: string;
		errorMessage: string;
		onDismiss?: () => void;
	}

	let { message, errorMessage, onDismiss }: Props = $props();
	const noticeKey = $derived(`${errorMessage}|${message}`);
	let visible = $derived(noticeKey !== '|');

	function autoDismiss() {
		const timeout = globalThis.setTimeout(dismiss, 5000);
		return () => globalThis.clearTimeout(timeout);
	}

	function dismiss() {
		visible = false;
		onDismiss?.();
	}
</script>

{#key noticeKey}
	{#if visible}
		<div
			{@attach autoDismiss}
			class="fixed right-4 bottom-[calc(1rem+var(--tour-clearance,0rem))] z-50 grid w-[min(380px,calc(100vw-2rem))] gap-2"
			aria-live="polite"
			aria-atomic="true"
		>
			{#if errorMessage}
				<Button
					type="button"
					variant="destructive"
					class="relative h-auto justify-start overflow-hidden bg-destructive px-4 py-3 text-left text-destructive-foreground shadow-lg whitespace-normal hover:bg-destructive hover:text-destructive-foreground"
					onclick={dismiss}
				>
					<span>{errorMessage}</span>
					<span
						class="notice-progress absolute right-0 bottom-0 left-0 h-0.5 bg-destructive-foreground/70"
						aria-hidden="true"
					></span>
				</Button>
			{/if}
			{#if message}
				<Button
					type="button"
					variant="outline"
					class="relative h-auto justify-start overflow-hidden border-primary bg-popover px-4 py-3 text-left text-popover-foreground shadow-lg whitespace-normal hover:bg-popover hover:text-popover-foreground dark:bg-popover dark:hover:bg-popover"
					onclick={dismiss}
				>
					<span>{message}</span>
					<span
						class="notice-progress absolute right-0 bottom-0 left-0 h-0.5 bg-primary"
						aria-hidden="true"
					></span>
				</Button>
			{/if}
		</div>
	{/if}
{/key}

<style>
	.notice-progress {
		transform-origin: left;
		animation: notice-progress 5s linear forwards;
	}

	@keyframes notice-progress {
		from {
			transform: scaleX(1);
		}
		to {
			transform: scaleX(0);
		}
	}
</style>
