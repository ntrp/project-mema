<script lang="ts">
	import { resolve } from '$app/paths';
	import Compass from '@lucide/svelte/icons/compass';
	import { Button } from '$lib/components/ui/button';
	import { useSidebar } from '$lib/components/ui/sidebar';
	import { getAppShellContext } from '$lib/features/app/appShellContext';

	let { inSidebar = false }: { inSidebar?: boolean } = $props();
	const sidebar = useSidebar();
	const tour = getAppShellContext()?.tour;
	const expanded = $derived(!sidebar.isMobile && sidebar.state === 'expanded');
	const link =
		'rounded-sm underline decoration-primary/60 underline-offset-4 hover:decoration-primary focus-visible:outline-2 focus-visible:outline-ring';

	function reserveSpace(panel: HTMLElement) {
		const root = panel.ownerDocument.documentElement;
		const observer = new globalThis.ResizeObserver(() => {
			root.style.setProperty('--tour-clearance', `${panel.offsetHeight}px`);
		});
		observer.observe(panel);
		return () => {
			observer.disconnect();
			root.style.removeProperty('--tour-clearance');
		};
	}
</script>

{#if tour?.current && tour.state && expanded === inSidebar}
	{@const step = tour.state.step}
	{@const count = tour.steps.length}
	{@const last = step === count}
	<div
		class={['shrink-0 p-2', { docked: !inSidebar }]}
		{@attach inSidebar ? undefined : reserveSpace}
	>
		<section
			aria-label="Guided tour"
			class="grid gap-2 rounded-xl border border-border bg-card p-3 text-card-foreground shadow-lg"
		>
			<div class="flex items-center gap-2 text-xs font-medium text-muted-foreground">
				<Compass class="size-4 text-primary" aria-hidden="true" />
				<span>Step {step} of {count}</span>
				<div class="flex flex-1 gap-1" aria-hidden="true">
					{#each tour.steps as stop, index (stop.title)}
						<span class={['h-1 flex-1 rounded-full', index < step ? 'bg-primary' : 'bg-muted']}
						></span>
					{/each}
				</div>
			</div>
			<div aria-live="polite" aria-atomic="true">
				<h2 class="text-base leading-tight font-semibold">
					<span class="sr-only">Step {step} of {count}. </span>
					<a class={link} href={resolve(tour.current.href)}>{tour.current.title}</a>
					{#if tour.current.href === '/movies'}
						and <a class={link} href={resolve('/series')}>Series</a>
					{/if}
				</h2>
				<p class="mt-1 text-[13px] leading-snug text-muted-foreground">
					{tour.current.description}
				</p>
			</div>
			{#if tour.error}
				<p role="alert" class="text-sm text-destructive">{tour.error}</p>
			{/if}
			<div class="flex flex-wrap items-center gap-1.5">
				<Button
					size="sm"
					variant="ghost"
					class="mr-auto px-2 text-muted-foreground"
					aria-disabled={tour.busy}
					onclick={() => tour.update(step, 'skipped')}>Skip</Button
				>
				<Button
					size="sm"
					variant="outline"
					aria-disabled={tour.busy || step === 1}
					disabled={step === 1}
					onclick={() => tour.update(step - 1)}>Back</Button
				>
				<Button
					size="sm"
					class="min-w-15"
					aria-disabled={tour.busy}
					onclick={() => (last ? tour.update(step, 'completed') : tour.update(step + 1))}
					>{last ? 'Finish' : 'Next'}</Button
				>
			</div>
		</section>
	</div>
{/if}

<style>
	.docked {
		position: fixed;
		left: 0;
		bottom: 0;
		z-index: 9;
		width: min(100%, 22rem);
		padding-bottom: max(0.5rem, env(safe-area-inset-bottom));
	}

	:global(html):has(.docked) {
		scroll-padding-bottom: var(--tour-clearance);
	}

	.docked + :global([data-slot='sidebar-inset']) {
		padding-bottom: var(--tour-clearance);
	}
</style>
