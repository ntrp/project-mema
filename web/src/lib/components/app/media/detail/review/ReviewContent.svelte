<script lang="ts">
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { Button } from '$lib/components/ui/button';
	import { kindLabels } from '../aliases/aliases';
	import ProviderField from './ProviderField.svelte';
	import ReviewNumbering from './ReviewNumbering.svelte';
	import { reviewQuery, selectSource, type Selection } from './review';

	interface Props {
		id: string;
		canManage: boolean;
		series: boolean;
		saving: boolean;
	}

	let { id, canManage, series, saving = $bindable() }: Props = $props();
	const cache = useQueryClient();
	const query = createQuery(() => reviewQuery(id));
	const review = $derived(query.data);
	const groups = $derived([
		{ name: 'Identity', rows: review?.fields.filter((row) => row.field !== 'aliases') ?? [] },
		{ name: 'Aliases', rows: review?.fields.filter((row) => row.field === 'aliases') ?? [] },
		...(series ? [{ name: 'Episodes', rows: review?.episodes ?? [] }] : [])
	]);
	const local = $derived(review?.aliases.filter((alias) => alias.local) ?? []);
	let active = $state('Identity');
	const rows = $derived(groups.find((group) => group.name === active)?.rows ?? []);
	const ordered = $derived(rows.toSorted((a, b) => Number(b.conflict) - Number(a.conflict)));
	let error = $state('');
	let message = $state('');

	async function choose(selection: Selection) {
		if (!canManage || saving) return;
		saving = true;
		error = '';
		message = '';
		try {
			await selectSource(cache, id, selection);
			message = 'Library choice saved.';
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'Could not save your selection.';
		} finally {
			saving = false;
		}
	}
</script>

{#if query.isPending}
	<p role="status">Loading provider data…</p>
{:else if query.error}
	<div class="grid gap-3">
		<p class="text-destructive" role="alert">{query.error.message}</p>
		<Button class="justify-self-start" variant="outline" onclick={() => query.refetch()}
			>Retry</Button
		>
	</div>
{:else if review}
	<div class="flex min-h-0 min-w-0 flex-col gap-3">
		<div role="group" aria-label="Provider comparisons" class="flex flex-wrap gap-1">
			{#each groups as group (group.name)}
				{@const count = group.rows.filter((row) => row.conflict).length}
				<Button
					aria-pressed={active === group.name}
					variant={active === group.name ? 'secondary' : 'ghost'}
					size="sm"
					onclick={() => {
						active = group.name;
						error = '';
						message = '';
					}}
				>
					{group.name}
					{#if count}
						<span class="text-xs font-semibold text-primary">{count}</span>
						<span class="sr-only">{count === 1 ? 'conflict' : 'conflicts'}</span>
					{/if}
				</Button>
			{/each}
		</div>
		{#if error}<p role="alert" class="text-destructive">{error}</p>{/if}
		{#if message}<p role="status">{message}</p>{/if}
		{#key active}
			<div class="grid min-h-0 min-w-0 auto-rows-max gap-3 overflow-y-auto pr-1">
				{#if active === 'Episodes'}
					<ReviewNumbering
						current={review.numberingStrategy}
						choose={canManage ? choose : undefined}
					/>
				{:else if active === 'Aliases'}
					<p class="text-muted-foreground">
						Only enabled provider titles are compared. Manage aliases on the media page.
					</p>
				{/if}
				{#if !rows.length}
					<p class="text-muted-foreground">No provider data for this section.</p>
				{:else if !ordered[0].conflict}
					<p class="text-muted-foreground">No conflicting values.</p>
				{/if}
				{#each ordered as row (row.episodeId ?? row.label)}
					<ProviderField {row} choose={canManage ? choose : undefined} />
				{/each}
				{#if active === 'Aliases' && local.length}
					<section aria-label="Local aliases" class="grid min-w-0 gap-2 rounded-xl border p-3">
						<h3 class="font-semibold">Local aliases</h3>
						{#each local as alias (alias.id)}
							<p class="wrap-anywhere">
								<bdi>{alias.alias}</bdi> · {kindLabels[alias.kind]} · {alias.language ||
									'No language'}
								· {alias.enabled ? 'Enabled' : 'Disabled'}
							</p>
						{/each}
					</section>
				{/if}
			</div>
		{/key}
	</div>
{/if}
