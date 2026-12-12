<script lang="ts">
	import * as Select from '$lib/components/ui/select';
	import { cn } from '$lib/utils';

	type Option = { value: string; label: string; disabled?: boolean };
	interface Props {
		options: readonly (Option | string)[];
		value?: string;
		onValueChange?: (_value: string) => void;
		id?: string;
		label?: string;
		name?: string;
		disabled?: boolean;
		required?: boolean;
		placeholder?: string;
		size?: 'sm' | 'default';
		class?: string;
	}

	let {
		options,
		value = $bindable(''),
		onValueChange,
		id,
		label,
		name,
		disabled = false,
		required = false,
		placeholder = 'Select option',
		size = 'default',
		class: className
	}: Props = $props();

	const items: readonly Option[] = $derived(
		options.map((item) => (typeof item === 'string' ? { value: item, label: item } : item))
	);
	const text = $derived(items.find((option) => option.value === value)?.label ?? placeholder);
</script>

<Select.Root type="single" bind:value {name} {required} {disabled} {onValueChange}>
	<Select.Trigger
		{id}
		{size}
		aria-label={label ? label + ', ' + text : undefined}
		class={cn('w-full min-w-0', className)}
	>
		<span class="truncate">{text}</span>
	</Select.Trigger>
	<Select.Content>
		{#each items as item (item.value)}
			<Select.Item value={item.value} label={item.label} disabled={item.disabled} />
		{/each}
	</Select.Content>
</Select.Root>
