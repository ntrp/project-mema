<script lang="ts">
	import { resolve } from '$app/paths';
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
	import CodeXml from '@lucide/svelte/icons/code-xml';
	import { Button } from '$lib/components/ui/button';
	import { Separator } from '$lib/components/ui/separator';

	import * as Sidebar from '$lib/components/ui/sidebar';
	import LivePulseDot from '$lib/components/shared/LivePulseDot.svelte';
	import ScrollTopButton from '$lib/components/shared/ScrollTopButton.svelte';
	import GuideSidebar from './GuideSidebar.svelte';
	import SourceDialog from './SourceDialog.svelte';
	import { catalog } from './catalog';

	let { example = 'buttons' }: { example?: string } = $props();
	const current = $derived(catalog.find((item) => item.id === example));
	let reset = $state(0);
</script>

<svelte:head>
	<title>{current?.name ?? 'Unknown example'} · Style guide · mema</title>
</svelte:head>

<a class="skip-link" href="#example">Skip to example</a>
<Sidebar.Provider>
	<GuideSidebar active={example} />
	<Sidebar.Inset class="min-w-0">
		<header
			class="flex h-16 shrink-0 items-center gap-3 border-b border-sidebar-border px-4 lg:px-7"
		>
			<Sidebar.Trigger aria-label="Toggle navigation" />
			<Separator orientation="vertical" class="mr-1 h-5!" />
			<span class="text-sm font-medium">Style guide</span>
			{#if current}
				<ChevronRight class="hidden size-4 text-muted-foreground sm:block" aria-hidden="true" />
				<span class="hidden text-sm text-muted-foreground sm:block">{current.group}</span>
			{/if}
			<div class="ml-auto hidden items-center gap-2 text-sm text-muted-foreground sm:flex">
				<LivePulseDot /> Demo mode
			</div>
			<Button class="ml-auto sm:ml-2" size="sm" variant="outline" href={resolve('/')}>
				Open app <ArrowUpRight aria-hidden="true" />
			</Button>
		</header>

		<div
			id="example"
			tabindex="-1"
			class="mx-auto w-full max-w-[1120px] px-5 pt-8 pb-20 outline-none sm:px-8 lg:px-12 lg:pt-11"
		>
			{#if current}
				<div class="mb-3 flex flex-wrap items-center justify-between gap-3">
					<h1 class="text-3xl font-semibold tracking-tight sm:text-4xl">{current.name}</h1>
					<div class="flex items-center gap-2">
						<Button variant="ghost" size="sm" onclick={() => reset++}>
							<RotateCcw aria-hidden="true" />Reset
						</Button>
						<SourceDialog load={current.source} title={current.name}>
							<CodeXml aria-hidden="true" />Code
						</SourceDialog>
					</div>
				</div>
				<p class="mb-7 max-w-3xl text-[15px] leading-6 text-muted-foreground">
					{current.description}
				</p>
				<span role="status" class="sr-only">{reset ? `Example reset ${reset}` : ''}</span>
				{#key example + reset}
					<current.demo />
				{/key}
			{:else}
				<h1 class="text-3xl font-semibold">Example unavailable</h1>
				<Button class="mt-4" href={resolve('/style-guide')}>Go to the style guide</Button>
			{/if}
		</div>
		<ScrollTopButton />
	</Sidebar.Inset>
</Sidebar.Provider>
