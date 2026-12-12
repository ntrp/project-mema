<script lang="ts">
	import Plus from '@lucide/svelte/icons/plus';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Bookmark from '@lucide/svelte/icons/bookmark';
	import { Button } from '$lib/components/ui/button';
	import { Label } from '$lib/components/ui/label';
	import { Switch } from '$lib/components/ui/switch';
	import AddButton from '$lib/components/shared/actions/AddButton.svelte';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import Preview from '../../Preview.svelte';
	import Examples from '../../Examples.svelte';

	const variants = [
		{ value: 'default', label: 'Primary' },
		{ value: 'secondary', label: 'Secondary' },
		{ value: 'outline', label: 'Outline' },
		{ value: 'ghost', label: 'Ghost' },
		{ value: 'destructive', label: 'Destructive' },
		{ value: 'link', label: 'Link' }
	] as const;
	const sizes = [
		{ value: 'xs', label: 'Extra small' },
		{ value: 'sm', label: 'Small' },
		{ value: 'default', label: 'Default' },
		{ value: 'lg', label: 'Large' }
	] as const;

	type Variant = (typeof variants)[number]['value'];
	type Size = (typeof sizes)[number]['value'];
	let variant = $state<Variant>('default');
	let size = $state<Size>('default');
	let icon = $state(true);
	let disabled = $state(false);
	let added = $state(0);
	let bookmarked = $state(false);
	let editing = $state(false);
</script>

<Preview>
	<div class="relative flex justify-center">
		<Button {variant} {size} {disabled} onclick={() => added++}>
			{#if icon}<Plus aria-hidden="true" />{/if}Add movie
		</Button>
		<span
			class="absolute top-full mt-3 text-xs whitespace-nowrap text-muted-foreground"
			role="status"
		>
			{added ? `Added ${added} ${added === 1 ? 'movie' : 'movies'}` : ''}
		</span>
	</div>
	{#snippet controls()}
		<div class="grid w-full min-w-32 gap-2 sm:flex-1">
			<Label for="button-variant">Variant</Label>
			<Choice
				id="button-variant"
				value={variant}
				options={variants}
				onValueChange={(v) => (variant = v as Variant)}
			/>
		</div>
		<div class="grid w-full min-w-32 gap-2 sm:flex-1">
			<Label for="button-size">Size</Label>
			<Choice
				id="button-size"
				value={size}
				options={sizes}
				onValueChange={(v) => (size = v as Size)}
			/>
		</div>
		<div class="flex flex-wrap gap-6">
			<Label class="cursor-pointer gap-3"><Switch bind:checked={icon} />Show icon</Label>
			<Label class="cursor-pointer gap-3"><Switch bind:checked={disabled} />Disabled</Label>
		</div>
	{/snippet}
</Preview>

<Examples title="Variants" description="Choose a variant to try it in the preview.">
	{#each variants as item (item.value)}
		<Button
			variant={item.value}
			class="aria-pressed:outline-2 aria-pressed:outline-offset-4 aria-pressed:outline-violet-400"
			aria-pressed={variant === item.value}
			onclick={() => (variant = item.value)}>{item.label}</Button
		>
	{/each}
</Examples>

<Examples title="Sizes">
	{#each sizes as item (item.value)}
		<Button
			size={item.value}
			variant="outline"
			class="aria-pressed:outline-2 aria-pressed:outline-offset-4 aria-pressed:outline-violet-400"
			aria-pressed={size === item.value}
			onclick={() => (size = item.value)}>{item.label}</Button
		>
	{/each}
</Examples>

<Examples
	title="Action buttons"
	description="Use a tooltip and an accessible name when the label is hidden."
>
	<AddButton label="Add folder" onclick={() => (editing = true)} />
	<AddButton label="Add folder" adding />
	<IconButton icon={Pencil} label="Edit folder" onclick={() => (editing = !editing)} />
	<IconButton
		icon={Bookmark}
		label="Bookmark"
		aria-pressed={bookmarked}
		variant={bookmarked ? 'default' : 'outline'}
		onclick={() => (bookmarked = !bookmarked)}
	/>
	{#if editing}
		<Button variant="secondary" onclick={() => (editing = false)}>Done editing</Button>
	{/if}
</Examples>
