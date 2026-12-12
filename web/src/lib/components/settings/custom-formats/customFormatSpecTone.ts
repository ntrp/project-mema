import type { CustomFormatSpec } from '$lib/settings/types';

export type CustomFormatSpecTone = 'mandatory' | 'negated' | 'other';

export function customFormatSpecTone(
	spec: CustomFormatSpec,
	negated = false
): CustomFormatSpecTone {
	if (negated) {
		return 'negated';
	}
	return spec.required ? 'mandatory' : 'other';
}

export function customFormatSpecToneClass(tone: CustomFormatSpecTone) {
	switch (tone) {
		case 'mandatory':
			return 'bg-success/10 text-success';
		case 'negated':
			return 'bg-danger/10 text-danger';
		case 'other':
			return 'bg-secondary text-secondary-foreground';
	}
}
