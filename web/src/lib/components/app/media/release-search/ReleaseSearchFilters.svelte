<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import type {
		ReleaseFilters,
		ReleaseSourceFilter
	} from '$lib/components/app/media/release-display/releaseSearchResults';

	interface Props {
		filters: ReleaseFilters;
		qualityOptions: string[];
		onChange: (_filters: ReleaseFilters) => void;
		onReset: () => void;
	}

	let { filters, qualityOptions, onChange, onReset }: Props = $props();

	function patch(patchValue: Partial<ReleaseFilters>) {
		onChange(normalizedFilters({ ...filters, ...patchValue }));
	}

	const uid = $props.id();
	const protocols = [
		{ value: 'all', label: 'All' },
		{ value: 'usenet', label: 'USENET' },
		{ value: 'torrent', label: 'TORRENT' }
	];
	const qualities = $derived([
		{ value: 'all', label: 'All qualities' },
		...qualityOptions.map((quality) => ({ value: quality, label: quality }))
	]);

	function scrollNumber(
		event: globalThis.WheelEvent,
		key: 'minSize' | 'maxSize' | 'minScore' | 'maxScore',
		baseStep: number,
		shiftStep: number,
		minimum?: number
	) {
		event.preventDefault();
		const current = Number(filters[key]);
		const direction = event.deltaY < 0 ? 1 : -1;
		const step = event.shiftKey ? shiftStep : baseStep;
		let next = (Number.isFinite(current) ? current : 0) + direction * step;
		if (minimum !== undefined) {
			next = Math.max(minimum, next);
		}
		patch({ [key]: formattedNumber(next) });
	}

	function normalizedFilters(next: ReleaseFilters) {
		return normalizePair(
			normalizePair(next, 'minSize', 'maxSize', 0.1),
			'minScore',
			'maxScore',
			100
		);
	}

	function normalizePair(
		filtersValue: ReleaseFilters,
		minKey: 'minSize' | 'minScore',
		maxKey: 'maxSize' | 'maxScore',
		step: number
	) {
		const min = finiteNumber(filtersValue[minKey]);
		const max = finiteNumber(filtersValue[maxKey]);
		if (min === undefined || max === undefined || max > min) {
			return filtersValue;
		}
		return { ...filtersValue, [maxKey]: formattedNumber(min + step) };
	}

	function finiteNumber(value: string) {
		if (value.trim() === '') return undefined;
		const parsed = Number(value);
		return Number.isFinite(parsed) ? parsed : undefined;
	}

	function formattedNumber(value: number) {
		return String(Number(value.toFixed(2)));
	}
</script>

{#snippet range(label: string, field: 'Size' | 'Score')}
	<fieldset class="grid min-w-0 gap-1.5">
		<legend class="mb-1.5 text-sm font-medium">{label}</legend>
		<div class="grid grid-cols-2 gap-2">
			{#each ['min', 'max'] as edge (edge)}
				{@const key = (edge + field) as 'minSize' | 'maxSize' | 'minScore' | 'maxScore'}
				<Input
					type="number"
					aria-label={`${edge === 'min' ? 'Minimum' : 'Maximum'} ${label}`}
					min={field === 'Size' ? 0 : undefined}
					step={field === 'Size' ? 0.1 : 1}
					placeholder={edge === 'min' ? 'Min' : 'Max'}
					value={filters[key]}
					oninput={(event) => patch({ [key]: event.currentTarget.value })}
					onwheel={(event) =>
						field === 'Size'
							? scrollNumber(event, key, 0.1, 1, 0)
							: scrollNumber(event, key, 100, 1000)}
				/>
			{/each}
		</div>
	</fieldset>
{/snippet}

<div
	class="grid min-w-0 gap-3 rounded-md border p-3 sm:grid-cols-2 lg:grid-cols-[9rem_1fr_1fr_12rem_auto] lg:items-end"
>
	<div class="grid gap-1.5">
		<Label for={`${uid}-protocol`}>Protocol</Label>
		<Choice
			id={`${uid}-protocol`}
			value={filters.source}
			options={protocols}
			onValueChange={(source) => patch({ source: source as ReleaseSourceFilter })}
		/>
	</div>
	{@render range('Size GiB', 'Size')}
	{@render range('Score', 'Score')}
	<div class="grid gap-1.5">
		<Label for={`${uid}-quality`}>Quality</Label>
		<Choice
			id={`${uid}-quality`}
			value={filters.quality}
			options={qualities}
			onValueChange={(quality) => patch({ quality })}
		/>
	</div>
	<Button variant="outline" onclick={onReset}>Reset</Button>
</div>
