<script lang="ts">
	import type { LucideIcon } from '@lucide/svelte';
	import { mergeProps } from 'bits-ui';
	import type { ComponentProps } from 'svelte';
	import { cn } from '$lib/utils';
	import { Button, type ButtonProps, type ButtonSize } from '$lib/components/ui/button';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import ConfirmActionButton from '../ConfirmActionButton.svelte';

	type Confirmation = Pick<
		ComponentProps<typeof ConfirmActionButton>,
		'title' | 'description' | 'confirmLabel' | 'confirmingLabel' | 'cancelLabel'
	>;

	type Props = {
		icon: LucideIcon;
		label: string;
		tooltip?: string;
		class?: string;
		size?: Extract<ButtonSize, `icon${string}`>;
		variant?: ButtonProps['variant'];
		disabled?: boolean;
	} & (
		| { confirm: Confirmation; onclick: () => void | Promise<void> }
		| ({ confirm?: never } & Omit<
				ButtonProps,
				'ref' | 'children' | 'title' | 'aria-label' | 'type'
		  >)
	);

	let {
		icon: Icon,
		label,
		tooltip,
		variant = 'outline',
		size = 'icon-sm',
		class: className,
		disabled = false,
		...action
	}: Props = $props();
</script>

{#if action.confirm}
	<ConfirmActionButton
		{...action.confirm}
		{label}
		tooltip={tooltip ?? label}
		{variant}
		{size}
		class={className}
		{disabled}
		onConfirm={action.onclick}
	>
		<Icon aria-hidden="true" />
	</ConfirmActionButton>
{:else}
	<Tooltip.Root>
		<Tooltip.Trigger {disabled}>
			{#snippet child({ props })}
				<Button
					{...mergeProps(props, action)}
					type="button"
					aria-label={label}
					{variant}
					{size}
					class={cn('motion-safe:aria-busy:[&_svg]:animate-spin', className)}
					{disabled}
				>
					<Icon aria-hidden="true" />
				</Button>
			{/snippet}
		</Tooltip.Trigger>
		<Tooltip.Content>{tooltip ?? label}</Tooltip.Content>
	</Tooltip.Root>
{/if}
