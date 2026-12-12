<script lang="ts">
	import { onMount } from 'svelte';
	import { createAppShellController } from '$lib/components/app/shell/controller/index.svelte';
	import { routeStateFromPath } from '$lib/components/app/shell/controller/routeState';
	import { setAppShellContext, type AppShellController } from '$lib/features/app/appShellContext';
	import * as Sidebar from '$lib/components/ui/sidebar';
	import ScrollTopButton from '$lib/components/shared/ScrollTopButton.svelte';
	import NoticeStack from '$lib/components/settings/shared/NoticeStack.svelte';
	import ProfileRoute from '$lib/features/profile/ProfileRoute.svelte';
	import TourStepper from './TourStepper.svelte';

	let { ready }: { ready: (_app: AppShellController) => void } = $props();
	const app = createAppShellController(routeStateFromPath('/movies', {}, new URLSearchParams()));
	setAppShellContext(app);
	onMount(() => ready(app));
</script>

<Sidebar.Provider>
	<Sidebar.Trigger aria-label="Toggle sidebar" />
	<TourStepper inSidebar />
	<TourStepper />
	<ProfileRoute />
	<ScrollTopButton />
</Sidebar.Provider>
<NoticeStack message={app.message} errorMessage={app.errorMessage} onDismiss={app.clearNotice} />
