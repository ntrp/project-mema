<script lang="ts">
	import ActivityIcon from '@lucide/svelte/icons/clock-3';
	import CompassIcon from '@lucide/svelte/icons/compass';
	import ComputerIcon from '@lucide/svelte/icons/monitor';
	import EyeOffIcon from '@lucide/svelte/icons/eye-off';
	import MoviesIcon from '@lucide/svelte/icons/clapperboard';
	import SettingsIcon from '@lucide/svelte/icons/settings';
	import SeriesIcon from '@lucide/svelte/icons/tv';
	import { resolve } from '$app/paths';
	import * as Sidebar from '$lib/components/ui/sidebar';

	import TourStepper from '$lib/features/tour/TourStepper.svelte';
	import type { PrimaryItem } from './appNavigation';
	import Brand from '$lib/components/shared/navigation/Brand.svelte';

	interface Props {
		title: string;
		items: readonly PrimaryItem[];
		active: string;
		activeSubmenu?: string;
		onSelect: (_value: string) => void;
		onSubmenuSelect?: (_value: string) => void;
	}

	let { title, items, active, activeSubmenu, onSelect, onSubmenuSelect }: Props = $props();
	const sidebar = Sidebar.useSidebar();

	function navigate(event: MouseEvent, value: string, submenu = false) {
		if (
			event.defaultPrevented ||
			event.button ||
			event.metaKey ||
			event.ctrlKey ||
			event.shiftKey ||
			event.altKey
		)
			return;
		sidebar.setOpenMobile(false);
		const select = submenu ? onSubmenuSelect : onSelect;
		if (!select) return;
		// The selection action calls goto. Keep the link for modified clicks and copying.
		event.preventDefault();
		select(value);
	}

	const menuIcons: Record<PrimaryItem['icon'], typeof CompassIcon> = {
		discover: CompassIcon,
		movies: MoviesIcon,
		series: SeriesIcon,
		activity: ActivityIcon,
		settings: SettingsIcon,
		computer: ComputerIcon,
		visibility_off: EyeOffIcon
	};
</script>

<Sidebar.Root collapsible="icon">
	<nav class="flex h-full min-h-0 flex-col" aria-label="Main">
		<Sidebar.Header class="px-4 pt-4 pb-2 group-data-[collapsible=icon]:px-2">
			<a
				class="flex w-fit rounded-lg p-1 focus-visible:outline-2 focus-visible:outline-ring group-data-[collapsible=icon]:p-0"
				href={resolve('/discover')}
				aria-label={title}
				onclick={(event) => navigate(event, 'discover')}
			>
				<Brand {title} />
			</a>
		</Sidebar.Header>
		<Sidebar.Content>
			<Sidebar.Group class="px-3 group-data-[collapsible=icon]:px-2">
				<Sidebar.GroupContent>
					<Sidebar.Menu id="primary-menu" class="gap-1">
						{#each items as item (item.value)}
							{@const itemActive = active === item.value}
							{@const pageActive = itemActive && !item.children?.length}
							{@const Icon = menuIcons[item.icon]}
							<Sidebar.MenuItem>
								<Sidebar.MenuButton
									isActive={itemActive}
									tooltipContent={item.label}
									class="group-data-[collapsible=icon]:mx-auto group-data-[collapsible=icon]:justify-center"
								>
									{#snippet child({ props })}
										<a
											{...props}
											href={resolve(item.href as '/discover')}
											aria-label={item.label}
											aria-current={pageActive ? 'page' : undefined}
											onclick={(event) => navigate(event, item.value)}
										>
											<Icon aria-hidden="true" />
											<span class="group-data-[collapsible=icon]:hidden">{item.label}</span>
										</a>
									{/snippet}
								</Sidebar.MenuButton>

								{#if itemActive && item.children?.length}
									<Sidebar.MenuSub aria-label={`${item.label} sections`}>
										{#each item.children as child (child.value)}
											{@const childActive = activeSubmenu === child.value}
											<Sidebar.MenuSubItem>
												<Sidebar.MenuSubButton
													href={resolve(child.href as '/discover')}
													isActive={childActive}
													aria-current={childActive ? 'page' : undefined}
													class="h-8"
													onclick={(event) => navigate(event, child.value, true)}
												>
													<span>{child.label}</span>
												</Sidebar.MenuSubButton>
											</Sidebar.MenuSubItem>
										{/each}
									</Sidebar.MenuSub>
								{/if}
							</Sidebar.MenuItem>
						{/each}
					</Sidebar.Menu>
				</Sidebar.GroupContent>
			</Sidebar.Group>
		</Sidebar.Content>
	</nav>
	<TourStepper inSidebar />
	<Sidebar.Rail />
</Sidebar.Root>
<TourStepper />
