<script lang="ts">
	import LibraryFolderForm from '$lib/components/settings/library/LibraryFolderForm.svelte';
	import LibraryFolderAccordion from '$lib/components/settings/library/LibraryFolderAccordion.svelte';
	import FileDeleteSettings from '$lib/components/settings/library/FileDeleteSettings.svelte';
	import FileNamingSettings from '$lib/components/settings/library/FileNamingSettings.svelte';
	import PathMappingSettings from '$lib/components/settings/library/PathMappingSettings.svelte';
	import SettingsAddButton from '$lib/components/settings/shared/SettingsAddButton.svelte';
	import SettingsFormModal from '$lib/components/settings/shared/SettingsFormModal.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import { Card } from '$lib/components/ui/card';
	import { Separator } from '$lib/components/ui/separator';
	import { emptyLibraryFolderForm } from '$lib/settings/forms';
	import type {
		LibraryFolder,
		LibraryFolderForm as LibraryFolderFormValue,
		LibraryMediaKind,
		LibraryScan,
		LibraryScanImportRequest,
		PathMapping,
		PathMappingForm,
		MediaSearchResult,
		MetadataProvider,
		QualityProfileOption
	} from '$lib/settings/types';

	interface Props {
		setup?: boolean;
		folders: LibraryFolder[];
		form: LibraryFolderFormValue;
		pathMappings: PathMapping[];
		pathMappingForm: PathMappingForm;
		scansByFolder: Record<string, LibraryScan>;
		openFolderId?: string;
		qualityProfiles: QualityProfileOption[];
		metadataProviders: MetadataProvider[];
		saving: boolean;
		scanningLibraryFolderId?: string;
		savingPathMapping: boolean;
		deletingPathMappingId?: string;
		onSave: (_event: SubmitEvent) => void | Promise<void>;
		onScan: (_id: string) => void | Promise<void>;
		onStopScan: (_id: string) => void;
		onManualChange: (_id: string, _manual: boolean) => void | Promise<void>;
		onDelete: (_id: string) => void | Promise<void>;
		onSavePathMapping: (_event: SubmitEvent) => void | Promise<void>;
		onDeletePathMapping: (_id: string) => void | Promise<void>;
		onSearchMatch: (
			_kind: LibraryMediaKind,
			_query: string,
			_providerId?: string
		) => Promise<MediaSearchResult[]>;
		onImport: (_scan: LibraryScan, _request: LibraryScanImportRequest) => Promise<void>;
		onResetImport: (_scan: LibraryScan, _itemId: string) => Promise<void>;
	}

	let {
		setup = false,
		folders,
		form = $bindable(),
		pathMappings,
		pathMappingForm = $bindable(),
		scansByFolder,
		openFolderId,
		qualityProfiles,
		metadataProviders,
		saving,
		scanningLibraryFolderId,
		savingPathMapping,
		deletingPathMappingId,
		onSave,
		onScan,
		onStopScan,
		onManualChange,
		onDelete,
		onSavePathMapping,
		onDeletePathMapping,
		onSearchMatch,
		onImport,
		onResetImport
	}: Props = $props();

	let modalOpen = $state(false);

	function openModal() {
		form = emptyLibraryFolderForm();
		modalOpen = true;
	}

	function closeModal() {
		form = emptyLibraryFolderForm();
		modalOpen = false;
	}

	async function save(event: SubmitEvent) {
		await onSave(event);
		if (form.path.trim() === '') {
			modalOpen = false;
		}
	}
</script>

{#if !setup}
	<PageHeading eyebrow="Settings" title="Library" titleId="settings-title" />
{/if}
<div class="space-y-4">
	<Card class="overflow-visible p-5" aria-label="Root paths">
		<div class="grid gap-4">
			<SectionHeading title="Root Paths" />
			<section class="grid gap-3" aria-labelledby="root-paths-paths-title">
				<div class="flex items-center justify-between gap-3">
					<h3 id="root-paths-paths-title" class="m-0 text-lg text-foreground">Paths</h3>
					<div class="inline-flex items-center gap-2 text-xs font-black text-muted-foreground">
						<SettingsAddButton label="Add library folder" onclick={openModal} />
					</div>
				</div>
				<Separator />
				<LibraryFolderAccordion
					{setup}
					{folders}
					{scansByFolder}
					{openFolderId}
					scanningFolderId={scanningLibraryFolderId}
					{qualityProfiles}
					{metadataProviders}
					{onScan}
					{onStopScan}
					{onManualChange}
					{onDelete}
					{onSearchMatch}
					{onImport}
					{onResetImport}
				/>
			</section>
			{#if !setup}
				<PathMappingSettings
					mappings={pathMappings}
					bind:form={pathMappingForm}
					saving={savingPathMapping}
					deletingId={deletingPathMappingId}
					onSave={onSavePathMapping}
					onDelete={onDeletePathMapping}
				/>
			{/if}
		</div>
	</Card>
	{#if !setup}
		<FileNamingSettings />
		<FileDeleteSettings />
	{/if}
	{#if modalOpen}
		<SettingsFormModal title="Add library folder" onClose={closeModal}>
			<LibraryFolderForm bind:form {saving} onSave={save} />
		</SettingsFormModal>
	{/if}
</div>
