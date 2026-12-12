<script lang="ts">
	import CheckCircleIcon from '@lucide/svelte/icons/check-circle';
	import ClockIcon from '@lucide/svelte/icons/clock';
	import CircleDashedIcon from '@lucide/svelte/icons/circle-dashed';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { badgeVariants } from '$lib/components/ui/badge';
	import PackageIcon from '@lucide/svelte/icons/package';
	import type { MediaFileRow } from '../mediaFiles';
	import type { MediaFileDetailRow } from '$lib/components/app/media/files/mediaFileDetails';

	type Container = NonNullable<MediaFileRow['requirements']>['container'];
	type Props =
		| { row: MediaFileDetailRow; container?: never }
		| { container: Container; row?: never };
	let { row, container }: Props = $props();

	const variants = {
		matching: 'success',
		pending_operation: 'info',
		missing_placeholder: 'destructive',
		unwanted: 'pending',
		partial: 'pending',
		satisfied: 'success',
		pending: 'info',
		missing: 'destructive',
		ignored: 'muted'
	} as const;
	const state = $derived(container?.state ?? row?.visualState);
	const label = $derived(container?.label ?? row?.statusLabel);
	const title = $derived(container ? `Container ${container.label}` : row?.operationLabel);
	const details = $derived(container?.details ?? row?.details ?? []);
	const Icon = $derived(
		container
			? PackageIcon
			: state === 'matching'
				? CheckCircleIcon
				: state === 'pending_operation'
					? ClockIcon
					: state === 'missing_placeholder'
						? CircleDashedIcon
						: TriangleAlertIcon
	);
	function stop(event: Event) {
		event.stopPropagation();
	}
</script>

{#if state && state !== 'satisfied' && state !== 'ignored'}
	<Tooltip.Root>
		<Tooltip.Trigger
			class={badgeVariants({ variant: variants[state], class: 'min-h-6 gap-1' })}
			onclick={stop}
			onkeydown={stop}
		>
			<Icon aria-hidden="true" />
			<span>{label}</span>
		</Tooltip.Trigger>
		<Tooltip.Content class="max-w-96">
			<div class="grid gap-1">
				{#if title}
					<strong>{title}</strong>
				{/if}
				<ul class="list-disc space-y-1 pl-4">
					{#each details as detail (detail)}
						<li>{detail}</li>
					{/each}
				</ul>
			</div>
		</Tooltip.Content>
	</Tooltip.Root>
{/if}
