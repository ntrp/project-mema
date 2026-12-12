<script lang="ts">
	import { dev } from '$app/environment';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import EventNotifications from './EventNotifications.svelte';
	import ProfileAvatarPreview from '$lib/components/profile/ProfileAvatarPreview.svelte';
	import AppNavSearch from './AppNavSearch.svelte';
	import { Button } from '$lib/components/ui/button';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import * as Sidebar from '$lib/components/ui/sidebar';
	import type { MediaSearchGroup, MediaSearchResult, UserSummary } from '$lib/settings/types';

	interface Props {
		searchQuery: string;
		currentUser?: UserSummary;
		groups: MediaSearchGroup[];
		loading: boolean;
		onSearch: (_query: string) => void | Promise<void>;
		onSelect: (_result: MediaSearchResult) => void;
		onAdvancedSearch: (_query: string) => void;
		onProfile: () => void;
		onLogout: () => void | Promise<void>;
		showNotifications?: boolean;
	}

	let {
		searchQuery = $bindable(),
		currentUser,
		groups,
		loading,
		onSearch,
		onSelect,
		onAdvancedSearch,
		onProfile,
		onLogout,
		showNotifications = false
	}: Props = $props();

	const profileName = $derived(currentUser?.displayName || currentUser?.username || 'User');
</script>

<header
	class="sticky top-0 z-10 grid h-16 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-2 border-b border-sidebar-border bg-background px-3 sm:gap-4 sm:px-6 lg:px-7"
>
	<Sidebar.Trigger aria-label="Toggle navigation" />
	<AppNavSearch bind:searchQuery {groups} {loading} {onSearch} {onSelect} {onAdvancedSearch} />

	<div role="group" class="flex justify-end gap-2" aria-label="Application actions">
		{#if showNotifications}
			<EventNotifications />
		{/if}
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button
						variant="outline"
						size="icon"
						class="overflow-hidden p-0"
						aria-label="User menu"
						{...props}
					>
						<ProfileAvatarPreview
							compact
							name={profileName}
							pictureUrl={currentUser?.pictureUrl ?? ''}
							username={currentUser?.username ?? ''}
						/>
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end" class="w-44">
				<DropdownMenu.Item onclick={onProfile}>Profile</DropdownMenu.Item>
				{#if dev}
					<DropdownMenu.Item onclick={() => void goto(resolve('/style-guide'))}
						>Style guide</DropdownMenu.Item
					>
				{/if}
				<DropdownMenu.Item onclick={() => void onLogout()}>Logout</DropdownMenu.Item>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</div>
</header>
