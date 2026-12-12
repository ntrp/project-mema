<script lang="ts">
	import SettingsSelect from '$lib/components/settings/shared/SettingsSelect.svelte';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { aliasProblem, kindOptions, type Alias, type AliasChange } from './aliases';

	interface Props {
		original?: Alias;
		busy: boolean;
		error: string;
		close: () => void;
		save: (_change: AliasChange) => Promise<void>;
	}
	let { original, busy, error, close, save }: Props = $props();
	let alias = $derived(original?.alias ?? '');
	let kind = $derived(original?.kind ?? 'synonym');
	let language = $derived(original?.language ?? '');
	let validation = $state('');

	function submit(event: SubmitEvent) {
		event.preventDefault();
		const body = { alias: alias.trim(), kind, language: language.trim() || undefined };
		validation = aliasProblem(body);
		if (validation || busy) return;
		void save(original ? { action: 'edit', id: original.id, body } : { action: 'create', body });
	}
</script>

<Dialog.Root
	open
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content
		class="max-h-[90dvh] overflow-y-auto sm:max-w-md"
		showCloseButton={!busy}
		escapeKeydownBehavior={busy ? 'ignore' : 'close'}
		interactOutsideBehavior={busy ? 'ignore' : 'close'}
	>
		<Dialog.Header>
			<Dialog.Title>{original ? 'Edit alias' : 'Add alias'}</Dialog.Title>
			<Dialog.Description
				>Local aliases stay in this library when metadata refreshes.</Dialog.Description
			>
		</Dialog.Header>
		<form onsubmit={submit} class="grid gap-4" novalidate>
			<div class="grid gap-2">
				<Label for="anime-alias">Alias</Label>
				<Input id="anime-alias" bind:value={alias} required disabled={busy} dir="auto" />
			</div>
			<div class="grid gap-2">
				<Label for="anime-alias-kind">Kind</Label>
				<SettingsSelect
					id="anime-alias-kind"
					value={kind}
					options={kindOptions}
					disabled={busy}
					onValueChange={(value) => (kind = value as Alias['kind'])}
				/>
			</div>
			<div class="grid gap-2">
				<Label for="anime-alias-language">Language</Label>
				<Input
					id="anime-alias-language"
					bind:value={language}
					disabled={busy}
					placeholder="Optional, e.g. ja-Latn"
				/>
			</div>
			{#if validation || error}
				<p role="alert" class="text-sm text-destructive">{validation || error}</p>
			{/if}
			<Dialog.Footer>
				<Button type="button" variant="outline" disabled={busy} onclick={close}>Cancel</Button>
				<Button type="submit" disabled={busy}>{busy ? 'Saving…' : 'Save alias'}</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
