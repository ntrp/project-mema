<script lang="ts">
	import { Label } from '$lib/components/ui/label';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import { Input } from '$lib/components/ui/input';
	import { cn } from '$lib/utils';
	import type { CustomFormatSpec, CustomFormatSpecType } from '$lib/settings/types';

	interface Props {
		spec: CustomFormatSpec;
		labelPrefix: string;
		tone: 'include' | 'exclude';
		onChange: (_patch: Partial<CustomFormatSpec>) => void;
		onRemove: () => void;
	}

	const specTypes: { value: CustomFormatSpecType; label: string }[] = [
		{ value: 'releaseTitle', label: 'Release title regex' },
		{ value: 'source', label: 'Source' },
		{ value: 'resolution', label: 'Resolution' },
		{ value: 'quality', label: 'Quality' },
		{ value: 'videoCodec', label: 'Video codec' },
		{ value: 'audioCodec', label: 'Audio codec' },
		{ value: 'releaseGroup', label: 'Release group regex' },
		{ value: 'edition', label: 'Edition regex' },
		{ value: 'indexerFlag', label: 'Indexer flag' },
		{ value: 'language', label: 'Language' }
	];

	let { spec, labelPrefix, tone, onChange, onRemove }: Props = $props();
</script>

<div
	class={cn(
		'grid gap-2 rounded-md border bg-muted/20 p-3',
		tone === 'include' ? 'border-success/40' : 'border-danger/40'
	)}
>
	<div class="grid gap-2 [grid-template-columns:repeat(auto-fit,minmax(min(100%,180px),1fr))]">
		<Input
			value={spec.name}
			type="text"
			placeholder="Label"
			aria-label={`${labelPrefix} condition label`}
			oninput={(event) => onChange({ name: event.currentTarget.value })}
		/>
		<Choice
			label={`${labelPrefix} condition type`}
			options={specTypes}
			value={spec.type}
			onValueChange={(value: string) => onChange({ type: value as CustomFormatSpecType })}
		/>
	</div>

	<Input
		value={spec.value}
		type="text"
		placeholder="Value or regex"
		aria-label={`${labelPrefix} condition value`}
		oninput={(event) => onChange({ value: event.currentTarget.value })}
	/>

	<div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
		<Label class="flex items-center gap-2 text-sm text-muted-foreground">
			<Checkbox
				checked={spec.required}
				onCheckedChange={(checked) => onChange({ required: checked === true })}
			/>
			<span>Required</span>
		</Label>
		<IconButton
			variant="destructive"
			icon={TrashIcon}
			label={`Remove ${labelPrefix.toLowerCase()} condition`}
			onclick={onRemove}
		/>
	</div>
</div>
