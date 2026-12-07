import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import {
	currentSession as currentSessionRequest,
	login as loginRequest,
	logout as logoutRequest
} from '$lib/app/session/api';
import type { SessionResponse } from '$lib/app/session/types';
import { bootstrapSetup, type SetupStatus } from '$lib/features/setup/api';
import {
	emptyCustomFormatForm,
	emptyDownloadClientForm,
	emptyIndexerForm,
	emptyLibraryFolderForm,
	emptyMediaProfileForm,
	emptyPathMappingForm,
	emptyUserForm
} from '$lib/settings/forms';
import { connectAppEvents, disconnectAppEvents, type EventConnectionDeps } from './eventConnection';
import { emptyTagForm, errorMessageFrom } from './helpers';
import { loadAppRouteData, type RouteDataDeps } from './routeData';
import { defaultRouteState } from './routeState';
import type { AppShellState } from './state.svelte';

interface SessionDeps {
	clearNotice: () => void;
	refreshSetup: (_authenticated: boolean) => Promise<SetupStatus | undefined>;
	events: EventConnectionDeps;
	routeData: RouteDataDeps;
	clearActivityCache: () => void;
	clearLibraryCache: () => void;
	clearReleaseCache: () => void;
	clearDiscoverBlacklistCache: () => void;
	clearDiscoverContentCache: () => void;
	clearSearchCache: () => void;
	clearSettingsCatalogCache: () => void;
	clearServerResourceCache: () => void;
	clearLibraryScanCache: () => void;
}

export function createSessionActions(state: AppShellState, deps: SessionDeps) {
	const clearNotice = deps.clearNotice;
	const routeData = deps.routeData;
	const eventDeps = deps.events;
	async function initialise() {
		state.loading = true;
		state.errorMessage = '';

		try {
			const session = await currentSessionRequest().catch(() => undefined);
			await startSession(session, true);
		} catch (error) {
			state.setupError = errorMessageFrom(error, 'Could not check the session');
		} finally {
			state.loading = false;
		}
	}

	async function startSession(session: SessionResponse | undefined, initial = false) {
		const authenticated = Boolean(session?.authenticated);
		state.setupStatus = undefined;
		const setupStatus = await deps.refreshSetup(authenticated);
		state.authenticated = authenticated;
		state.currentUser = session?.user;
		if (!authenticated) return;

		if (setupStatus?.completed === true) {
			if (
				(!state.isAdmin && (state.activeView === 'settings' || state.activeView === 'system')) ||
				(initial && state.activeHomeSection === 'blacklist')
			) {
				redirectToDiscover();
			}
			await loadAppRouteData(state.route, state.isAdmin, routeData);
		}
	}

	function connectEvents() {
		connectAppEvents(state, eventDeps);
	}

	function disconnectEvents() {
		disconnectAppEvents(state);
	}

	async function createFirstAdmin(event: SubmitEvent) {
		event.preventDefault();
		if (state.loading || state.setupBusy) return;
		state.loading = true;
		clearNotice();

		try {
			await bootstrapSetup(state.username, state.password);
			state.username = '';
			const session = await currentSessionRequest().catch(() => undefined);
			await startSession(session);
			if (!session?.authenticated && state.setupStatus) {
				state.setupError =
					'Admin created, but the session could not be opened. Check again or log in.';
			}
		} catch (error) {
			// Another admin may have closed bootstrap while this form was open.
			await deps.refreshSetup(false);
			state.setupError = errorMessageFrom(error, 'Could not create the first administrator');
		} finally {
			state.password = '';
			state.loading = false;
		}
	}

	async function login(event: SubmitEvent) {
		event.preventDefault();
		if (state.loading) return;
		clearNotice();
		state.loading = true;

		try {
			const session = await loginRequest(state.username, state.password);
			state.password = '';
			await startSession(session);
		} catch (error) {
			state.errorMessage = errorMessageFrom(error, 'Login failed');
		} finally {
			state.loading = false;
		}
	}

	async function logout() {
		clearNotice();

		try {
			await logoutRequest();
		} catch (error) {
			state.errorMessage = errorMessageFrom(error, 'Could not log out');
		} finally {
			disconnectEvents();
			state.authenticated = false;
			state.currentUser = undefined;
			state.setupStatus = undefined;
			state.password = '';
			state.profile = undefined;
			state.profileErrorMessage = '';
			state.activeView = 'home';
			state.activeHomeSection = 'discover';
			deps.clearLibraryCache();
			deps.clearDiscoverBlacklistCache();
			deps.clearDiscoverContentCache();
			deps.clearSearchCache();
			deps.clearSettingsCatalogCache();
			deps.clearServerResourceCache();
			deps.clearLibraryScanCache();
			deps.clearReleaseCache();
			deps.clearActivityCache();
			state.openLibraryFolderId = undefined;
			state.downloadForm = emptyDownloadClientForm();
			state.indexerForm = emptyIndexerForm();
			state.libraryFolderForm = emptyLibraryFolderForm();
			state.pathMappingForm = emptyPathMappingForm();
			state.mediaProfileForm = emptyMediaProfileForm();
			state.customFormatForm = emptyCustomFormatForm();
			state.tagForm = emptyTagForm();
			state.userForm = emptyUserForm();
			await deps.refreshSetup(false);
		}
	}

	function redirectToDiscover() {
		state.route = defaultRouteState();
		state.activeView = 'home';
		state.activeHomeSection = 'discover';
		void goto(resolve('/discover'));
	}

	return { initialise, connectEvents, disconnectEvents, createFirstAdmin, login, logout };
}
