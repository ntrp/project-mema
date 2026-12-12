<script lang="ts">
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import { minimumAvailabilityOptions } from '$lib/components/settings/library/scan/libraryScanImport';
	import { Button } from '$lib/components/ui/button';
	import { Label } from '$lib/components/ui/label';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import { providerDisplayName, providerPageUrl } from '$lib/settings/providerLinks';
	import type {
		MediaItem,
		MediaItemUpdateRequest,
		MinimumAvailability,
		QualityProfileOption
	} from '$lib/settings/types';

	interface Props {
		item: MediaItem;
		qualityProfiles: QualityProfileOption[];
		refreshing?: boolean;
		savingOptions?: boolean;
		deleting?: boolean;
		onRefreshMetadata: (_item: MediaItem) => void;
		onSaveOptions: (_item: MediaItem, _request: MediaItemUpdateRequest) => void;
		onDelete: (_item: MediaItem) => void;
	}

	let {
		item,
		qualityProfiles,
		refreshing = false,
		savingOptions = false,
		deleting = false,
		onRefreshMetadata,
		onSaveOptions,
		onDelete
	}: Props = $props();

	const qualityProfileOptions = $derived(
		qualityProfiles.map((profile) => ({ value: profile.id, label: profile.name }))
	);
	const metadataProviderLabel = $derived(providerDisplayName(item.externalProvider));
	const metadataProviderUrl = $derived(
		providerPageUrl(item.externalProvider, item.type, item.externalId, item.externalUrl)
	);

	function saveQualityProfile(value: string) {
		if (!value || value === item.qualityProfileId) {
			return;
		}
		onSaveOptions(item, {
			qualityProfileId: value,
			minimumAvailability: item.minimumAvailability
		});
	}

	function saveMinimumAvailability(value: string) {
		if (value === item.minimumAvailability || !item.qualityProfileId) {
			return;
		}
		onSaveOptions(item, {
			qualityProfileId: item.qualityProfileId,
			minimumAvailability: value as MinimumAvailability
		});
	}
</script>

<div class="ml-auto flex flex-wrap items-end gap-2.5">
	<div class="grid min-w-40 gap-1">
		<Label for="media-profile" class="text-xs">Quality Profile</Label>
		<Choice
			id="media-profile"
			value={item.qualityProfileId ?? ''}
			size="sm"
			options={qualityProfileOptions}
			disabled={savingOptions || qualityProfiles.length === 0}
			onValueChange={saveQualityProfile}
		/>
	</div>
	<div class="grid min-w-36 gap-1">
		<Label for="media-availability" class="text-xs">Min. Availability</Label>
		<Choice
			id="media-availability"
			value={item.minimumAvailability}
			size="sm"
			options={minimumAvailabilityOptions}
			disabled={savingOptions || !item.qualityProfileId}
			onValueChange={saveMinimumAvailability}
		/>
	</div>
	<div class="flex items-center">
		<Tooltip.Root>
			<Tooltip.Trigger>
				{#snippet child({ props })}
					<Button
						{...props}
						variant="outline"
						size="sm"
						href={metadataProviderUrl}
						target="_blank"
						rel="noreferrer"
						disabled={!metadataProviderUrl}
						class="rounded-tr-none rounded-br-none border-r-0"
						aria-label={`Open ${metadataProviderLabel} page in a new tab`}
					>
						<span>{metadataProviderLabel}</span>
						<ExternalLinkIcon aria-hidden="true" />
					</Button>
				{/snippet}
			</Tooltip.Trigger>
			<Tooltip.Content>Open {metadataProviderLabel} page</Tooltip.Content>
		</Tooltip.Root>
		<IconButton
			icon={RefreshCwIcon}
			label="Refresh metadata"
			tooltip={`Refresh metadata from ${metadataProviderLabel}`}
			disabled={refreshing}
			aria-busy={refreshing}
			class="rounded-l-none"
			onclick={() => onRefreshMetadata(item)}
		/>
	</div>
	<IconButton
		label="Delete media"
		variant="destructive"
		icon={TrashIcon}
		disabled={deleting}
		onclick={() => onDelete(item)}
	/>
</div>
