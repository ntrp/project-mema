import { describe, expect, it } from 'vitest';
import { keyValue, sliderScale } from './scale';

describe('slider coordinates', () => {
	it.each([true, false])(
		'inverts the rendered position, including equal handles (logarithmic %s)',
		(logarithmic) => {
			const slider = sliderScale(0, 120, 0.1, 3, logarithmic);
			for (const value of [0, 0.5, 2.4, 60, 120]) {
				const offset = (index: number) => 12 + 28 * index;
				const ratio = logarithmic ? Math.log1p(value) / Math.log1p(120) : value / 120;
				for (const index of [0, 1, 2]) {
					const x = offset(index) + ratio * 320;
					expect(slider.at(x, 400, index)).toBeCloseTo(value);
				}
			}
			expect(slider.position(0, 0)).toBe('calc(0% + 12px)');
			expect(slider.at(-1, 400, 0)).toBe(0);
			expect(slider.at(402, 400, 2)).toBe(120);
		}
	);
	it('keeps non-zero origins and long durations independent of step count', () => {
		const scale = sliderScale(2000, 2020, 1, 2, false);
		expect(scale.at(112, 252, 0)).toBe(2010);
		expect(sliderScale(0, 86400, 1, 1, false).at(212, 424, 0)).toBe(43200);
	});
	it('supports horizontal, vertical, page and boundary keys without taking Tab', () => {
		const next = (key: string) => keyValue(key, 10, 5, 15, 0.1);
		expect(
			[
				'ArrowLeft',
				'ArrowDown',
				'ArrowUp',
				'ArrowRight',
				'PageUp',
				'PageDown',
				'Home',
				'End',
				'Tab'
			].map(next)
		).toEqual([9.9, 9.9, 10.1, 10.1, 11, 9, 5, 15, undefined]);
	});
});
