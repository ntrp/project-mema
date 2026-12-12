<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { Snippet } from 'svelte';
	import Brand from '$lib/components/shared/navigation/Brand.svelte';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import AuthPanel from '$lib/components/settings/AuthPanel.svelte';
	import { Button } from '$lib/components/ui/button';
	import { getAppShellContext } from '$lib/features/app/appShellContext';

	let { children, setup }: { children: Snippet; setup: Snippet } = $props();
	const app = getAppShellContext();
	const setupPage = $derived(page.route.id === '/setup');
	const setupRequired = $derived(app.authenticated && app.setupStatus?.completed === false);
	const bootstrap = $derived(!app.authenticated && app.setupStatus?.bootstrapRequired === true);

	const redirect = $derived.by(() => {
		if (app.loading || !app.setupStatus) return;
		if ((setupRequired || bootstrap) && !setupPage) return '/setup';
		if (setupPage && app.authenticated && !app.isAdmin && !setupRequired) {
			return '/discover';
		}
	});

	$effect(redirectToSetup);

	function redirectToSetup() {
		if (redirect) void goto(resolve(redirect), { replaceState: true });
	}
</script>

{#snippet centered(content: Snippet)}
	<main
		class="grid min-h-screen content-center justify-items-center gap-5 bg-background p-4 min-[641px]:p-8"
	>
		{@render content()}
	</main>
{/snippet}

{#if app.loading || (!app.setupStatus && app.setupBusy)}
	{@render centered(loading)}
{:else if !app.setupStatus}
	{@render centered(unavailable)}
{:else if !app.authenticated}
	{@render centered(auth)}
{:else if (setupRequired || setupPage) && app.isAdmin}
	{#if setupPage}
		{@render setup()}
	{:else}
		{@render centered(loading)}
	{/if}
{:else if setupRequired}
	{@render centered(blocked)}
{:else if !setupPage}
	{@render children()}
{/if}

{#snippet loading()}
	<InlineSpinner label="Loading app" />
{/snippet}

{#snippet unavailable()}
	<PageHeading eyebrow="mema" title="Could not check setup" class="mb-0 text-center" />
	<Notice class="w-full max-w-md">{app.setupError}</Notice>
	<Button onclick={app.initialise}>Retry</Button>
{/snippet}

{#snippet auth()}
	<h1><Brand large /></h1>
	<AuthPanel
		{bootstrap}
		busy={app.setupBusy}
		bind:username={app.username}
		bind:password={app.password}
		onLogin={bootstrap ? app.createFirstAdmin : app.login}
	/>
	{#if app.errorMessage}<Notice class="w-full max-w-md">{app.errorMessage}</Notice>{/if}
	{#if app.setupError}
		<Notice class="w-full max-w-md">{app.setupError}</Notice>
		<Button variant="outline" disabled={app.setupBusy} onclick={app.initialise}>
			Check setup status
		</Button>
	{/if}
{/snippet}

{#snippet blocked()}
	<PageHeading eyebrow="mema" title="Setup is incomplete" class="mb-0 text-center" />
	<p>An administrator needs to finish setup before you can use Mema.</p>
	<div class="flex gap-2">
		<Button variant="outline" disabled={app.setupBusy} onclick={() => app.refreshSetup()}>
			Check setup status
		</Button>
		<Button disabled={app.setupBusy} onclick={app.logout}>Log out</Button>
	</div>
	{#if app.setupError}<Notice class="w-full max-w-md">{app.setupError}</Notice>{/if}
{/snippet}
