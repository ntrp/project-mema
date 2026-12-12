import { afterEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { language, managedUser } from '$lib/components/rendered/appShellTestValues';
import { mountAction } from './actionTestHarness';
import AddButton from './AddButton.svelte';
import CustomFormats from '$lib/components/settings/custom-formats/CustomFormatsSettings.svelte';
import DownloadClients from '$lib/components/settings/download-clients/DownloadClientsSettingsSection.svelte';
import Languages from '$lib/components/settings/languages/LanguagesSettingsSection.svelte';
import Library from '$lib/components/settings/library/LibrarySettingsSection.svelte';
import Users from '$lib/components/settings/users/UsersSettingsSection.svelte';
import {
	emptyCustomFormatForm,
	emptyDownloadClientForm,
	emptyLanguageForm,
	languageFormFromLanguage,
	emptyLibraryFolderForm,
	emptyPathMappingForm,
	userFormFromUser
} from '$lib/settings/forms';

vi.mock('$lib/settings/api', async (original) => ({
	...(await original<typeof import('$lib/settings/api')>()),
	listLibraryFolderOptions: async () => ({
		currentPath: '/',
		entries: [{ name: 'Movies', path: '/Movies' }]
	})
}));

const actions = {
	saving: false,
	onSave: vi.fn((event: Event) => event.preventDefault()),
	onCancel: vi.fn(),
	onEdit: vi.fn(),
	onDelete: vi.fn()
};

afterEach(() => {
	vi.clearAllMocks();
});

function settingsProps<Form, Options extends object>(initial: Form, options: Options) {
	let value = $state(initial);
	return {
		...actions,
		...options,
		get form() {
			return value;
		},
		set form(next: Form) {
			value = next;
		}
	};
}

const button = (name: string) => page.getByRole('button', { name, exact: true });

async function add(name: string) {
	const label = 'Add ' + name;
	const trigger = button(label).element();
	trigger.focus();
	await userEvent.keyboard('{Enter}');
	const modal = page.getByRole('dialog', { name: label });
	await expect.element(modal).toBeVisible();
	expect(actions.onSave).not.toHaveBeenCalled();
	return modal;
}

describe('settings add actions', () => {
	it('disables repeated activation and announces work in progress', async () => {
		const onclick = vi.fn();
		const target = mountAction(AddButton, { label: 'Add', adding: true, onclick });
		target.querySelector('button')?.click();
		await expect.element(button('Working')).toBeDisabled();
		await expect.element(button('Working')).toHaveAttribute('aria-busy', 'true');
		expect(onclick).not.toHaveBeenCalled();
	});

	it('starts a new user without reusing the previous edit and supports Escape', async () => {
		mountAction(Users, settingsProps(userFormFromUser(managedUser()), { users: [] }));
		const modal = await add('user');
		await expect.element(modal.getByLabelText('Username')).toHaveValue('');
		await userEvent.keyboard('{Escape}');
		await expect.element(modal).not.toBeInTheDocument();
		expect(actions.onCancel).toHaveBeenCalledOnce();
		await add('user');
		await modal.getByLabelText('Username').fill('reader');
		await modal.getByLabelText('Password').fill('test-only');
		await button('Save user').click();
		expect(actions.onSave).toHaveBeenCalledOnce();
	});

	it('opens a fresh language form with an editable ISO code', async () => {
		const props = settingsProps(languageFormFromLanguage(language()), { languages: [] });
		mountAction(Languages, props);
		const modal = await add('language');
		const code = modal.getByLabelText('ISO code');
		await expect.element(code).toHaveValue('');
		await code.fill('DE');
		await modal.getByLabelText('Display name').fill('German');
		await button('Cancel').click();
		expect(actions.onCancel).toHaveBeenCalledOnce();
		await add('language');
		await expect.element(code).toHaveValue('');
		await code.fill('FR');
		await modal.getByLabelText('Display name').fill('French');
		actions.onSave.mockImplementationOnce((event: Event) => {
			event.preventDefault();
			expect(props.form.code).toBe('FR');
			props.form = emptyLanguageForm();
		});
		await button('Create language').click();
		expect(actions.onSave).toHaveBeenCalledOnce();
		await expect.element(modal).not.toBeInTheDocument();
	});

	it('asks for a client type and requires a successful test before saving', async () => {
		const onTestConfig = vi
			.fn()
			.mockResolvedValueOnce({ success: false, message: 'Offline', latencyMs: 1 })
			.mockResolvedValueOnce({ success: true, message: 'Connected', latencyMs: 2 });
		const props = settingsProps(emptyDownloadClientForm(), { clients: [], onTestConfig });
		mountAction(DownloadClients, props);
		const modal = await add('download client');
		await modal.getByRole('button', { name: /Transmission/ }).click();
		await expect.element(modal.getByLabelText('Username')).toBeVisible();
		await button('Close').click();
		await add('download client');
		await modal.getByRole('button', { name: /SABnzbd/ }).click();
		await expect.element(modal.getByLabelText('API key')).toBeVisible();
		await modal.getByLabelText('Name', { exact: true }).fill('Local');
		await modal.getByLabelText('Base URL').fill('http://client.invalid');
		await button('Save client').click();
		await expect.element(modal).toHaveTextContent('Test failed');
		expect(onTestConfig).toHaveBeenCalledWith(
			expect.objectContaining({ type: 'sabnzbd', protocol: 'usenet' })
		);
		expect(actions.onSave).not.toHaveBeenCalled();
		actions.onSave.mockImplementationOnce((event: Event) => {
			event.preventDefault();
			props.form = emptyDownloadClientForm();
		});
		await button('Save client').click();
		expect(actions.onSave).toHaveBeenCalledOnce();
		await expect.element(modal).not.toBeInTheDocument();
	});

	it('opens the library folder picker and scans only on explicit submission', async () => {
		const props = settingsProps(emptyLibraryFolderForm(), {
			setup: true,
			folders: [],
			pathMappings: [],
			pathMappingForm: emptyPathMappingForm(),
			scansByFolder: {},
			qualityProfiles: [],
			metadataProviders: [],
			savingPathMapping: false,
			onScan: vi.fn(),
			onStopScan: vi.fn(),
			onManualChange: vi.fn(),
			onSavePathMapping: vi.fn(),
			onDeletePathMapping: vi.fn(),
			onSearchMatch: vi.fn(),
			onImport: vi.fn(),
			onResetImport: vi.fn()
		});
		mountAction(Library, props);
		const modal = await add('library folder');
		await modal.getByRole('tree').getByRole('button', { name: 'Movies' }).click();
		await expect.element(modal).toHaveTextContent('/Movies');
		expect(actions.onSave).not.toHaveBeenCalled();
		await button('Add and scan').click();
		expect(props.form.path).toBe('/Movies');
		expect(actions.onSave).toHaveBeenCalledOnce();
		await button('Close').click();
		await expect.element(modal).not.toBeInTheDocument();
	});

	it('adds required and rejected conditions independently without submitting the format', async () => {
		mountAction(
			CustomFormats,
			settingsProps(emptyCustomFormatForm(), { formats: [], onImport: vi.fn() })
		);
		const modal = await add('custom format');
		const submit = button('Create format');
		await modal.getByLabelText('Name', { exact: true }).fill('Custom');
		await expect.element(submit).toBeDisabled();
		await button('Add condition').click();
		await page.getByLabelText('Required condition value').fill('HEVC');
		await expect.element(submit).toBeEnabled();
		await button('Add negated condition').click();
		await page.getByLabelText('Rejected condition value').fill('CAM');
		expect(actions.onSave).not.toHaveBeenCalled();
		await button('Remove required condition').click();
		await expect.element(page.getByLabelText('Rejected condition value')).toHaveValue('CAM');
		await button('Remove rejected condition').click();
		await expect.element(submit).toBeDisabled();
	});
});
