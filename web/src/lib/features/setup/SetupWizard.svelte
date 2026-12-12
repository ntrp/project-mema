<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import { Button, buttonVariants } from '$lib/components/ui/button';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { getAppShellContext } from '$lib/features/app/appShellContext';
	import DownloadClientsSettingsRoute from '$lib/features/settings/routes/DownloadClientsSettingsRoute.svelte';
	import IndexersSettingsRoute from '$lib/features/settings/routes/IndexersSettingsRoute.svelte';
	import LibrarySettingsRoute from '$lib/features/settings/routes/LibrarySettingsRoute.svelte';
	import MetadataSettingsRoute from '$lib/features/settings/routes/MetadataSettingsRoute.svelte';
	import SettingsFormModal from '$lib/components/settings/shared/SettingsFormModal.svelte';
	import type { MetadataProvider } from '$lib/settings/types';
	import SetupStepRail from './SetupStepRail.svelte';
	import {
		activeSetupStep,
		firstIncompleteSetupStep,
		setupStepFromUrl,
		setupStepResult,
		setupStepUrl,
		type SetupStepId
	} from './steps';

	const app = getAppShellContext();
	let lastSubmittedStep = $state<SetupStepId>();
	let confirmReset = $state(false);
	const selected = $derived(setupStepFromUrl(page.url));
	const step = $derived(activeSetupStep(app.setupStatus, selected));
	const needsRoot = $derived(step.id === 'roots' && app.libraryFolders.length === 0);
	const needsMetadataTest = $derived(
		step.id === 'tmdb' &&
			!app.metadataProviders.some(
				({ id, enabled }: MetadataProvider) =>
					enabled &&
					id !== app.testingMetadataProviderId &&
					id !== app.savingMetadataProviderId &&
					app.metadataProviderTests[id]?.success === true
			)
	);
	const result = $derived(setupStepResult(app.setupStatus, step.id));
	const stepError = $derived(
		(lastSubmittedStep === step.id && app.setupError) ||
			(result && !result.ok && !result.skipped ? result.message : '')
	);

	const rootReason = $derived(needsRoot ? 'Add a root path to continue.' : stepError);
	const defaultUrl = $derived(!selected && !app.setupStatus?.completed ? setupStepUrl(step) : '');

	$effect(syncStepUrl);
	function syncStepUrl() {
		if (defaultUrl) void goto(defaultUrl, { replaceState: true, keepFocus: true, noScroll: true });
	}

	async function advance(skip: boolean) {
		if (app.setupBusy || needsRoot || (!skip && needsMetadataTest)) return;
		const id = step.id;
		lastSubmittedStep = id;
		const status = await app.advanceSetup(id, skip);
		const outcome = setupStepResult(status, id);
		const next = firstIncompleteSetupStep(status);
		if (step.id === id && (outcome?.ok || outcome?.skipped) && next && next.id !== id) {
			await goto(setupStepUrl(next), { noScroll: true });
			globalThis.document.getElementById('setup-step-title')?.focus();
		}
	}

	async function reset() {
		const status = await app.resetSetup();
		if (!status) return;
		confirmReset = false;
		await goto(setupStepUrl(activeSetupStep(status)), { replaceState: true });
	}
</script>

<svelte:head><title>Setup · mema</title></svelte:head>

<main
	class="mx-auto grid min-h-screen w-full max-w-5xl content-start gap-6 bg-background p-4 sm:p-8 lg:max-w-6xl"
>
	<PageHeading
		class="mb-0"
		eyebrow="Getting started"
		title="Set up Mema"
		description="Configure and validate the essentials before using Mema."
	>
		{#snippet actions()}
			<Button variant="outline" disabled={app.setupBusy} onclick={app.logout}>Log out</Button>
		{/snippet}
	</PageHeading>

	{#if app.setupStatus?.completed}
		<div class="grid gap-4">
			<Notice tone="success">Setup is complete.</Notice>
			<div class="flex flex-wrap gap-2">
				<Button href={resolve('/discover')}>Open Mema</Button>
				<Button variant="outline" onclick={() => (confirmReset = true)}>Reset setup</Button>
			</div>
		</div>
	{:else}
		<div class="grid grid-cols-[auto_minmax(0,1fr)] items-start gap-3 sm:gap-8">
			<SetupStepRail status={app.setupStatus} currentStep={step.id} />
			<section
				id="setup-step-panel"
				class="grid min-w-0 grid-cols-1 gap-3"
				aria-labelledby="setup-step-title"
				aria-busy={app.setupBusy}
			>
				<h2 id="setup-step-title" tabindex="-1" class="sr-only">{step.title}</h2>
				<div class="flex flex-wrap items-center justify-end gap-2">
					{#if step.optional}
						<Button
							size="sm"
							variant="outline"
							disabled={app.setupBusy}
							onclick={() => advance(true)}
						>
							Skip
						</Button>
					{/if}
					{#if step.id === 'roots'}
						<Tooltip.Root>
							<Tooltip.Trigger
								type="button"
								class={buttonVariants({
									size: 'sm',
									class: 'aria-disabled:pointer-events-auto aria-disabled:cursor-not-allowed'
								})}
								aria-disabled={needsRoot || app.setupBusy}
								onclick={() => advance(false)}
							>
								{app.setupBusy ? 'Working…' : 'Continue'}
							</Tooltip.Trigger>
							{#if rootReason}<Tooltip.Content>{rootReason}</Tooltip.Content>{/if}
						</Tooltip.Root>
					{:else}
						<Button
							size="sm"
							disabled={app.setupBusy || needsMetadataTest}
							onclick={() => advance(false)}
						>
							{app.setupBusy ? 'Working…' : 'Continue'}
						</Button>
					{/if}
				</div>
				<p class="text-sm leading-relaxed text-muted-foreground">{step.description}</p>
				{#if stepError}
					<Notice>{stepError}</Notice>
				{:else if step.id === 'roots'}
					<p class="sr-only" role="status">{rootReason}</p>
				{/if}
				{#if step.id === 'roots'}
					<LibrarySettingsRoute setup />
				{:else if step.id === 'tmdb'}
					<MetadataSettingsRoute setup />
				{:else if step.id === 'indexer'}
					<IndexersSettingsRoute setup />
				{:else if step.id === 'downloadClient'}
					<DownloadClientsSettingsRoute setup />
				{/if}
			</section>
		</div>
	{/if}
</main>

{#if confirmReset}
	<SettingsFormModal title="Reset setup?" onClose={() => (confirmReset = false)}>
		<div class="grid gap-4">
			<p>This reopens the setup wizard without removing your users or settings.</p>
			{#if app.setupError}<Notice>{app.setupError}</Notice>{/if}
			<div class="flex justify-end gap-2">
				<Button variant="outline" onclick={() => (confirmReset = false)}>Cancel</Button>
				<Button variant="destructive" disabled={app.setupBusy} onclick={reset}>Reset setup</Button>
			</div>
		</div>
	</SettingsFormModal>
{/if}
