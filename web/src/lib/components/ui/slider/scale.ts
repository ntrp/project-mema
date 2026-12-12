// Reserve horizontal space for each thumb so equal values stay independently reachable.
const gap = 28;
const radius = 12;

export function sliderScale(
	min: number,
	max: number,
	step: number,
	count: number,
	logarithmic: boolean
) {
	const span = max - min;
	const reserved = 2 * radius + (count - 1) * gap;
	const offset = (index: number) => radius + index * gap;
	const fraction = (value: number) => {
		const distance = Math.min(span, Math.max(0, value - min));
		return span <= 0 ? 0 : logarithmic ? Math.log1p(distance) / Math.log1p(span) : distance / span;
	};
	function position(value: number, index: number) {
		const ratio = fraction(value);
		return `calc(${ratio * 100}% + ${offset(index) - reserved * ratio}px)`;
	}
	function at(x: number, width: number, index: number) {
		const ratio = Math.max(0, Math.min(1, (x - offset(index)) / Math.max(1, width - reserved)));
		if (ratio === 1) return max;
		const distance = logarithmic ? Math.expm1(ratio * Math.log1p(span)) : ratio * span;
		return min + Math.round(distance / step) * step;
	}
	return { position, at };
}

export function keyValue(key: string, value: number, low: number, high: number, step: number) {
	switch (key) {
		case 'ArrowRight':
		case 'ArrowUp':
			return value + step;
		case 'ArrowLeft':
		case 'ArrowDown':
			return value - step;
		case 'PageUp':
			return value + step * 10;
		case 'PageDown':
			return value - step * 10;
		case 'Home':
			return low;
		case 'End':
			return high;
	}
}
