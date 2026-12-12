<script lang="ts">
	import SearchIcon from '@lucide/svelte/icons/search';
	import { tick } from 'svelte';
	import { Button } from '$lib/components/ui/button';
	import { Label } from '$lib/components/ui/label';
	import { Input } from '$lib/components/ui/input';
	import type { MediaSearchGroup, MediaSearchResult } from '$lib/settings/types';
	import { mediaImageUrl } from '$lib/components/app/media/shared/mediaImage';

	interface Props {
		searchQuery: string;
		groups: MediaSearchGroup[];
		loading: boolean;
		onSearch: (_query: string) => void | Promise<void>;
		onSelect: (_result: MediaSearchResult) => void;
		onAdvancedSearch: (_query: string) => void;
	}

	let {
		searchQuery = $bindable(),
		groups,
		loading,
		onSearch,
		onSelect,
		onAdvancedSearch
	}: Props = $props();

	const listId = $props.id();
	const query = $derived(searchQuery.trim());
	let open = $state(false);
	const expanded = $derived(open && query.length >= 2);
	const sections = $derived.by(() => {
		let index = 0;
		return groups
			.filter((group) => group.results.length)
			.map(({ sourceName, results }) => ({
				sourceName,
				options: results.map((result) => ({ result, index: index++ }))
			}));
	});
	const choices = $derived([...sections.flatMap((group) => group.options), 'advanced' as const]);
	type Choice = (typeof choices)[number];
	let active = $state.raw<Choice>();
	const activeIndex = $derived(active === undefined ? -1 : choices.indexOf(active));
	const activeId = $derived(expanded && activeIndex >= 0 ? `${listId}-${activeIndex}` : undefined);
	const count = $derived(choices.length - 1);
	const emptyMessage = $derived(loading ? 'Searching' : 'No matches');
	const matches = $derived(count ? `${count} ${count === 1 ? 'match' : 'matches'}` : emptyMessage);

	function close() {
		open = false;
		active = undefined;
	}

	function choose(choice: Choice) {
		close();
		if (choice === 'advanced') {
			onAdvancedSearch(query);
		} else {
			searchQuery = choice.result.title;
			onSelect(choice.result);
		}
	}

	function handleInput(event: Event & { currentTarget: HTMLInputElement }) {
		active = undefined;
		open = true;
		void onSearch(event.currentTarget.value.trim());
	}

	async function handleKeydown(event: KeyboardEvent) {
		if (event.isComposing) return;
		if (event.key === 'Escape' && expanded) {
			event.stopPropagation();
			close();
			return;
		}
		if (event.key === 'Enter' && query) {
			event.preventDefault();
			choose(expanded && activeIndex >= 0 ? choices[activeIndex] : 'advanced');
			return;
		}
		if (query.length < 2 || (event.key !== 'ArrowDown' && event.key !== 'ArrowUp')) return;
		event.preventDefault();
		open = true;
		const next = event.key === 'ArrowDown' ? activeIndex + 1 : Math.max(activeIndex, 0) - 1;
		active = choices[(next + choices.length) % choices.length];
		await tick();
		if (activeId) document.getElementById(activeId)?.scrollIntoView({ block: 'nearest' });
	}
</script>

<div class="relative min-w-0">
	<Label class="sr-only" for="global-search">Search</Label>
	<SearchIcon
		aria-hidden="true"
		class="pointer-events-none absolute top-1/2 left-3 z-10 size-4 -translate-y-1/2 text-muted-foreground"
	/>
	<Input
		id="global-search"
		role="combobox"
		aria-autocomplete="list"
		aria-expanded={expanded}
		aria-controls={expanded ? listId : undefined}
		aria-activedescendant={activeId}
		bind:value={searchQuery}
		class="bg-card pl-9"
		placeholder="Search Movies & TV"
		autocomplete="off"
		onfocus={() => (open = true)}
		onclick={() => (open = true)}
		oninput={handleInput}
		onkeydown={handleKeydown}
		onblur={close}
	/>
	<span role="status" class="sr-only">{expanded ? matches : ''}</span>
	{#if expanded}
		<div
			class="absolute inset-x-0 top-[calc(100%+6px)] z-20 max-h-[min(560px,calc(100dvh-84px))] overflow-auto rounded-md border border-border bg-popover p-1.5 text-popover-foreground shadow-md"
		>
			{#if !count}
				<div aria-hidden="true" class="px-2 py-1 text-xs font-bold text-muted-foreground uppercase">
					{emptyMessage}
				</div>
			{/if}
			<div
				id={listId}
				role="listbox"
				tabindex={-1}
				aria-label="Search suggestions"
				onpointerdown={(event) => event.preventDefault()}
			>
				{#each sections as section (section)}
					<div
						role="group"
						aria-label={section.sourceName}
						class="grid gap-1 border-t border-border py-1 first:border-t-0"
					>
						<div
							aria-hidden="true"
							class="px-2 py-1 text-xs font-bold text-muted-foreground uppercase"
						>
							{section.sourceName}
						</div>
						{#each section.options as option (option)}
							{@const result = option.result}
							{@const poster = mediaImageUrl(result.posterPath, 'w92')}
							<Button
								id="{listId}-{option.index}"
								tabindex={-1}
								variant="ghost"
								role="option"
								aria-selected={active === option}
								class="grid h-auto min-h-14 w-full min-w-0 grid-cols-[34px_minmax(0,1fr)] items-center gap-2.5 rounded-sm px-2 py-1.5 text-left aria-selected:bg-accent aria-selected:ring-1 aria-selected:ring-ring"
								onclick={() => choose(option)}
							>
								<span
									aria-hidden="true"
									class="grid h-11 w-[34px] place-items-center overflow-hidden rounded-md border border-border bg-background text-[9px] font-bold text-muted-foreground uppercase"
								>
									{#if poster}
										<img class="size-full object-cover" src={poster} alt="" loading="lazy" />
									{:else}
										{result.type}
									{/if}
								</span>
								<span class="grid min-w-0 gap-px">
									<span class="truncate">{result.title}</span>
									<small class="truncate text-xs font-bold text-muted-foreground">
										{result.type}{result.year ? ` · ${result.year}` : ''}
									</small>
									{#if result.overview}
										<span class="truncate text-xs leading-snug text-muted-foreground"
											>{result.overview}</span
										>
									{/if}
								</span>
							</Button>
						{/each}
					</div>
				{/each}
				<Button
					id="{listId}-{count}"
					role="option"
					aria-selected={active === 'advanced'}
					tabindex={-1}
					variant="ghost"
					class="w-full justify-start border-t border-border px-2 font-semibold text-ring aria-selected:bg-accent aria-selected:ring-1 aria-selected:ring-ring"
					onclick={() => choose('advanced')}
				>
					Advanced search
				</Button>
			</div>
		</div>
	{/if}
</div>
