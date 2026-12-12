import type { QualitySizeSetting, QualitySizeSettingRequest } from '$lib/settings/types';

export type SliderField = 'minimum' | 'preferred' | 'maximum';

export const sliderMaxGibPerHour = 120;
export const sliderStepGibPerHour = 0.1;
export const fields = ['minimum', 'preferred', 'maximum'] as const;

export function rowError(quality: QualitySizeSetting) {
	const minimum = quality.minimumSizeMbPerMinute;
	const preferred = quality.preferredSizeMbPerMinute;
	const maximum = quality.maximumSizeMbPerMinute;
	if (minimum < 0) {
		return 'Minimum must be zero or greater';
	}
	if (preferred != null && preferred < minimum) {
		return 'Preferred must be at least minimum';
	}
	if (maximum != null && maximum < minimum) {
		return 'Maximum must be at least minimum';
	}
	if (preferred != null && maximum != null && preferred > maximum) {
		return 'Preferred must be at most maximum';
	}
	return '';
}

export function qualityRequest(quality: QualitySizeSetting): QualitySizeSettingRequest {
	return {
		qualityId: quality.qualityId,
		minimumSizeMbPerMinute: quality.minimumSizeMbPerMinute,
		preferredSizeMbPerMinute: quality.preferredSizeMbPerMinute ?? null,
		maximumSizeMbPerMinute: quality.maximumSizeMbPerMinute ?? null
	};
}

export function mbPerMinuteToGibPerHour(value: number | null | undefined) {
	if (value == null) {
		return sliderMaxGibPerHour;
	}
	return clamp(Math.round(((value * 60) / 1024) * 100) / 100, 0, sliderMaxGibPerHour);
}

export function gibPerHourToMbPerMinute(value: number) {
	return Math.round(((value * 1024) / 60) * 100) / 100;
}

export function sliderValues(quality: QualitySizeSetting) {
	const minimum = mbPerMinuteToGibPerHour(quality.minimumSizeMbPerMinute);
	const maximum = mbPerMinuteToGibPerHour(quality.maximumSizeMbPerMinute);
	const preferred = clamp(
		mbPerMinuteToGibPerHour(quality.preferredSizeMbPerMinute),
		minimum,
		maximum
	);
	return { minimum, preferred, maximum };
}

export function nextSliderQuality(
	quality: QualitySizeSetting,
	field: SliderField,
	rawValue: string
) {
	const parsed = Number.parseFloat(rawValue);
	if (!Number.isFinite(parsed)) return quality;
	const amount = clamp(parsed, 0, sliderMaxGibPerHour);
	const minimum = quality.minimumSizeMbPerMinute;
	const preferred = quality.preferredSizeMbPerMinute;
	const maximum = quality.maximumSizeMbPerMinute;
	const converted = gibPerHourToMbPerMinute(amount);
	// Round only the edited value. Converting the other limits through GiB/h loses precision.
	if (field === 'minimum')
		return {
			...quality,
			minimumSizeMbPerMinute: Math.min(converted, preferred ?? maximum ?? Infinity)
		};
	if (field === 'maximum')
		return {
			...quality,
			maximumSizeMbPerMinute:
				amount === sliderMaxGibPerHour ? null : Math.max(converted, preferred ?? minimum)
		};
	return {
		...quality,
		preferredSizeMbPerMinute:
			amount === sliderMaxGibPerHour ? null : clamp(converted, minimum, maximum ?? Infinity)
	};
}

export function gibValue(value: number) {
	return value.toFixed(2);
}

export function mbPerMinuteTitle(label: string, value: number) {
	return `${label}: ${gibPerHourToMbPerMinute(value).toFixed(2)} MiB/min`;
}

export function clamp(value: number, minimum: number, maximum: number) {
	return Math.min(Math.max(value, minimum), maximum);
}
