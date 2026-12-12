<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import ConfirmActionButton from '$lib/components/shared/ConfirmActionButton.svelte';
	import { mediaRatingProvider } from '../mediaDetail';
	import { kindLabels, type Alias, type AliasChange } from './aliases';

	interface Props {
		title: string;
		rows: Alias[];
		canManage: boolean;
		busy: boolean;
		edit: (_alias: Alias) => void;
		save: (_change: AliasChange) => Promise<void>;
	}
	let { title, rows, canManage, busy, edit, save }: Props = $props();
</script>

<div class="min-w-0 overflow-hidden rounded-xl border border-border bg-card">
	<h3 class="bg-muted/50 px-4 py-2 text-sm font-semibold">{title}</h3>
	{#if rows.length}
		<ul aria-label={title} class="max-h-80 divide-y divide-border overflow-y-auto">
			{#each rows as row (row.id)}
				{@const toggle = row.enabled ? 'Disable' : 'Enable'}
				<li class="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
					<div class="grid min-w-0 flex-1 basis-52 gap-1">
						<div class="flex flex-wrap items-center gap-2">
							<bdi class="min-w-0 text-sm font-medium wrap-anywhere">{row.alias}</bdi>
							<Badge variant={row.enabled ? 'secondary' : 'outline'}>
								{row.enabled ? 'Enabled' : 'Disabled'}
							</Badge>
						</div>
						<p class="text-xs wrap-anywhere text-muted-foreground">
							{kindLabels[row.kind]} · {row.language || 'No language specified'}
							{#if !row.local}
								· {row.providerName ? mediaRatingProvider(row.providerName) : 'Library metadata'}
								{#if row.source}
									· {row.source}{/if}
							{/if}
						</p>
					</div>
					{#if canManage}
						<div class="flex flex-wrap items-center gap-1.5">
							<Button
								size="sm"
								variant="outline"
								aria-label={`${toggle} ${row.alias}`}
								disabled={busy}
								onclick={() => save({ action: 'toggle', id: row.id, enabled: !row.enabled })}
								>{toggle}</Button
							>
							{#if row.local}
								<Button
									size="sm"
									variant="outline"
									aria-label={`Edit ${row.alias}`}
									disabled={busy}
									onclick={() => edit(row)}>Edit</Button
								>
								<ConfirmActionButton
									size="sm"
									label={`Delete ${row.alias}`}
									title="Delete local alias?"
									description={`Remove “${row.alias}” from this title? Provider aliases stay unchanged.`}
									confirmLabel="Delete alias"
									disabled={busy}
									onConfirm={() => save({ action: 'delete', id: row.id })}
									>Delete</ConfirmActionButton
								>
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	{:else}
		<p class="px-4 py-3 text-sm text-muted-foreground">No local aliases yet.</p>
	{/if}
</div>
