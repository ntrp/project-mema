import { client } from '$lib/api/client';
import type { TourState } from './steps';

export async function readTour(signal: AbortSignal): Promise<TourState> {
	const { data, error } = await client.GET('/profile/tour', { signal });
	if (error || !data) throw new Error('Could not load the tour.');
	return data;
}

export async function saveTour(body: TourState, signal: AbortSignal): Promise<TourState> {
	const { data, error } = await client.PUT('/profile/tour', { body, signal });
	if (error || !data) throw new Error('Could not save your progress. Try again.');
	return data;
}
