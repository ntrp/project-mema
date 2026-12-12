<script lang="ts">
	import XIcon from '@lucide/svelte/icons/x';
	import { Button } from '$lib/components/ui/button';
	import { cn } from '$lib/utils';

	interface Props {
		message: string;
		errorMessage: string;
		onDismiss?: () => void;
	}

	let { message, errorMessage, onDismiss }: Props = $props();
	const entries = $derived(
		[
			{ text: errorMessage, error: true },
			{ text: message, error: false }
		].filter((entry) => entry.text)
	);
	let visible = $derived(entries.length > 0);
	let paused = $state(false);

	function dismiss() {
		paused = false;
		visible = false;
		onDismiss?.();
	}

	function startTimer() {
		if (paused) return;
		const timeout = globalThis.setTimeout(dismiss, 5000);
		return () => globalThis.clearTimeout(timeout);
	}

	function resume(event: Event & { currentTarget: HTMLElement }) {
		const container = event.currentTarget;
		globalThis.queueMicrotask(() => {
			paused = container.matches(':focus-within, :hover');
		});
	}
</script>

{#if visible}
	{#key entries}
		<div
			class="fixed right-4 bottom-[calc(1rem+var(--tour-clearance,0rem))] z-50 grid w-[min(380px,calc(100vw-2rem))] gap-2"
			role="region"
			aria-label="Notifications"
			aria-live="polite"
			aria-atomic="true"
			{@attach startTimer}
			onpointerenter={() => (paused = true)}
			onpointerleave={resume}
			onfocusin={() => (paused = true)}
			onfocusout={resume}
		>
			{#each entries as entry (entry.error)}
				<Button
					type="button"
					variant="outline"
					class={cn(
						'relative h-auto min-w-0 justify-between gap-3 overflow-hidden px-4 py-3 text-left whitespace-normal shadow-lg',
						entry.error
							? 'border-destructive bg-destructive text-destructive-foreground hover:bg-destructive hover:text-destructive-foreground dark:bg-destructive dark:hover:bg-destructive'
							: 'border-primary bg-popover text-popover-foreground hover:bg-popover hover:text-popover-foreground dark:bg-popover dark:hover:bg-popover'
					)}
					onclick={dismiss}
				>
					<span class="wrap-anywhere">{entry.text}</span>
					<XIcon aria-hidden="true" />
					{#if !paused}
						<span
							class={cn(
								'notice-progress absolute right-0 bottom-0 left-0 h-0.5',
								entry.error ? 'bg-destructive-foreground/70' : 'bg-primary'
							)}
							aria-hidden="true"
						></span>
					{/if}
				</Button>
			{/each}
		</div>
	{/key}
{/if}

<style>
	.notice-progress {
		transform-origin: left;
		animation: notice-progress 5s linear forwards;
	}
	@keyframes notice-progress {
		to {
			transform: scaleX(0);
		}
	}
</style>
