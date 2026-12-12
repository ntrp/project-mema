<script lang="ts">
	import { onDestroy } from 'svelte';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { Button } from '$lib/components/ui/button';
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import type { MediaItem } from '$lib/settings/types';
	import AliasEditor from './AliasEditor.svelte';
	import AliasRows from './AliasRows.svelte';
	import type { Alias, AliasChange } from './aliases';
	import { changeAlias } from './aliasesApi';

	let { item, canManage }: { item: MediaItem; canManage: boolean } = $props();
	const cache = useQueryClient();
	const lifetime = new AbortController();
	const local = $derived(item.aliases?.filter((alias) => alias.local) ?? []);
	const providers = $derived(item.aliases?.filter((alias) => !alias.local) ?? []);
	let editor = $state<{ alias?: Alias }>();
	let busy = $state(false);
	let error = $state('');

	onDestroy(() => lifetime.abort());

	function edit(alias?: Alias) {
		error = '';
		editor = { alias };
	}

	function close() {
		if (busy) return;
		editor = undefined;
		error = '';
	}

	async function save(change: AliasChange) {
		if (busy || !canManage) return;
		busy = true;
		error = '';
		try {
			await changeAlias(cache, item.id, change, lifetime.signal);
			editor = undefined;
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'Could not save alias changes. Try again.';
		} finally {
			busy = false;
		}
	}
</script>

<section class="grid min-w-0 gap-3" aria-labelledby="anime-aliases-title">
	<div>
		<SectionHeading title="Anime aliases" titleId="anime-aliases-title" class="mb-1">
			{#snippet actions()}
				{#if canManage}
					<Button size="sm" disabled={busy} onclick={() => edit()}>Add alias</Button>
				{/if}
			{/snippet}
		</SectionHeading>
		<p class="text-sm text-muted-foreground">Enabled aliases help find and match releases.</p>
	</div>
	{#if error && !editor}
		<p role="alert" class="text-sm text-destructive">{error}</p>
	{/if}
	<AliasRows title="Local aliases" rows={local} {canManage} {busy} {edit} {save} />
	{#if providers.length}
		<AliasRows title="Provider aliases" rows={providers} {canManage} {busy} {edit} {save} />
	{/if}
	{#if editor && canManage}
		<AliasEditor original={editor.alias} {busy} {error} {close} {save} />
	{/if}
</section>
