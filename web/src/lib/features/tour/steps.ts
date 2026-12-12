import type { components } from '$lib/api/generated/schema';

export type TourState = components['schemas']['TourState'];

export function tourSteps(admin: boolean) {
	return [
		{
			title: 'Discover',
			href: '/discover',
			description: 'Explore new releases or use search to find a movie or series.'
		},
		{
			title: 'Movies',
			href: '/movies',
			description: 'Explore your library and open a title to see its files and episodes.'
		},
		{
			title: 'Activity',
			href: '/activity',
			description: 'Follow downloads in the queue and check the history for recent imports.'
		},
		{
			title: 'Settings',
			href: admin ? '/settings/general' : '/profile',
			description: admin
				? 'Manage library folders, download clients and quality profiles.'
				: 'Your account settings are in Profile. An administrator manages library settings.'
		},
		{
			title: 'Profile',
			href: '/profile',
			description: 'Update your name and picture or restart this tour at any time.'
		}
	] as const;
}
