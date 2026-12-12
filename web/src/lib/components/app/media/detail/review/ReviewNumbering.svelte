<script lang="ts">
	import ConfirmActionButton from '$lib/components/shared/ConfirmActionButton.svelte';
	import SettingsSelect from '$lib/components/settings/shared/SettingsSelect.svelte';
	import { Label } from '$lib/components/ui/label';
	import { strategies, type Save, type Strategy } from './review';

	let { current, choose }: { current?: Strategy; choose?: Save } = $props();
	let selected = $derived(current);
	const options = Object.entries(strategies).map(([value, label]) => ({ value, label }));
	const fieldId = $props.id();

	function selectStrategy(value: string) {
		if (Object.hasOwn(strategies, value)) selected = value as Strategy;
	}
</script>

<section
	class="grid min-w-0 grid-cols-1 gap-2 rounded-xl border p-3"
	aria-label="Episode numbering"
>
	<p class="text-sm font-semibold wrap-anywhere">
		Current strategy · {current ? strategies[current] : 'None'}
	</p>
	{#if choose}
		<Label for={fieldId}>Numbering strategy</Label>
		<div class="flex min-w-0 flex-wrap items-center gap-2">
			<div
				class="min-w-0 flex-1 basis-64 [&_[data-slot=select-trigger]]:h-auto! [&_[data-slot=select-trigger]]:text-left [&_[data-slot=select-trigger]]:whitespace-normal"
			>
				<SettingsSelect
					id={fieldId}
					value={selected ?? ''}
					{options}
					onValueChange={selectStrategy}
					placeholder="Choose a strategy"
				/>
			</div>
			<ConfirmActionButton
				label="Apply strategy"
				title="Change episode numbering?"
				description={`Use ${selected ? strategies[selected] : ''} for this series? Provider episode numbers will be preserved.`}
				confirmLabel="Use strategy"
				confirmingLabel="Saving…"
				variant="outline"
				disabled={!selected || selected === current}
				onConfirm={() =>
					selected && choose?.({ field: 'numberingStrategy', numberingStrategy: selected })}
			>
				Apply strategy
			</ConfirmActionButton>
		</div>
	{/if}
</section>
