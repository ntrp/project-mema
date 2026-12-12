<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Textarea } from '$lib/components/ui/textarea';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import Copy from '@lucide/svelte/icons/copy';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';

	let { title, load, children }: { title: string; load: () => Promise<string>; children: Snippet } =
		$props();
	let open = $state(false);
	let result = $state('');

	async function copy(source: string) {
		try {
			await window.navigator.clipboard.writeText(source);
			result = 'Copied';
		} catch {
			result = 'Select the code to copy it manually.';
		}
	}
</script>

<Dialog.Root bind:open onOpenChange={() => (result = '')}>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="outline" size="sm">{@render children()}</Button>
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Content class="w-4xl grid-cols-[minmax(0,1fr)]">
		<Dialog.Header>
			<Dialog.Title class="pr-10">{title}</Dialog.Title>
			<Dialog.Description>Svelte source for this example</Dialog.Description>
		</Dialog.Header>
		{#if open}
			{#await load()}
				<InlineSpinner label="Loading code…" />
			{:then source}
				<Textarea
					readonly
					spellcheck="false"
					aria-label="Example code"
					class="h-[55dvh] resize-none rounded-md bg-background p-4 font-mono text-xs leading-5 whitespace-pre focus-visible:outline-2 focus-visible:outline-ring"
					value={source}
				/>
				<Dialog.Footer class="items-center gap-3">
					<span role="status">{result}</span>
					<Button onclick={() => copy(source)}><Copy aria-hidden="true" />Copy code</Button>
				</Dialog.Footer>
			{:catch}
				<Notice>Could not load this example. Close the dialog and try again.</Notice>
			{/await}
		{/if}
	</Dialog.Content>
</Dialog.Root>
