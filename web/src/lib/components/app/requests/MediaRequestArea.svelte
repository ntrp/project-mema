<script lang="ts">
	import { resolve } from '$app/paths';
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import { Card } from '$lib/components/ui/card';
	import { Button } from '$lib/components/ui/button';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { requestStatusVariant } from './requestStatus';
	import { Badge } from '$lib/components/ui/badge';
	import MediaRequestApprovalForm from './MediaRequestApprovalForm.svelte';
	import MediaRequestCard from './MediaRequestCard.svelte';
	import type {
		LibraryFolder,
		MediaRequest,
		MediaRequestApproveRequest,
		QualityProfileOption,
		Tag
	} from '$lib/settings/types';

	interface Props {
		requests: MediaRequest[];
		selectedRequestId?: string;
		libraryFolders: LibraryFolder[];
		qualityProfiles: QualityProfileOption[];
		tags?: Tag[];
		canManage: boolean;
		approvingRequestId?: string;
		onApprove: (_request: MediaRequest, _approval: MediaRequestApproveRequest) => void;
	}

	let {
		requests,
		selectedRequestId,
		libraryFolders,
		qualityProfiles,
		tags = [],
		canManage,
		approvingRequestId,
		onApprove
	}: Props = $props();

	const selectedRequest = $derived(
		selectedRequestId ? requests.find((request) => request.id === selectedRequestId) : undefined
	);

	let requestFacts = $derived(
		selectedRequest
			? [
					{ label: 'Requested by', value: selectedRequest.requestedByUsername },
					{ label: 'Year', value: selectedRequest.year ?? 'Unknown' },
					{ label: 'Quality profile', value: profileName(selectedRequest.qualityProfileId) },
					{ label: 'Library folder', value: folderName(selectedRequest.libraryFolderId) }
				]
			: []
	);

	function folderName(id?: string) {
		if (!id) {
			return 'Not selected';
		}
		return libraryFolders.find((folder) => folder.id === id)?.path ?? id;
	}

	function profileName(id?: string) {
		if (!id) {
			return 'Not selected';
		}
		return qualityProfiles.find((profile) => profile.id === id)?.name ?? id;
	}
</script>

{#if selectedRequestId}
	<Button variant="link" href={resolve('/requests')} class="mb-3 px-0"
		><ArrowLeftIcon aria-hidden="true" />Back to requests</Button
	>
	{#if selectedRequest}
		<PageHeading eyebrow="Requests" title={selectedRequest.title} class="max-sm:grid-cols-1">
			{#snippet actions()}
				<Badge variant="muted">{selectedRequest.type}</Badge>
				<Badge variant={requestStatusVariant(selectedRequest.status)}
					>{selectedRequest.status}</Badge
				>
			{/snippet}
		</PageHeading>
		<Card class="gap-5 p-5">
			<dl class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
				{#each requestFacts as fact (fact.label)}
					<div class="grid content-start gap-1">
						<dt class="text-sm text-muted-foreground">{fact.label}</dt>
						<dd class="font-medium wrap-anywhere">{fact.value}</dd>
					</div>
				{/each}
			</dl>
			{#if selectedRequest.overview}
				<p>{selectedRequest.overview}</p>
			{/if}
			{#if selectedRequest.tags?.length}
				<div class="flex flex-wrap gap-2">
					{#each selectedRequest.tags as tag (tag)}
						<Badge variant="muted">{tag}</Badge>
					{/each}
				</div>
			{/if}

			{#if canManage && selectedRequest.status === 'pending'}
				{#key selectedRequest.id}
					<MediaRequestApprovalForm
						request={selectedRequest}
						{libraryFolders}
						{qualityProfiles}
						{tags}
						{approvingRequestId}
						{onApprove}
					/>
				{/key}
			{/if}
		</Card>
	{:else}
		<EmptyState
			title="Request not found"
			description="The request is not visible to your account."
		/>
	{/if}
{:else}
	<PageHeading eyebrow="Requests" title="Media requests" titleId="home-title" />
	{#if requests.length > 0}
		<div class="grid gap-2.5">
			{#each requests as request (request.id)}
				<MediaRequestCard {request} />
			{/each}
		</div>
	{:else}
		<EmptyState title="No requests" description="Requested media will appear here." />
	{/if}
{/if}
