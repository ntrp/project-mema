<script lang="ts">
	import XIcon from '@lucide/svelte/icons/x';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import type { Tag } from '$lib/settings/types';

	interface Props {
		tags: Tag[];
		selectedTags: string[];
	}

	let { tags, selectedTags = $bindable() }: Props = $props();
	let tagInput = $state('');
	const uid = $props.id();

	function isSelected(name: string) {
		return selectedTags.some((tag) => tag.toLowerCase() === name.toLowerCase());
	}

	function toggleTag(name: string) {
		selectedTags = isSelected(name)
			? selectedTags.filter((tag) => tag.toLowerCase() !== name.toLowerCase())
			: [...selectedTags, name];
	}

	function commitTagInput() {
		const name = tagInput.trim().replace(/\s+/g, ' ');
		if (!name || isSelected(name)) {
			tagInput = '';
			return;
		}
		selectedTags = [...selectedTags, name];
		tagInput = '';
	}

	function handleTagKeydown(event: globalThis.KeyboardEvent) {
		if (event.key !== 'Enter' && event.key !== ',') {
			return;
		}
		event.preventDefault();
		commitTagInput();
	}
</script>

<div class="grid gap-2">
	<div class="grid gap-2">
		<Label for={uid}>Tags</Label>
		<div class="flex min-h-10 flex-wrap items-center gap-2 rounded-md bg-muted/30 p-2">
			{#each selectedTags as tag (tag.toLowerCase())}
				<Button
					variant="secondary"
					size="xs"
					aria-label={`Remove ${tag}`}
					onclick={() => toggleTag(tag)}
				>
					{tag}<XIcon aria-hidden="true" />
				</Button>
			{/each}
			<Input
				id={uid}
				bind:value={tagInput}
				class="h-7 min-w-32 flex-1 border-0 bg-transparent p-0 shadow-none focus-visible:ring-2"
				type="text"
				list={`${uid}-options`}
				maxlength={80}
				placeholder={selectedTags.length === 0 ? 'Add tag' : ''}
				autocomplete="off"
				onkeydown={handleTagKeydown}
				onblur={commitTagInput}
			/>
		</div>
		<datalist id={`${uid}-options`}>
			{#each tags as tag (tag.id)}
				{#if !isSelected(tag.name)}
					<option value={tag.name}></option>
				{/if}
			{/each}
		</datalist>
	</div>
	{#if tags.length > 0}
		<div class="flex flex-wrap gap-2" role="group" aria-label="Existing tags">
			{#each tags as tag (tag.id)}
				<Button
					type="button"
					aria-pressed={isSelected(tag.name)}
					variant={isSelected(tag.name) ? 'default' : 'outline'}
					size="xs"
					onclick={() => toggleTag(tag.name)}
				>
					{tag.name}
				</Button>
			{/each}
		</div>
	{/if}
</div>
