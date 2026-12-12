<script lang="ts">
	import { Label } from '$lib/components/ui/label';
	import { Input } from '$lib/components/ui/input';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { gibValue, mbPerMinuteTitle, type SliderField } from './qualitySize';

	interface Props {
		field: SliderField;
		label: string;
		qualityName: string;
		value: number;
		min: number;
		max: number;
		validationError: string;
		onChange: (_field: SliderField, _rawValue: string) => void;
	}
	let { field, label, qualityName, value, min, max, validationError, onChange }: Props = $props();
	const id = $props.id();
	// Keep the text being entered until blur. Formatting "1" as "1.00" here breaks typing "1.25".
	let editing = $state(false);
</script>

<div class="grid min-w-0 gap-1">
	<Label for={id} class="text-xs font-medium text-muted-foreground">{label}</Label>
	<Tooltip.Root>
		<Tooltip.Trigger>
			{#snippet child({ props })}
				<Input
					{...props}
					{id}
					type="number"
					{min}
					{max}
					step={0.01}
					required
					aria-invalid={Boolean(validationError)}
					aria-label={`${qualityName} ${field} size GiB per hour`}
					class="min-w-0 px-1.5 tabular-nums [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none"
					value={editing ? value : gibValue(value)}
					onfocusin={() => {
						editing = true;
					}}
					onfocusout={(event) => {
						if (event.currentTarget.validity.valid) editing = false;
					}}
					oninput={(event) => {
						const input = event.currentTarget;
						if (input.validity.valid) onChange(field, input.value);
					}}
				/>
			{/snippet}
		</Tooltip.Trigger>
		<Tooltip.Content>{mbPerMinuteTitle(label, value)}</Tooltip.Content>
	</Tooltip.Root>
</div>
