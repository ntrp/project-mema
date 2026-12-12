<script lang="ts">
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import { Slider } from '$lib/components/ui/slider';
	import * as Table from '$lib/components/ui/table';
	import type { QualitySizeSetting } from '$lib/settings/types';
	import QualitySizeField from './QualitySizeField.svelte';
	import {
		fields,
		nextSliderQuality,
		rowError,
		sliderMaxGibPerHour,
		sliderStepGibPerHour,
		sliderValues,
		type SliderField
	} from './qualitySize';

	interface Props {
		quality: QualitySizeSetting;
		onChange: (_quality: QualitySizeSetting) => void;
	}
	let { quality, onChange }: Props = $props();
	const validationError = $derived(rowError(quality));
	const values = $derived(sliderValues(quality));
	const labels = ['Min', 'Preferred', 'Max'];
	const bounds = $derived<[number, number][]>([
		[0, values.preferred],
		[values.minimum, values.maximum],
		[
			quality.preferredSizeMbPerMinute == null ? values.minimum : values.preferred,
			sliderMaxGibPerHour
		]
	]);
	function update(field: SliderField, raw: string) {
		onChange(nextSliderQuality(quality, field, raw));
	}
	function valueText(amount: number, index: number) {
		if (index === 1 && quality.preferredSizeMbPerMinute == null) return 'No preference';
		if (index === 2 && quality.maximumSizeMbPerMinute == null) return 'Unlimited';
		return `${amount} GiB per hour`;
	}
</script>

<Table.Row class="max-sm:grid max-sm:grid-cols-1 max-sm:py-2">
	<Table.Head scope="row" class="h-auto font-semibold whitespace-normal sm:w-[18%] sm:min-w-28">
		<span class="block wrap-anywhere">{quality.name}</span>
		<span class="block text-xs font-normal text-muted-foreground max-sm:hidden"
			>{quality.qualityId}</span
		>
	</Table.Head>
	<Table.Cell class="whitespace-normal"
		><div class="@container">
			<div
				class="grid min-w-0 items-center gap-x-6 gap-y-2 @min-[38rem]:grid-cols-[minmax(12rem,1fr)_21rem]"
			>
				<Slider
					value={fields.map((field) => values[field])}
					max={sliderMaxGibPerHour}
					step={sliderStepGibPerHour}
					logarithmic
					bounds={(index) => bounds[index]}
					ariaLabel={`${quality.name} size limits`}
					thumbLabels={[...fields]}
					{valueText}
					thumbClass={(i) => (i === 1 ? 'bg-primary border-primary-foreground' : '')}
					onValueChange={(next, index) => update(fields[index], String(next[index]))}
				/>
				<div class="grid min-w-0 grid-cols-3 gap-2">
					{#each fields as field, i (field)}
						<QualitySizeField
							{field}
							label={labels[i]}
							qualityName={quality.name}
							value={values[field]}
							min={bounds[i][0]}
							max={bounds[i][1]}
							{validationError}
							onChange={update}
						/>
					{/each}
				</div>
			</div>
		</div>
		{#if validationError}<Notice class="mt-2 p-2 text-xs">{validationError}</Notice>{/if}
	</Table.Cell>
</Table.Row>
