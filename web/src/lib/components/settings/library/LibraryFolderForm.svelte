<script lang="ts">
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import FolderPlusIcon from '@lucide/svelte/icons/folder-plus';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import { onMount, tick } from 'svelte';
	import { Button } from '$lib/components/ui/button';
	import { Label } from '$lib/components/ui/label';
	import { Switch } from '$lib/components/ui/switch';
	import type { LibraryFolderForm, LibraryFolderKind } from '$lib/settings/types';
	import { createFolderBrowser } from './folders/folderBrowser.svelte';
	import LibraryFolderCreateForm from './folders/LibraryFolderCreateForm.svelte';
	import LibraryFolderTree from './folders/LibraryFolderTree.svelte';

	interface Props {
		form: LibraryFolderForm;
		saving: boolean;
		onSave: (_event: SubmitEvent) => void | Promise<void>;
	}

	let { form = $bindable(), saving, onSave }: Props = $props();
	const formId = $props.id();
	const treeId = `${formId}-folders`;
	const createId = `${formId}-create`;
	const browser = createFolderBrowser();
	const actionsDisabled = $derived(
		saving ||
			browser.loading ||
			browser.creatingFolder ||
			!!browser.draftParent ||
			!browser.selectedPath
	);
	const kindOptions = [
		{ value: 'movie', label: 'Movies' },
		{ value: 'series', label: 'Series' }
	];

	onMount(() => {
		void browser.initialize();
	});

	function save(event: SubmitEvent) {
		event.preventDefault();
		if (actionsDisabled) return;
		form.path = browser.selectedPath;
		return onSave(event);
	}

	async function createFolder() {
		if (!(await browser.createDirectory())) return;
		await tick();
		globalThis.document
			.getElementById(treeId)
			?.querySelector('[aria-selected="true"] button[data-folder-row]')
			?.closest('button')
			?.focus();
	}

	async function cancelFolder() {
		if (browser.creatingFolder) return;
		browser.cancelFolder();
		await tick();
		globalThis.document.getElementById(createId)?.focus();
	}
</script>

<div class="grid w-full max-w-[36rem] min-w-0 gap-4">
	<form id={formId} class="grid gap-4" onsubmit={save}>
		<div class="space-y-2">
			<Label for={`${formId}-type`}>Folder type</Label>
			<Choice
				id={`${formId}-type`}
				value={form.kind}
				options={kindOptions}
				onValueChange={(value) => (form.kind = value as LibraryFolderKind)}
			/>
		</div>
		<div class="flex items-center justify-between gap-4 rounded-md border p-3">
			<div>
				<Label for={`${formId}-manual`}>Manual only</Label>
				<p class="m-0 text-sm text-muted-foreground">
					Automated downloads, imports, subtitles, and file processing are disabled.
				</p>
			</div>
			<Switch id={`${formId}-manual`} bind:checked={form.manual} />
		</div>
	</form>

	{#if browser.error}
		<Notice>{browser.error}</Notice>
	{:else if browser.loading}
		<p role="status" class="m-0 text-sm text-muted-foreground">Loading folders…</p>
	{:else}
		<div class="flex items-center justify-between gap-3">
			<Label for={`${formId}-hidden`}>Show hidden</Label>
			<Switch
				id={`${formId}-hidden`}
				bind:checked={browser.showHidden}
				disabled={!!browser.draftParent || browser.creatingFolder}
			/>
		</div>
		<div id={treeId} class="min-w-0">
			<LibraryFolderTree
				visibleNodes={browser.visibleNodes}
				selectedPath={browser.selectedPath}
				draftParent={browser.draftParent}
				onSelect={(path) => (browser.selectedPath = path)}
				onToggle={(path) => void browser.toggleNode(path)}
			>
				{#snippet draft()}
					<LibraryFolderCreateForm
						bind:name={browser.newFolderName}
						creating={browser.creatingFolder}
						error={browser.createFolderError}
						onCreate={() => void createFolder()}
						onCancel={() => void cancelFolder()}
					/>
				{/snippet}
			</LibraryFolderTree>
		</div>
		<p class="m-0 min-w-0 text-sm break-all text-muted-foreground" aria-live="polite">
			{browser.draftParent ? 'Creating in:' : 'Selected:'}
			<strong class="text-foreground">{browser.selectedPath}</strong>
		</p>
	{/if}

	<div class="flex items-center justify-between gap-2">
		<Button
			id={createId}
			type="button"
			variant="outline"
			disabled={actionsDisabled}
			onclick={browser.beginFolder}
		>
			<FolderPlusIcon aria-hidden="true" class="max-sm:hidden" />
			Create folder
		</Button>
		<Button type="submit" form={formId} disabled={actionsDisabled}>
			<PlusIcon aria-hidden="true" class="max-sm:hidden" />
			{saving ? 'Scanning' : 'Add and scan'}
		</Button>
	</div>
</div>
