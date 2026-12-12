<script lang="ts">
	import Search from '@lucide/svelte/icons/search';
	import Brand from '$lib/components/shared/navigation/Brand.svelte';
	import { resolve } from '$app/paths';
	import { Button } from '$lib/components/ui/button';
	import * as Sidebar from '$lib/components/ui/sidebar';
	import { groups, matches } from './catalog';

	let { active }: { active: string } = $props();
	const sidebar = Sidebar.useSidebar();
	let query = $state('');
	const results = $derived(matches(query));

	function closeMenu() {
		sidebar.setOpenMobile(false);
	}
</script>

<Sidebar.Root>
	<nav
		class="flex h-full flex-col"
		aria-label="Style guide"
		inert={!sidebar.isMobile && !sidebar.open}
	>
		<Sidebar.Header class="gap-5 px-4 pt-5 pb-2">
			<div class="flex px-1"><Brand /></div>
			<div class="relative">
				<Search
					class="pointer-events-none absolute top-2.5 left-3 size-4 text-muted-foreground"
					aria-hidden="true"
				/>
				<Sidebar.Input
					class="h-9 border-border bg-card pl-9"
					type="search"
					aria-label="Search components"
					placeholder="Search components"
					bind:value={query}
				/>
			</div>
		</Sidebar.Header>

		<Sidebar.Content>
			<div class="px-3 pb-5">
				{#each groups as group (group)}
					{@const items = results.filter((item) => item.group === group)}
					{#if items.length}
						<Sidebar.Group class="gap-1 px-0 py-2">
							<Sidebar.GroupLabel
								class="px-3 text-[11px] font-semibold tracking-widest text-muted-foreground uppercase"
								>{group}</Sidebar.GroupLabel
							>
							<Sidebar.Menu class="gap-0.5">
								{#each items as item (item.id)}
									<Sidebar.MenuItem>
										<Sidebar.MenuButton isActive={active === item.id}>
											{#snippet child({ props })}
												<a
													{...props}
													href={resolve('/style-guide/[[example]]', { example: item.id })}
													aria-current={active === item.id ? 'page' : undefined}
													onclick={closeMenu}
												>
													<item.icon aria-hidden="true" />
													<span>{item.name}</span>
												</a>
											{/snippet}
										</Sidebar.MenuButton>
									</Sidebar.MenuItem>
								{/each}
							</Sidebar.Menu>
						</Sidebar.Group>
					{/if}
				{/each}
				<p
					role="status"
					class={results.length ? 'sr-only' : 'px-2 pt-5 text-sm text-muted-foreground'}
				>
					{results.length ? `${results.length} examples` : 'No matching examples'}
				</p>
				{#if !results.length}
					<Button variant="link" onclick={() => (query = '')}>Clear search</Button>
				{/if}
			</div>
		</Sidebar.Content>
	</nav>
</Sidebar.Root>
