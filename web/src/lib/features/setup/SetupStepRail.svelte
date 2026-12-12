<script lang="ts">
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import CircleDashedIcon from '@lucide/svelte/icons/circle-dashed';
	import CircleDotIcon from '@lucide/svelte/icons/circle-dot';
	import CircleMinusIcon from '@lucide/svelte/icons/circle-minus';
	import type { SetupStatus } from './api';
	import { setupStepResult, setupSteps, setupStepUrl, type SetupStepId } from './steps';

	let {
		status,
		currentStep
	}: {
		status?: SetupStatus;
		currentStep: SetupStepId;
	} = $props();

	const icons = {
		Current: CircleDotIcon,
		Passed: CircleCheckIcon,
		Skipped: CircleMinusIcon,
		Pending: CircleDashedIcon
	};
</script>

<ol role="list" aria-label="Setup steps" class="text-xs leading-4 sm:text-sm">
	{#each setupSteps as step (step.id)}
		{@const { id, title } = step}
		{@const current = id === currentStep}
		{@const result = setupStepResult(status, id)}
		{@const state = result?.skipped
			? 'Skipped'
			: result?.ok
				? 'Passed'
				: current
					? 'Current'
					: 'Pending'}
		{@const Icon = icons[state]}
		{@const canRevisit = state === 'Passed' || state === 'Skipped'}
		<li
			class="relative pb-2 before:absolute before:top-3 before:-bottom-3 before:left-2 before:border-l before:border-border last:pb-0 last:before:hidden"
		>
			<a
				href={canRevisit ? setupStepUrl(step) : undefined}
				role={canRevisit ? undefined : 'link'}
				aria-disabled={canRevisit ? undefined : true}
				data-sveltekit-keepfocus
				data-sveltekit-noscroll
				aria-current={current ? 'step' : undefined}
				aria-controls={canRevisit ? 'setup-step-panel' : undefined}
				aria-label={title}
				aria-describedby={`setup-step-${id}-status`}
				class={[
					'relative flex min-h-8 w-full items-center gap-1.5 rounded-sm pr-1 text-left text-muted-foreground aria-[current=step]:font-semibold aria-[current=step]:text-link sm:gap-2',
					canRevisit
						? 'hover:text-primary-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none'
						: 'cursor-default'
				]}
			>
				<Icon aria-hidden="true" class="size-4 shrink-0 rounded-full bg-background" />
				{title}
				<span id={`setup-step-${id}-status`} class="sr-only">{state}</span>
			</a>
		</li>
	{/each}
</ol>
