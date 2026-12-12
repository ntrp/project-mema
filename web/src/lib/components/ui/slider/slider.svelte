<script lang="ts">
	import { cn, elementRef } from '$lib/utils';
	import { keyValue, sliderScale } from './scale';

	interface Props {
		value: number[];
		min?: number;
		max?: number;
		step?: number;
		logarithmic?: boolean;
		disabled?: boolean;
		ariaLabel: string;
		thumbLabels?: string[];
		valueText?: (_value: number, _index: number) => string;
		onValueChange?: (_value: number[], _index: number) => void;
		bounds?: (_index: number) => [number, number];
		onValueCommit?: (_value: number[]) => void;
		ref?: HTMLElement | null;
		class?: string;
		thumbClass?: (_index: number) => string;
	}

	let {
		value,
		min = 0,
		max = 100,
		step = 1,
		logarithmic = false,
		disabled = false,
		ariaLabel,
		thumbLabels,
		valueText,
		bounds,
		onValueChange,
		onValueCommit,
		ref = $bindable(null),
		class: className,
		thumbClass
	}: Props = $props();

	const setRef = elementRef(
		() => ref,
		(node) => (ref = node)
	);
	const scale = $derived(sliderScale(min, max, step, value.length, logarithmic));
	const positions = $derived(value.map(scale.position));
	const start = $derived(value.length === 1 ? scale.position(min, 0) : positions[0]);
	const end = $derived(positions.at(-1));
	let drag: { id: number; index: number; left: number; width: number; last?: number[] } | undefined;

	function limits(index: number): [number, number] {
		return bounds?.(index) ?? [value[index - 1] ?? min, value[index + 1] ?? max];
	}
	function update(index: number, next: number) {
		const [low, high] = limits(index);
		const result = Math.min(high, Math.max(low, Number(next.toFixed(8))));
		if (result === value[index]) return;
		const values = value.map((item, i) => (i === index ? result : item));
		onValueChange?.(values, index);
		return values;
	}

	function keydown(event: KeyboardEvent, index: number) {
		if (disabled || event.ctrlKey || event.metaKey || event.altKey) return;
		const next = keyValue(event.key, value[index], ...limits(index), step);
		if (next === undefined) return;
		event.preventDefault();
		const changed = update(index, next);
		if (changed) onValueCommit?.(changed);
	}

	function begin(event: PointerEvent & { currentTarget: HTMLDivElement }) {
		if (disabled || drag || event.button !== 0 || !event.isPrimary) return;
		const root = event.currentTarget;
		const box = root.getBoundingClientRect();
		const handles = Array.from(root.querySelectorAll<HTMLElement>('[role=slider]'));
		const centers = handles.map((handle) => {
			const { left, width } = handle.getBoundingClientRect();
			return left + width / 2;
		});
		const direct = handles.findIndex((handle) => handle === event.target);
		const distance = (x: number) => Math.abs(event.clientX - x);
		const index =
			direct >= 0
				? direct
				: centers.reduce((best, x, i) => (distance(x) < distance(centers[best]) ? i : best), 0);
		if (!handles[index]) return;
		handles[index].focus({ preventScroll: true });
		root.setPointerCapture(event.pointerId);
		drag = {
			id: event.pointerId,
			index,
			left: box.left + (direct >= 0 ? event.clientX - centers[index] : 0),
			width: box.width
		};
		if (direct < 0) move(event);
	}

	function move(event: PointerEvent) {
		if (!drag || drag.id !== event.pointerId || disabled) return;
		const { index, left, width } = drag;
		const changed = update(index, scale.at(event.clientX - left, width, index));
		if (changed) drag.last = changed;
	}

	function finish(event: PointerEvent) {
		if (!drag || drag.id !== event.pointerId) return;
		const { last } = drag;
		drag = undefined;
		if (last && !disabled) onValueCommit?.(last);
	}
</script>

<div
	{@attach setRef}
	data-slot="slider"
	role="group"
	aria-label={ariaLabel}
	class={cn(
		'relative h-8 w-full touch-pan-y touch-pinch-zoom cursor-pointer select-none',
		disabled && 'pointer-events-none opacity-50',
		className
	)}
	onpointerdown={begin}
	onpointermove={move}
	onpointerup={finish}
	onpointercancel={finish}
	onlostpointercapture={finish}
>
	<span
		data-slot="slider-track"
		class="absolute inset-x-3 top-1/2 h-1.5 -translate-y-1/2 rounded-full bg-input"
	></span>
	<span
		data-slot="slider-range"
		class="absolute top-1/2 h-1.5 -translate-y-1/2 rounded-full bg-primary"
		style:left={start}
		style:right={`calc(100% - ${end})`}
	></span>
	{#each value as current, index (index)}
		<span
			role="slider"
			data-slot="slider-thumb"
			tabindex={disabled ? -1 : 0}
			aria-label={thumbLabels?.[index] ? `${ariaLabel} ${thumbLabels[index]}` : ariaLabel}
			aria-valuenow={current}
			aria-valuetext={valueText?.(current, index)}
			aria-valuemin={limits(index)[0]}
			aria-valuemax={limits(index)[1]}
			aria-disabled={disabled}
			onkeydown={(event) => keydown(event, index)}
			style:left={positions[index]}
			class={cn(
				'absolute top-1/2 size-[24px] -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-primary bg-foreground shadow-sm outline-none focus-visible:z-30 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background',
				thumbClass?.(index)
			)}
		></span>
	{/each}
</div>
