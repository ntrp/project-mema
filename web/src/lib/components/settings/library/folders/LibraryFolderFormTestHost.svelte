<script lang="ts">
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import { createAppQueryClient } from '$lib/app/query/queryClient';
	import { emptyLibraryFolderForm } from '$lib/settings/forms';
	import type { LibraryFolderForm as LibraryFolderFormValue } from '$lib/settings/types';
	import LibraryFolderForm from '../LibraryFolderForm.svelte';

	let { onSave }: { onSave: (_folder: LibraryFolderFormValue) => void } = $props();
	const queryClient = createAppQueryClient();
	let form = $state(emptyLibraryFolderForm());
</script>

<QueryClientProvider client={queryClient}>
	<LibraryFolderForm bind:form saving={false} onSave={() => onSave({ ...form })} />
</QueryClientProvider>
