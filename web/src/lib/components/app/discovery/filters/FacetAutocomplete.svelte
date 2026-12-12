<script lang="ts">
	import MinusIcon from '@lucide/svelte/icons/minus';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import XIcon from '@lucide/svelte/icons/x';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import type { DiscoverMovieFacetOption } from '$lib/settings/types';

	interface Props {
		id: string;
		label: string;
		values: string[];
		excludedValues?: string[];
		placeholder: string;
		options: DiscoverMovieFacetOption[];
		loading?: boolean;
		onQuery: (_query: string) => void;
		onChange: (_included: string[], _excluded: string[]) => void;
	}

	let {
		id,
		label,
		values,
		excludedValues,
		placeholder,
		options,
		loading = false,
		onQuery,
		onChange
	}: Props = $props();
	let query = $state('');
	let input = $state<HTMLInputElement | null>(null);
	const selected = $derived([...values, ...(excludedValues ?? [])]);

	function search(next: string) {
		query = next;
		onQuery(next);
	}

	function change(value: string, action: 'include' | 'exclude' | 'remove') {
		const name = value.trim();
		if (!name) return;
		const included = values.filter((item) => item !== name);
		const excluded = (excludedValues ?? []).filter((item) => item !== name);
		if (action === 'include') included.push(name);
		if (action === 'exclude') excluded.push(name);
		onChange(included, excluded);
		search('');
		input?.focus();
	}

	function handleKey(event: KeyboardEvent) {
		if (event.isComposing || !query.trim()) return;
		if (event.key === 'Enter') {
			event.preventDefault();
			change(query, 'include');
		} else if (event.key === 'Escape') {
			event.preventDefault();
			event.stopPropagation();
			search('');
		}
	}
</script>

<div class="grid min-w-0 gap-2">
	<Label for={id}>{label}</Label>
	{#if selected.length}
		<div class="flex flex-wrap gap-1.5">
			{#each selected as value (value)}
				{@const excluded = excludedValues?.includes(value)}
				<Badge variant={excluded ? 'destructive' : 'muted'} class="h-auto gap-1 py-0 pr-0">
					{#if excludedValues}
						<Button
							size="xs"
							variant="ghost"
							class="min-h-6 px-0"
							aria-label={`${excluded ? 'Include' : 'Exclude'} ${value}`}
							onclick={() => change(value, excluded ? 'include' : 'exclude')}
						>
							{#if excluded}<MinusIcon class="size-3" aria-hidden="true" />{/if}
							<span class="max-w-36 truncate">{value}</span>
						</Button>
					{:else}
						<span class="max-w-36 truncate">{value}</span>
					{/if}
					<Button
						size="icon-xs"
						variant="ghost"
						aria-label={`Remove ${excluded ? 'excluded ' : ''}${value}`}
						onclick={() => change(value, 'remove')}><XIcon aria-hidden="true" /></Button
					>
				</Badge>
			{/each}
		</div>
	{/if}
	<div class="group/facet relative">
		<div class="flex gap-2">
			<Input
				bind:ref={input}
				{id}
				value={query}
				{placeholder}
				autocomplete="off"
				oninput={(event) => search(event.currentTarget.value)}
				onkeydown={handleKey}
			/>
			<IconButton
				icon={PlusIcon}
				size="icon"
				label={`Add ${label}`}
				disabled={!query.trim()}
				onclick={() => change(query, 'include')}
			/>
		</div>
		{#if query.trim().length >= 2}
			<div
				class="absolute z-20 mt-1 hidden max-h-52 w-full overflow-auto rounded-md border bg-popover p-1 shadow-md group-focus-within/facet:grid"
			>
				<span
					role="status"
					class={loading || !options.length ? 'p-2 text-sm text-muted-foreground' : 'sr-only'}
				>
					{loading
						? 'Loading'
						: options.length
							? `${options.length} suggestions`
							: 'No suggestions'}
				</span>
				{#each options as option (option.id)}
					<div class="flex items-center gap-1">
						<Button
							variant="ghost"
							class="min-w-0 flex-1 justify-start"
							onclick={() => change(option.name, 'include')}
							aria-label={`Include ${option.name}`}
						>
							<PlusIcon aria-hidden="true" />
							<span class="truncate">{option.name}</span>
						</Button>
						{#if excludedValues}
							<Button
								size="sm"
								variant="destructive"
								aria-label={`Exclude ${option.name}`}
								onclick={() => change(option.name, 'exclude')}
								><MinusIcon aria-hidden="true" />Exclude</Button
							>
						{/if}
					</div>
				{/each}
			</div>
		{/if}
	</div>
</div>
