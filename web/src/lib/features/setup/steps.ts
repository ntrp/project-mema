import { resolve } from '$app/paths';
import { defaultRouteState } from '$lib/components/app/shell/controller/routeState';
import type { SettingsSection } from '$lib/settings/types';
import type { SetupStatus } from './api';

export const setupSteps = [
	{
		id: 'roots',
		title: 'Library',
		slug: 'library',
		description:
			'Add an accessible movie root and series root. Path mappings are optional, but every saved app path must be accessible.',
		settings: 'library',
		optional: false
	},
	{
		id: 'tmdb',
		title: 'Metadata',
		slug: 'metadata',
		description: 'Configure and save the TMDB provider below, then test its connection.',
		settings: 'metadata',
		optional: false
	},
	{
		id: 'indexer',
		title: 'Indexer',
		slug: 'indexer',
		description: 'Add and test at least one enabled indexer.',
		settings: 'indexers',
		optional: true
	},
	{
		id: 'downloadClient',
		title: 'Downloads',
		slug: 'downloads',
		description: 'Add and test at least one enabled download client.',
		settings: 'download-clients',
		optional: true
	}
] as const satisfies readonly {
	id: string;
	title: string;
	slug: string;
	description: string;
	settings: SettingsSection;
	optional: boolean;
}[];

export type SetupStepId = (typeof setupSteps)[number]['id'];

export function setupStepFromUrl(url: URL) {
	return setupSteps.find(({ slug }) => slug === url.searchParams.get('step'))?.id;
}

export function setupStepUrl(step: (typeof setupSteps)[number]) {
	return `${resolve('/setup')}?step=${step.slug}`;
}

export function setupStepResult(status: SetupStatus | undefined, id: SetupStepId) {
	return status?.steps?.find((step) => step.id === id);
}

export function firstIncompleteSetupStep(status?: SetupStatus) {
	if (status?.completed) return;
	return setupSteps.find(({ id }) => {
		const result = setupStepResult(status, id);
		return !result?.ok && !result?.skipped;
	});
}

export function activeSetupStep(status?: SetupStatus, selected?: SetupStepId) {
	return (
		setupSteps.find(({ id }) => id === selected) ??
		firstIncompleteSetupStep(status) ??
		setupSteps[0]
	);
}

export function setupAppRoute(status?: SetupStatus, selected?: SetupStepId) {
	const step = activeSetupStep(status, selected);
	return { ...defaultRouteState(), view: 'settings' as const, settingsSection: step.settings };
}
