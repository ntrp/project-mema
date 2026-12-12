import { expect, type Page } from '@playwright/test';

const credentials = { username: 'owner', password: 'a-private-passphrase' };
const stepIds = ['roots', 'tmdb', 'indexer', 'downloadClient'];
const optional = ['indexer', 'downloadClient'];
type StepResult = { id: string; ok: boolean; message: string; skipped?: boolean };

export const movieRoot = { id: 'movie-root', path: '/media/movies', kind: 'movie', manual: false };
export const tmdbProvider = {
	id: 'tmdb-provider',
	name: 'TMDB',
	type: 'tmdb',
	baseUrl: 'https://api.themoviedb.org/3',
	enabled: true,
	fallbackEnabled: false,
	priority: 10,
	apiKeySet: true,
	pinSet: false,
	accessTokenSet: false
};

export async function mockSetup(
	page: Page,
	bootstrapRequired = false,
	role: 'admin' | 'user' = 'admin'
) {
	const state = {
		authenticated: !bootstrapRequired,
		bootstrapRequired,
		bootstrapOutcome: 'success' as 'success' | 'closed' | 'no-session',
		completed: false,
		steps: new Map<string, StepResult>(),
		folders: [] as (typeof movieRoot)[],
		metadataProviders: [] as (typeof tmdbProvider)[],
		metadataTestResult: { success: true, message: 'Connected', latencyMs: 1 },
		checks: new Map(stepIds.map((id) => [id, { id, ok: true, message: '' }])),
		submissions: [] as { id: string; skip: boolean }[],
		unavailable: false
	};
	const directories = ['/', '/media', movieRoot.path, '/media/.private'];
	const user = { id: 'some-id', username: credentials.username, role };
	const session = () => ({
		authenticated: state.authenticated,
		user: state.authenticated ? user : undefined
	});
	const status = () => ({
		bootstrapRequired: false,
		completed: state.completed,
		steps: role === 'admin' ? stepIds.flatMap((id) => state.steps.get(id) ?? []) : []
	});

	await page.route(
		(url) => url.pathname.startsWith('/api/'),
		async (route) => {
			switch (new URL(route.request().url()).pathname) {
				case '/api/auth/session':
					return route.fulfill({ json: session() });
				case '/api/auth/login':
					expect(route.request().postDataJSON()).toEqual(credentials);
					state.authenticated = true;
					return route.fulfill({ json: session() });
				case '/api/auth/logout':
					state.authenticated = false;
					return route.fulfill({ status: 204 });
				case '/api/profile/tour':
					return route.fulfill({ json: { step: 1, status: 'skipped' } });
				case '/api/setup/bootstrap':
					expect(route.request().postDataJSON()).toEqual(credentials);
					state.bootstrapRequired = false;
					if (state.bootstrapOutcome === 'closed') {
						return route.fulfill({
							status: 409,
							json: { message: 'The first administrator has already been created' }
						});
					}
					state.authenticated = state.bootstrapOutcome === 'success';
					return route.fulfill({ status: 204 });
				case '/api/setup':
					expect(route.request().method()).toBe('GET');
					return route.fulfill({
						json: state.authenticated ? status() : { bootstrapRequired: state.bootstrapRequired }
					});
				case '/api/setup/step': {
					expect(route.request().method()).toBe('POST');
					const { id, skip } = route.request().postDataJSON();
					const check = state.checks.get(id);
					if (!check) throw new Error(`Unknown setup step: ${id}`);
					expect(typeof skip).toBe('boolean');
					if (!optional.includes(id)) expect(skip).toBe(false);
					state.submissions.push({ id, skip });
					if (state.unavailable) {
						return route.fulfill({
							status: 500,
							json: { message: 'Could not check setup settings; try again' }
						});
					}
					state.steps.set(
						id,
						skip ? { id, ok: false, skipped: true, message: 'Skipped' } : { ...check }
					);
					state.completed = stepIds.every((id) => {
						const result = state.steps.get(id);
						return result?.ok || result?.skipped;
					});
					const library = state.checks.get('roots')!;
					if (state.completed && !library.ok) {
						state.steps.set('roots', { ...library });
						state.completed = false;
					}
					return route.fulfill({ json: status() });
				}
				case '/api/settings/library/folder-options': {
					if (route.request().method() === 'POST') {
						const { parentPath, name } = route.request().postDataJSON();
						const path = `${parentPath}/${name}`;
						directories.push(path);
						return route.fulfill({ status: 201, json: { name, path } });
					}
					const currentPath = new URL(route.request().url()).searchParams.get('path') ?? '/media';
					const entries = directories.flatMap((path) => {
						const separator = path.lastIndexOf('/');
						const name = path.slice(separator + 1);
						return name && (path.slice(0, separator) || '/') === currentPath
							? [{ name, path }]
							: [];
					});
					return route.fulfill({ json: { currentPath, entries } });
				}
				case '/api/settings/library/folders': {
					if (route.request().method() === 'GET') {
						return route.fulfill({ json: { folders: state.folders } });
					}
					expect(route.request().method()).toBe('POST');
					const folder = { ...movieRoot, ...route.request().postDataJSON() };
					state.folders.push(folder);
					return route.fulfill({ json: { folder, scan: { folderId: folder.id, manualCount: 0 } } });
				}
				case '/api/settings/library/path-mappings':
					return route.fulfill({ json: { mappings: [] } });
				case '/api/settings/metadata-providers':
					return route.fulfill({ json: { providers: state.metadataProviders } });
				case '/api/settings/metadata-providers/tmdb-provider/test':
				case '/api/settings/metadata-providers/anilist-provider/test':
					expect(route.request().method()).toBe('POST');
					return route.fulfill({ json: state.metadataTestResult });
				case '/api/settings/metadata-providers/anilist-provider': {
					expect(route.request().method()).toBe('PUT');
					const provider = state.metadataProviders.find(({ id }) => id === 'anilist-provider');
					if (!provider) throw new Error('AniList provider not found');
					Object.assign(provider, route.request().postDataJSON());
					return route.fulfill({ json: provider });
				}
				case '/api/setup/reset':
					expect(route.request().method()).toBe('POST');
					state.steps.clear();
					state.completed = false;
					return route.fulfill({ json: status() });
				default:
					return route.fulfill({ status: 204 });
			}
		}
	);
	return state;
}

export async function login(page: Page, button = 'Log in') {
	await page.getByLabel('Username').fill(credentials.username);
	await page.getByLabel('Password').fill(credentials.password);
	await page.getByRole('button', { name: button }).click();
}
