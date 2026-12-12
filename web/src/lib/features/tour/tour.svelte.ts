import { createQuery, useQueryClient } from '@tanstack/svelte-query';
import { getAbortSignal } from 'svelte';
import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import type { AppShellState } from '$lib/components/app/shell/controller/state.svelte';
import { readTour, saveTour } from './api';
import { tourSteps, type TourState } from './steps';

type Session = Pick<AppShellState, 'authenticated' | 'currentUser' | 'setupStatus' | 'isAdmin'>;

const tourKey = (id?: string) => ['profile-tour', id] as const;

export function createGuidedTour(app: Session) {
	const client = useQueryClient();
	const owner = $derived(
		app.authenticated && app.setupStatus?.completed ? app.currentUser?.id : undefined
	);
	const session = $derived(owner ? { id: owner, signal: getAbortSignal() } : undefined);
	const steps = $derived(tourSteps(app.isAdmin));
	const progress = createQuery(() => ({
		queryKey: tourKey(session?.id),
		queryFn: ({ signal }) => readTour(signal),
		enabled: !!session,
		gcTime: 0,
		staleTime: 0
	}));
	const state = $derived(owner ? progress.data : undefined);
	let pending = $state<AbortSignal>();
	let failed = $state<AbortSignal>();
	const busy = $derived(progress.isFetching || (!!session && pending === session.signal));

	async function update(step: number, status: TourState['status'] = 'active') {
		const actor = session;
		const destination = steps[step - 1];
		if (!actor || !destination || busy) return;
		pending = actor.signal;
		failed = undefined;
		try {
			const saved = await saveTour({ step, status }, actor.signal);
			if (actor !== session || actor.signal.aborted) return;
			client.setQueryData(tourKey(actor.id), saved);
			if (status === 'active') await goto(resolve(destination.href), { keepFocus: true });
		} catch {
			if (!actor.signal.aborted) failed = actor.signal;
		} finally {
			if (pending === actor.signal) pending = undefined;
		}
	}

	return {
		get steps() {
			return steps;
		},
		get state() {
			return state;
		},
		get current() {
			return state?.status === 'active' ? steps[state.step - 1] : undefined;
		},
		get busy() {
			return busy;
		},
		get error() {
			if (session && session.signal === failed) return 'Could not update your tour. Try again.';
			return progress.isError ? 'Could not load the tour.' : '';
		},
		update
	};
}
