<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { Textarea } from '$lib/components/ui/textarea';
	import { overrideProblem, type EpisodeNumbers, type NumberInput } from './episodeNumbers';

	interface Props {
		numbers: EpisodeNumbers;
		saving: boolean;
		error: string;
		save: (_input: NumberInput) => Promise<void>;
		close: () => void;
	}
	let { numbers, saving, error, save, close }: Props = $props();
	const id = $props.id();
	const original = $derived<NumberInput>(numbers.local ?? numbers.effective ?? numbers.library);
	let mode = $derived(original.absoluteNumber !== undefined ? 'absolute' : 'season');
	let season = $derived(original.seasonNumber ?? numbers.library.seasonNumber);
	let episode = $derived(original.episodeNumber ?? numbers.library.episodeNumber);
	let absolute = $derived(original.absoluteNumber);
	let note = $derived(numbers.local?.note ?? '');
	let validation = $state('');

	function submit(event: SubmitEvent) {
		event.preventDefault();
		const value: NumberInput =
			mode === 'absolute'
				? { absoluteNumber: absolute }
				: { seasonNumber: season, episodeNumber: episode };
		if (note.trim()) value.note = note.trim();
		validation =
			mode === 'absolute' && absolute === undefined
				? 'Enter an absolute episode from 1 to 99999.'
				: overrideProblem(value);
		if (!validation && !saving) void save(value);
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
		showCloseButton={!saving}
		escapeKeydownBehavior={saving ? 'ignore' : 'close'}
		interactOutsideBehavior={saving ? 'ignore' : 'close'}
	>
		<Dialog.Header>
			<Dialog.Title>{numbers.local ? 'Edit' : 'Add'} numbering override</Dialog.Title>
			<Dialog.Description>
				{numbers.label} ·
				{#if numbers.manual}
					This library will use the saved number for imports and release matching.
				{:else}
					This override will stay inactive until you choose Manual numbering under Provider review →
					Episodes.
				{/if}
			</Dialog.Description>
		</Dialog.Header>
		<form class="grid gap-4" novalidate onsubmit={submit}>
			<fieldset class="flex min-w-0 flex-wrap gap-3 text-sm" disabled={saving}>
				<legend class="mb-2 font-semibold">Number format</legend>
				<label class="flex items-center gap-2"
					><input type="radio" name={id} value="season" bind:group={mode} />Season and episode</label
				>
				<label class="flex items-center gap-2"
					><input type="radio" name={id} value="absolute" bind:group={mode} />Absolute number</label
				>
			</fieldset>
			{#if mode === 'season'}
				<div class="grid grid-cols-2 gap-3">
					<div class="grid gap-2">
						<Label for={id + '-season'}>Season</Label>
						<Input
							id={id + '-season'}
							type="number"
							bind:value={season}
							disabled={saving}
							min="0"
							max="9999"
							required
						/>
					</div>
					<div class="grid gap-2">
						<Label for={id + '-episode'}>Episode</Label>
						<Input
							id={id + '-episode'}
							type="number"
							bind:value={episode}
							disabled={saving}
							min="1"
							max="99999"
							required
						/>
					</div>
				</div>
				<p class="text-xs text-muted-foreground">Use season 0 for specials.</p>
			{:else}
				<div class="grid gap-2">
					<Label for={id + '-absolute'}>Absolute episode</Label>
					<Input
						id={id + '-absolute'}
						type="number"
						bind:value={absolute}
						disabled={saving}
						min="1"
						max="99999"
						required
					/>
				</div>
			{/if}
			<div class="grid gap-2">
				<Label for={id + '-note'}>Note</Label>
				<Textarea
					id={id + '-note'}
					bind:value={note}
					disabled={saving}
					placeholder="Optional, up to 500 characters"
				/>
			</div>
			{#if validation || error}<p role="alert" class="text-sm text-destructive">
					{validation || error}
				</p>{/if}
			<Dialog.Footer>
				<Button type="button" variant="outline" disabled={saving} onclick={close}>Cancel</Button>
				<Button type="submit" disabled={saving}>{saving ? 'Saving…' : 'Save override'}</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
