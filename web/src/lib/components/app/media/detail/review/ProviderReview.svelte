<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import type { MediaItem } from '$lib/settings/types';
	import ReviewContent from './ReviewContent.svelte';

	let { item, canManage }: { item: MediaItem; canManage: boolean } = $props();
	let open = $state(false);
	let saving = $state(false);
</script>

<Dialog.Root bind:open>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="outline" class="justify-self-start">Provider review</Button>
		{/snippet}
	</Dialog.Trigger>
	{#if open}
		<Dialog.Content
			class="max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)] gap-4 p-4 sm:max-w-3xl sm:p-6"
			showCloseButton={!saving}
			escapeKeydownBehavior={saving ? 'ignore' : 'close'}
			interactOutsideBehavior={saving ? 'ignore' : 'close'}
		>
			<Dialog.Header class="min-w-0 pr-8 text-left">
				<Dialog.Title>Provider review</Dialog.Title>
				<Dialog.Description class="wrap-anywhere">
					Compare stored sources for <bdi>{item.title}</bdi>.
					{#if canManage}
						Choices apply to the library and preserve the original data.
					{:else}
						Only administrators can change the library’s choices.
					{/if}
				</Dialog.Description>
			</Dialog.Header>
			<ReviewContent id={item.id} series={item.type === 'serie'} {canManage} bind:saving />
		</Dialog.Content>
	{/if}
</Dialog.Root>
