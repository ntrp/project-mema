<script lang="ts">
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import IndexerForm from '$lib/components/settings/indexers/IndexerForm.svelte';
	import IndexerSearchSettingsPanel from '$lib/components/settings/indexers/IndexerSearchSettings.svelte';
	import IndexerTable from '$lib/components/settings/indexers/IndexerTable.svelte';
	import AddButton from '$lib/components/shared/actions/AddButton.svelte';
	import SettingsFormModal from '$lib/components/settings/shared/SettingsFormModal.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import * as Card from '$lib/components/ui/card';
	import { createIndexerAuxiliaryQueries } from '$lib/features/settings/resources/indexerAuxiliary.svelte';
	import { emptyIndexerForm } from '$lib/settings/forms';
	import type {
		Indexer,
		IndexerCatalogEntry,
		IndexerForm as IndexerFormValue,
		IndexerSearchResponse,
		IndexerSearchSettings,
		IntegrationTestResponse,
		IntegrationTestResults,
		Tag
	} from '$lib/settings/types';

	interface Props {
		setup?: boolean;
		indexers: Indexer[];
		indexerSearch: IndexerSearchResponse;
		tags: Tag[];
		form: IndexerFormValue;
		saving: boolean;
		clearingIndexerSearchCache: boolean;
		savingIndexerSearchSettings: boolean;
		testingId?: string;
		testResults: IntegrationTestResults;
		onSave: (_event: SubmitEvent) => void | Promise<void>;
		onCancel: () => void;
		onEdit: (_indexer: Indexer) => void;
		onDelete: (_id: string) => void | Promise<void>;
		onTest: (_id: string) => void | Promise<void>;
		onTestConfig: (_form: IndexerFormValue) => Promise<IntegrationTestResponse>;
		onClearIndexerSearchCache: () => void | Promise<void>;
		onSaveIndexerSearchSettings: (_settings: IndexerSearchSettings) => void | Promise<void>;
	}

	let {
		setup = false,
		indexers,
		indexerSearch,
		tags,
		form = $bindable(),
		saving,
		clearingIndexerSearchCache,
		savingIndexerSearchSettings,
		testingId,
		testResults,
		onSave,
		onCancel,
		onEdit,
		onDelete,
		onTest,
		onTestConfig,
		onClearIndexerSearchCache,
		onSaveIndexerSearchSettings
	}: Props = $props();

	let modalOpen = $state(false);
	const auxiliary = createIndexerAuxiliaryQueries();
	let catalog = $state.raw<IndexerCatalogEntry[]>([]);
	const appProfiles = $derived(auxiliary.appProfiles.data ?? []);
	const proxies = $derived(auxiliary.proxies.data ?? []);
	const catalogError = $derived(
		[auxiliary.catalog.error, auxiliary.appProfiles.error, auxiliary.proxies.error].find(Boolean)
			?.message ?? ''
	);
	let testingConfig = $state(false);
	let testResult = $state<IntegrationTestResponse | undefined>();

	function openModal() {
		form = emptyIndexerForm();
		testResult = undefined;
		modalOpen = true;
		void loadCatalog();
	}

	function editIndexer(indexer: Indexer) {
		onEdit(indexer);
		testResult = undefined;
		modalOpen = true;
		void loadCatalog();
	}

	async function loadCatalog() {
		const response = auxiliary.catalog.data ?? (await auxiliary.catalog.refetch()).data;
		catalog = response?.entries ?? [];
	}

	function closeModal() {
		onCancel();
		modalOpen = false;
		testResult = undefined;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		const passed = await testConfig();
		if (!passed) {
			return;
		}
		await onSave(event);
		if (isEmptyForm(form)) {
			modalOpen = false;
		}
	}

	async function testConfig() {
		testingConfig = true;
		testResult = undefined;
		try {
			const result = await onTestConfig(form);
			testResult = result;
			return result.success;
		} finally {
			testingConfig = false;
		}
	}

	function isEmptyForm(value: IndexerFormValue) {
		return !value.id && value.name === '' && value.baseUrl === '' && value.apiKey === '';
	}
</script>

{#if !setup}
	<PageHeading eyebrow="Settings" title="Indexers" titleId="settings-title" />
{/if}
<div class="space-y-4">
	<div class="flex justify-end">
		<AddButton label="Add indexer" onclick={openModal} />
	</div>
	<IndexerTable {indexers} onEdit={editIndexer} {onDelete} {onTest} {testingId} {testResults} />
	{#if !setup}
		<IndexerSearchSettingsPanel
			search={indexerSearch}
			clearing={clearingIndexerSearchCache}
			saving={savingIndexerSearchSettings}
			onClearCache={onClearIndexerSearchCache}
			onSaveSettings={onSaveIndexerSearchSettings}
		/>
		<Card.Root>
			<Card.Header>
				<Card.Title>Profiles and Proxies</Card.Title>
				<Card.Description>
					{appProfiles.length} app profile(s) · {proxies.length} proxy definition(s)
				</Card.Description>
			</Card.Header>
			{#if catalogError}
				<Card.Content>
					<Notice>{catalogError}</Notice>
				</Card.Content>
			{/if}
		</Card.Root>
	{/if}
	{#if modalOpen}
		<SettingsFormModal
			title={form.id ? 'Edit indexer' : 'Add indexer'}
			onClose={closeModal}
			modalClass="w-[min(1600px,calc(100vw-32px))]"
		>
			<IndexerForm
				bind:form
				{catalog}
				{tags}
				{saving}
				onSave={save}
				onCancel={closeModal}
				onTest={testConfig}
				testing={testingConfig}
				{testResult}
			/>
		</SettingsFormModal>
	{/if}
</div>
