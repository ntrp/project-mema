<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { prefersReducedMotion } from 'svelte/motion';
	import { fade } from 'svelte/transition';
	import AppDocumentHead from './AppDocumentHead.svelte';
	import ViewFrame from './ViewFrame.svelte';
	import AppNav from '../navigation/AppNav.svelte';
	import { routeStateFromPath } from '$lib/components/app/shell/controller/routeState';
	import { createAppShellController } from '$lib/components/app/shell/controller/index.svelte';
	import { imageUrl } from '$lib/components/app/media/detail/mediaDetail';
	import MediaDeleteModal from '$lib/components/app/media/actions/MediaDeleteModal.svelte';
	import MediaActionModal from '$lib/components/app/media/actions/MediaActionModal.svelte';
	import SidebarMenu from '../navigation/SidebarMenu.svelte';
	import AppAccess from '$lib/features/setup/AppAccess.svelte';
	import { setupAppRoute, setupStepFromUrl } from '$lib/features/setup/steps';
	import NoticeStack from '$lib/components/settings/shared/NoticeStack.svelte';
	import ScrollTopButton from '$lib/components/shared/ScrollTopButton.svelte';
	import * as Sidebar from '$lib/components/ui/sidebar';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { setAppShellContext } from '$lib/features/app/appShellContext';
	import { createMediaItemsQuery } from '$lib/features/library/queries.svelte';
	import {
		createMetadataDetailQuery,
		createPersonDetailQuery
	} from '$lib/features/media/queries.svelte';
	import type { MediaItem, PersonAppearance } from '$lib/settings/types';
	let { children } = $props();
	const route = $derived(routeStateFromPath(page.url.pathname, page.params, page.url.searchParams));
	// svelte-ignore state_referenced_locally
	let app = $state(createAppShellController(route));
	setAppShellContext(app);
	const activeRoute = $derived(
		!app.authenticated || app.setupStatus?.completed === true
			? route
			: setupAppRoute(
					app.isAdmin ? app.setupStatus : undefined,
					app.isAdmin ? setupStepFromUrl(page.url) : undefined
				)
	);
	const library = createMediaItemsQuery(
		() =>
			app.authenticated &&
			app.activeView === 'home' &&
			['movies', 'series'].includes(app.activeHomeSection)
	);
	const metadata = createMetadataDetailQuery({
		provider: () => app.route.metadataProvider,
		type: () => app.route.metadataType,
		id: () => app.route.metadataExternalId
	});
	const person = createPersonDetailQuery(
		() => app.route.personProvider,
		() => app.route.personId
	);
	let personBackdropIndex = $state(0);
	const personBackdropPaths = $derived(personAppearanceBackdrops());
	const mainBackdropUrl = $derived(imageUrl(activeMainBackdropPath(), 'original'));

	onMount(() => {
		void app.initialise();
	});

	$effect(syncEvents);
	$effect(syncRoute);
	$effect(rotateBackdrops);

	function syncEvents() {
		if (app.authenticated && app.setupStatus?.completed === true) {
			app.connectEvents();
			return app.disconnectEvents;
		}
	}

	function syncRoute() {
		void app.applyRoute(activeRoute);
	}

	function rotateBackdrops() {
		const paths = personBackdropPaths;
		personBackdropIndex = 0;
		if (app.activeView !== 'person-detail' || paths.length < 2 || prefersReducedMotion.current)
			return;
		const interval = window.setInterval(() => {
			personBackdropIndex = (personBackdropIndex + 1) % paths.length;
		}, 6000);
		return () => window.clearInterval(interval);
	}

	function personAppearanceBackdrops(): string[] {
		const appearances: PersonAppearance[] = person.data?.appearances ?? [];
		const paths = appearances
			.map((appearance: PersonAppearance) => appearance.backdropPath)
			.filter((path: string | undefined): path is string => Boolean(path));
		return paths.filter((path: string, index: number) => paths.indexOf(path) === index);
	}

	function activeMainBackdropPath() {
		if (app.activeView === 'person-detail') {
			return personBackdropPaths[personBackdropIndex % personBackdropPaths.length];
		}
		if (app.activeView === 'media-people') {
			return (library.data ?? []).find((item) => item.id === app.selectedMediaItemId)?.backdropPath;
		}
		if (app.activeView === 'metadata-detail' || app.activeView === 'related-section') {
			return metadata.data?.backdropPath;
		}
		if (!app.selectedMediaItemId || !['movies', 'series'].includes(app.activeHomeSection)) {
			return undefined;
		}
		return (library.data ?? []).find(
			(item: MediaItem) =>
				item.id === app.selectedMediaItemId &&
				item.type === (app.activeHomeSection === 'movies' ? 'movie' : 'serie')
		)?.backdropPath;
	}
</script>

<AppDocumentHead />

<Tooltip.Provider>
	<AppAccess>
		{#snippet setup()}
			{@render children?.()}
		{/snippet}
		<a class="skip-link" href="#main-content">Skip to content</a>
		<Sidebar.Provider>
			<SidebarMenu
				title="mema"
				items={app.primaryItems}
				active={app.activePrimarySection}
				activeSubmenu={app.activeSubmenuSection}
				onSelect={app.selectPrimarySection}
				onSubmenuSelect={app.selectSubmenuSection}
			/>
			<Sidebar.Inset class="min-w-0">
				<AppNav
					bind:searchQuery={app.searchQuery}
					currentUser={app.currentUser}
					groups={app.autocompleteGroups}
					loading={app.loadingAutocomplete}
					onSearch={app.autocompleteMedia}
					onSelect={app.selectAutocompleteResult}
					onAdvancedSearch={app.openAdvancedSearch}
					onProfile={app.showProfile}
					onLogout={app.logout}
					showNotifications={app.isAdmin}
				/>
				<ViewFrame>
					{#if mainBackdropUrl}
						{#key mainBackdropUrl}
							<div
								class="pointer-events-none absolute inset-x-0 top-0 z-0 h-[min(620px,64vh)] mask-[linear-gradient(to_bottom,black_0%,black_70%,transparent_100%)]"
								transition:fade={{ duration: prefersReducedMotion.current ? 0 : 650 }}
							>
								<img
									class="absolute inset-x-0 top-0 h-full w-full object-cover opacity-30"
									src={mainBackdropUrl}
									alt=""
								/>
								<div
									class="absolute inset-0 bg-linear-to-b from-background/10 via-background/45 to-background"
								></div>
							</div>
						{/key}
					{/if}
					<div class="relative z-1 min-w-0">
						{@render children?.()}
					</div>
				</ViewFrame>
			</Sidebar.Inset>
		</Sidebar.Provider>
		{#if app.activeMediaCandidate}
			<MediaActionModal
				candidate={app.activeMediaCandidate}
				isAdmin={app.isAdmin}
				libraryFolders={app.libraryFolders}
				qualityProfiles={app.mediaProfiles}
				tags={app.tags}
				saving={app.savingMediaAction}
				onClose={app.closeMediaAction}
				onConfirm={app.confirmMediaAction}
			/>
		{/if}
		{#if app.mediaDeleteCandidate}
			<MediaDeleteModal
				item={app.mediaDeleteCandidate}
				deleting={app.deletingMediaItemId === app.mediaDeleteCandidate.id}
				onClose={app.closeMediaDelete}
				onDelete={app.confirmMediaDelete}
			/>
		{/if}
		<ScrollTopButton />
	</AppAccess>

	<NoticeStack message={app.message} errorMessage={app.errorMessage} onDismiss={app.clearNotice} />
</Tooltip.Provider>
