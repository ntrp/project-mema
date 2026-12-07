<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { Snippet } from 'svelte';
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

	$effect(() => {
		if (redirect) void goto(resolve(redirect), { replaceState: true });
	});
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
	<p role="status" class="text-sm text-muted-foreground">Loading app</p>
{/snippet}

{#snippet unavailable()}
	<h1 class="text-3xl font-semibold">Could not check setup</h1>
	<p role="alert" class="text-destructive">{app.setupError}</p>
	<Button onclick={app.initialise}>Retry</Button>
{/snippet}

{#snippet auth()}
	<div class="flex w-[min(100%,420px)] items-center justify-center gap-3">
		<span
			class="grid size-12 place-items-center rounded-md bg-primary text-2xl font-black text-primary-foreground"
			aria-hidden="true">M</span
		>
		<h1 class="m-0 text-[40px] leading-tight font-semibold text-foreground">mema</h1>
	</div>
	<AuthPanel
		{bootstrap}
		busy={app.setupBusy}
		bind:username={app.username}
		bind:password={app.password}
		onLogin={bootstrap ? app.createFirstAdmin : app.login}
	/>
	{#if app.errorMessage}<p role="alert" class="text-destructive">{app.errorMessage}</p>{/if}
	{#if app.setupError}
		<p role="alert" class="text-destructive">{app.setupError}</p>
		<Button variant="outline" disabled={app.setupBusy} onclick={app.initialise}>
			Check setup status
		</Button>
	{/if}
{/snippet}

{#snippet blocked()}
	<h1 class="text-3xl font-semibold">Setup is incomplete</h1>
	<p>An administrator needs to finish setup before you can use Mema.</p>
	<div class="flex gap-2">
		<Button variant="outline" disabled={app.setupBusy} onclick={() => app.refreshSetup()}>
			Check setup status
		</Button>
		<Button disabled={app.setupBusy} onclick={app.logout}>Log out</Button>
	</div>
	{#if app.setupError}<p role="alert" class="text-destructive">{app.setupError}</p>{/if}
{/snippet}
