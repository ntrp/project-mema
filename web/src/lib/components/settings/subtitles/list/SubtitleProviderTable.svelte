<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import ConfirmActionButton from '$lib/components/shared/ConfirmActionButton.svelte';
	import IntegrationTestStatus from '$lib/components/settings/shared/IntegrationTestStatus.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import type {
		IntegrationTestResults,
		SubtitleProvider,
		SubtitleProviderCatalogEntry
	} from '$lib/settings/types';
	import { runtimeLabel, runtimeVariant } from '../catalog/subtitleProviderCatalogFilters';

	interface Props {
		providers: SubtitleProvider[];
		catalog: SubtitleProviderCatalogEntry[];
		testingId?: string;
		testResults: IntegrationTestResults;
		onEdit: (_provider: SubtitleProvider) => void;
		onDelete: (_id: string) => void | Promise<void>;
		onTest: (_id: string) => void | Promise<void>;
	}

	let { providers, catalog, testingId, testResults, onEdit, onDelete, onTest }: Props = $props();

	function entryFor(provider: SubtitleProvider) {
		return catalog.find(
			(entry) => entry.key === provider.catalogKey || entry.key === provider.type
		);
	}
</script>

<Table.Root containerClass="rounded-md border" aria-label="Subtitle providers" class="min-w-180">
	<Table.Header class="bg-card text-left text-xs font-extrabold text-muted-foreground">
		<Table.Row>
			<Table.Head class="px-3 py-2">Name</Table.Head>
			<Table.Head class="px-3 py-2">Support</Table.Head>
			<Table.Head class="px-3 py-2">Enabled</Table.Head>
			<Table.Head class="px-3 py-2">Test</Table.Head>
			<Table.Head class="w-px px-3 py-2">Actions</Table.Head>
		</Table.Row>
	</Table.Header>
	<Table.Body>
		{#each providers as provider (provider.id)}
			{@const entry = entryFor(provider)}
			{@const supported = provider.runtimeStatus === 'supported'}
			<Table.Row>
				<Table.Cell class="px-3 py-2 whitespace-normal">
					<div class="font-bold text-foreground">{provider.name}</div>
					<div class="text-xs text-muted-foreground">{entry?.displayName ?? provider.type}</div>
				</Table.Cell>
				<Table.Cell class="px-3 py-2 whitespace-normal">
					<Badge variant={runtimeVariant(provider.runtimeStatus)}
						>{runtimeLabel(provider.runtimeStatus)}</Badge
					>
					{#if !supported}
						<p class="text-xs text-muted-foreground">{provider.runtimeMessage}</p>
					{/if}
				</Table.Cell>
				<Table.Cell class="px-3 py-2 whitespace-normal"
					>{supported && provider.enabled ? 'Enabled' : 'Disabled'}</Table.Cell
				>
				<Table.Cell class="px-3 py-2 whitespace-normal">
					{#if supported}
						<IntegrationTestStatus
							enabled={provider.enabled}
							result={testResults[provider.id]}
							testing={testingId === provider.id}
						/>
					{:else}
						Unavailable
					{/if}
				</Table.Cell>
				<Table.Cell class="px-3 py-2 whitespace-normal">
					<div class="flex justify-end gap-2">
						{#if supported}
							<Button
								type="button"
								size="sm"
								variant="outline"
								disabled={entry?.runtimeStatus !== 'supported'}
								aria-label={`Edit ${provider.name}`}
								onclick={() => onEdit(provider)}
							>
								Edit
							</Button>
							<Button
								type="button"
								size="sm"
								variant="outline"
								disabled={testingId === provider.id}
								aria-label={`Test ${provider.name}`}
								onclick={() => onTest(provider.id)}
							>
								Test
							</Button>
						{/if}
						<ConfirmActionButton
							label={`Delete ${provider.name}`}
							title="Delete subtitle provider"
							description={`Delete subtitle provider "${provider.name}"?`}
							confirmLabel="Delete provider"
							onConfirm={() => onDelete(provider.id)}
						>
							Delete
						</ConfirmActionButton>
					</div>
				</Table.Cell>
			</Table.Row>
		{:else}
			<Table.Row>
				<Table.Cell class="px-3 py-8 text-center text-muted-foreground" colspan={5}>
					No subtitle providers configured.
				</Table.Cell>
			</Table.Row>
		{/each}
	</Table.Body>
</Table.Root>
