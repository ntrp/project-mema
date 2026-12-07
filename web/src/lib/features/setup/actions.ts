import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import type { AppShellState } from '$lib/components/app/shell/controller/state.svelte';
import { getSetup, resetSetup, submitSetupStep, type SetupStatus } from './api';
import type { SetupStepId } from './steps';

export function createSetupActions(state: AppShellState) {
	async function runSetup(work: () => Promise<SetupStatus>) {
		if (state.setupBusy) return;
		state.setupBusy = true;
		state.setupError = '';
		try {
			const status = await work();
			state.setupStatus = status;
			return status;
		} catch (error) {
			state.setupError = error instanceof Error ? error.message : 'Setup request failed.';
		} finally {
			state.setupBusy = false;
		}
	}

	function refreshSetup(authenticated = state.authenticated) {
		return runSetup(() => getSetup(authenticated));
	}

	async function advanceSetup(id: SetupStepId, skip: boolean) {
		if (state.setupBusy) return;
		const status = await runSetup(() => submitSetupStep(id, skip));
		if (status?.completed) await goto(resolve('/discover'));
		return status;
	}

	function restartSetup() {
		return runSetup(resetSetup);
	}

	return { refreshSetup, advanceSetup, resetSetup: restartSetup };
}
