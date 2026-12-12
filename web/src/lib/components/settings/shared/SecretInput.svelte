<script lang="ts">
	import { Label } from '$lib/components/ui/label';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import EyeOffIcon from '@lucide/svelte/icons/eye-off';
	import type { HTMLInputAttributes } from 'svelte/elements';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import { Input } from '$lib/components/ui/input';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { cn } from '$lib/utils';

	type Props = Omit<HTMLInputAttributes, 'type' | 'value' | 'files'> & {
		label?: string;
		value?: string;
		onValueChange?: (_value: string) => void;
	};

	const generatedId = $props.id();
	let {
		label: fieldLabel,
		id,
		value = $bindable(''),
		onValueChange,
		class: className,
		disabled,
		...restProps
	}: Props = $props();

	const inputId = $derived(id ?? generatedId);
	let visible = $state(false);
	const label = $derived(visible ? 'Hide secret' : 'Show secret');
	const Icon = $derived(visible ? EyeOffIcon : EyeIcon);

	function updateValue(event: Event & { currentTarget: HTMLInputElement }) {
		onValueChange?.(event.currentTarget.value);
	}
</script>

<div class={fieldLabel ? 'grid gap-1.5' : 'contents'}>
	{#if fieldLabel}<Label for={inputId}>{fieldLabel}</Label>{/if}
	<div class="relative">
		<Input
			{...restProps}
			id={inputId}
			{disabled}
			class={cn('pr-10', className)}
			type={visible ? 'text' : 'password'}
			bind:value
			oninput={updateValue}
		/>
		<div class="absolute inset-y-0 right-1 flex items-center">
			<Tooltip.Provider>
				<IconButton
					icon={Icon}
					aria-controls={inputId}
					variant="ghost"
					size="icon-xs"
					{label}
					disabled={disabled ?? false}
					onclick={() => (visible = !visible)}
				/>
			</Tooltip.Provider>
		</div>
	</div>
</div>
