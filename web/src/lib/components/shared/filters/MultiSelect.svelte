<script lang="ts">
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import XIcon from '@lucide/svelte/icons/x';
	import { selectedFirst } from './multiSelectOrdering';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import { Label } from '$lib/components/ui/label';

	interface Option {
		value: string;
		label: string;
		menuLabel?: string;
		class?: string;
	}

	interface Props {
		id: string;
		label: string;
		values: string[];
		options: Option[];
		placeholder: string;
		labelClass?: string;
		compact?: boolean;
		disabled?: boolean;
		onChange: (_values: string[]) => void;
	}

	let {
		id,
		label,
		values,
		options,
		placeholder,
		labelClass,
		compact = false,
		disabled = false,
		onChange
	}: Props = $props();

	const selected = $derived(new Set(values));
	const byValue = $derived(new Map(options.map((option) => [option.value, option])));
	const summary = $derived(
		selected.size === options.length && options.every((option) => selected.has(option.value))
			? 'All'
			: selected.size === 1
				? (byValue.get(values[0])?.label ?? values[0])
				: `${selected.size} selected`
	);

	// Reorder only on open so focus and scroll stay put while checking several items.
	let initialValues = $state.raw<string[]>([]);
	const ordered = $derived(
		selectedFirst(options, new Set(initialValues), (option) => option.value)
	);

	function onOpenChange(open: boolean) {
		if (open) initialValues = [...selected];
	}

	function toggle(value: string, checked: boolean) {
		onChange(checked ? [...new Set([...values, value])] : values.filter((item) => item !== value));
	}
</script>

{#snippet badge(text: string, style?: string)}
	<Badge variant={style ? 'outline' : 'secondary'} class={['max-w-full', style]}>
		<span class="truncate">{text}</span>
	</Badge>
{/snippet}

<div class="grid min-w-0 gap-1.5">
	<Label for={id} class={labelClass}>{label}</Label>
	<DropdownMenu.Root {onOpenChange}>
		<DropdownMenu.Trigger {id} disabled={disabled || (!options.length && !values.length)}>
			{#snippet child({ props })}
				<Button
					{...props}
					aria-describedby="{id}-value"
					variant="outline"
					class="h-auto min-h-9 w-full min-w-0 justify-between gap-2 px-2 py-1.5"
				>
					<span id="{id}-value" class="flex min-w-0 flex-wrap gap-1">
						{#if !selected.size}
							<span class="truncate text-muted-foreground">{placeholder}</span>
						{:else if compact}
							<span class="truncate">{summary}</span>
						{:else}
							{#each selected as value (value)}
								{@const option = byValue.get(value)}
								{@render badge(option?.label ?? value, option?.class)}
							{/each}
						{/if}
					</span>
					<ChevronDownIcon class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content
			align="start"
			aria-label={label}
			class="max-h-72 w-72 max-w-[calc(100vw-1rem)]"
		>
			{#if selected.size || compact}
				<DropdownMenu.Item onSelect={() => onChange([])} class="min-h-9">
					{#if compact}
						All
					{:else}
						<XIcon aria-hidden="true" />
						Clear
					{/if}
				</DropdownMenu.Item>
				<DropdownMenu.Separator />
			{/if}
			{#each ordered as option (option.value)}
				<DropdownMenu.CheckboxItem
					class="min-h-9 break-words"
					checked={selected.has(option.value)}
					closeOnSelect={false}
					onCheckedChange={(checked) => toggle(option.value, checked)}
				>
					{#if option.class}
						{@render badge(option.label, option.class)}
					{:else}
						{option.menuLabel ?? option.label}
					{/if}
				</DropdownMenu.CheckboxItem>
			{/each}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
</div>
