<script lang="ts">
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import type { SeasonOption } from '$lib/components/app/media/release-override/releaseOverrideSeriesOptions';

	interface Props {
		value: string;
		label: string;
		seasons: SeasonOption[];
		onChange: (_value: string) => void;
	}

	let { value, label, seasons, onChange }: Props = $props();
</script>

<div class="grid gap-1.5">
	<Label for="override-season">Season</Label>
	{#if seasons.length > 0}
		<Choice
			id="override-season"
			placeholder={label || 'Season'}
			options={seasons}
			{value}
			onValueChange={onChange}
		/>
	{:else}
		<Input
			id="override-season"
			type="number"
			min="0"
			step="1"
			{value}
			oninput={(event) => onChange(event.currentTarget.value)}
		/>
	{/if}
</div>
