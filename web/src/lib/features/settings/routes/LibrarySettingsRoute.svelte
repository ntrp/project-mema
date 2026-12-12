<script lang="ts">
	import RestoreBackup from '$lib/components/settings/system/backups/RestoreBackup.svelte';
	import LibrarySettingsSection from '$lib/components/settings/library/LibrarySettingsSection.svelte';
	import { getAppShellContext } from '$lib/features/app/appShellContext';
	import SettingsRouteFrame from '../SettingsRouteFrame.svelte';

	let { setup = false }: { setup?: boolean } = $props();
	const app = getAppShellContext();
</script>

{#snippet library()}
	<LibrarySettingsSection
		{setup}
		folders={app.libraryFolders}
		bind:form={app.libraryFolderForm}
		pathMappings={app.pathMappings}
		bind:pathMappingForm={app.pathMappingForm}
		scansByFolder={app.libraryScansByFolder}
		openFolderId={app.openLibraryFolderId}
		qualityProfiles={app.mediaProfiles}
		metadataProviders={app.metadataProviders}
		saving={app.savingLibraryFolder}
		scanningLibraryFolderId={app.scanningLibraryFolderId}
		savingPathMapping={app.savingPathMapping}
		deletingPathMappingId={app.deletingPathMappingId}
		onSave={app.saveLibraryFolder}
		onScan={app.scanLibraryFolder}
		onStopScan={app.stopLibraryScan}
		onManualChange={app.updateLibraryFolderManual}
		onDelete={app.deleteLibraryFolder}
		onSavePathMapping={app.savePathMapping}
		onDeletePathMapping={app.deletePathMapping}
		onSearchMatch={app.searchLibraryMatch}
		onImport={app.importLibraryScanRows}
		onResetImport={app.resetLibraryScanImport}
	/>
{/snippet}

{#if setup}
	{#if app.isAdmin && !app.libraryFolders.length}
		<div
			class="flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-card p-4 text-sm"
		>
			<p>Moving an existing library? Restore your backup before adding folders.</p>
			<RestoreBackup disabled={app.setupBusy} />
		</div>
	{/if}
	{@render library()}
{:else}
	<SettingsRouteFrame>
		{@render library()}
	</SettingsRouteFrame>
{/if}
