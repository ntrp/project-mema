<script lang="ts">
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import FolderOpenIcon from '@lucide/svelte/icons/folder-open';
	import HardDriveIcon from '@lucide/svelte/icons/hard-drive';
	import LoaderCircleIcon from '@lucide/svelte/icons/loader-circle';
	import type { Snippet } from 'svelte';
	import type { TreeNode } from './libraryFolderTree';

	interface Props {
		visibleNodes: TreeNode[];
		selectedPath: string;
		draftParent?: string;
		draft?: Snippet;
		onSelect: (_path: string) => void;
		onToggle: (_path: string) => void;
	}

	let { visibleNodes, selectedPath, draftParent, draft, onSelect, onToggle }: Props = $props();
	let focusedPath = $state('');
	const tabStop = $derived(
		[focusedPath, selectedPath, visibleNodes[0]?.path].find((path) =>
			visibleNodes.some((node) => node.path === path)
		)
	);

	function revealRow(row: HTMLElement) {
		const frame = globalThis.requestAnimationFrame(() => {
			const tree = row.parentElement;
			if (!tree) return;
			const top = row.offsetTop;
			const bottom = top + row.offsetHeight;
			if (top < tree.scrollTop) tree.scrollTop = top;
			else if (bottom > tree.scrollTop + tree.clientHeight) {
				tree.scrollTop = bottom - tree.clientHeight;
			}
		});
		return () => globalThis.cancelAnimationFrame(frame);
	}

	function canExpand(node: TreeNode) {
		return !node.loaded || node.children.length > 0;
	}

	function toggle(node: TreeNode) {
		if (!node.loading && canExpand(node)) onToggle(node.path);
	}

	function navigate(event: KeyboardEvent, node: TreeNode, index: number, tree: Element | null) {
		let next: number | undefined;
		switch (event.key) {
			case 'ArrowUp':
				next = index - 1;
				break;
			case 'ArrowDown':
				next = index + 1;
				break;
			case 'Home':
				next = 0;
				break;
			case 'End':
				next = visibleNodes.length - 1;
				break;
			case 'ArrowRight':
				if (node.expanded && node.children.length) next = index + 1;
				else if (!node.expanded) toggle(node);
				break;
			case 'ArrowLeft':
				if (node.expanded && node.children.length) toggle(node);
				else next = visibleNodes.findIndex((entry) => entry.path === node.parentPath);
				break;
			default:
				return;
		}
		event.preventDefault();
		if (next !== undefined && next >= 0) {
			tree?.querySelectorAll('[data-folder-row]')[next]?.closest('button')?.focus();
		}
	}
</script>

<div
	class="relative max-h-64 min-w-0 overflow-auto rounded-md border bg-background p-1"
	role="tree"
	aria-label="Server folders"
>
	{#each visibleNodes as node, index (node.path)}
		{@const Icon = node.path === '/' ? HardDriveIcon : node.expanded ? FolderOpenIcon : FolderIcon}
		{@const hidden = node.name.startsWith('.')}
		{@const selected = !draftParent && selectedPath === node.path}
		<div
			{@attach selected ? revealRow : undefined}
			class="grid grid-cols-[1.5rem_minmax(0,1fr)] items-center rounded-sm px-1 text-sm hover:bg-muted aria-selected:bg-primary/10 aria-selected:ring-1 aria-selected:ring-primary/35 aria-selected:ring-inset"
			style:padding-inline-start={`min(${0.25 + node.depth}rem, 40%)`}
			role="treeitem"
			aria-label={node.name}
			aria-level={node.depth + 1}
			aria-selected={selected}
			aria-expanded={canExpand(node) ? node.expanded : undefined}
			aria-busy={node.loading || undefined}
		>
			{#if canExpand(node)}
				<button
					type="button"
					class="col-start-1 row-start-1 grid size-6 cursor-pointer place-items-center rounded-sm text-muted-foreground hover:bg-foreground/10 hover:text-foreground disabled:cursor-wait"
					aria-label={node.expanded ? 'Collapse folder' : 'Expand folder'}
					tabindex={-1}
					disabled={node.loading || !!draftParent}
					onclick={() => toggle(node)}
				>
					{#if node.loading}
						<LoaderCircleIcon class="size-3 motion-safe:animate-spin" aria-hidden="true" />
					{:else}
						<ChevronRightIcon
							class={['size-3.5', node.expanded && 'rotate-90']}
							aria-hidden="true"
						/>
					{/if}
				</button>
			{/if}
			<button
				type="button"
				class="col-start-2 row-start-1 flex min-w-0 cursor-pointer items-center gap-2 rounded-sm px-1.5 py-1.5 text-start focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring"
				data-folder-row={node.path}
				tabindex={tabStop === node.path ? 0 : -1}
				disabled={!!draftParent}
				onfocus={() => (focusedPath = node.path)}
				onkeydown={(event) =>
					navigate(event, node, index, event.currentTarget.closest('[role=tree]'))}
				ondblclick={() => toggle(node)}
				onclick={() => onSelect(node.path)}
			>
				<Icon
					class={[
						'size-4 shrink-0',
						node.depth
							? 'fill-amber-400/25 text-amber-600 dark:text-amber-400'
							: 'text-muted-foreground',
						hidden && 'opacity-45'
					]}
					aria-hidden="true"
				/>
				<span class={['truncate', hidden && 'text-muted-foreground']}>{node.name}</span>
			</button>
			{#if node.error}
				<p class="col-start-2 px-1.5 pb-1.5 text-xs text-destructive" role="status">{node.error}</p>
			{/if}
		</div>
		{#if draftParent === node.path && draft}
			<div
				class="grid grid-cols-[1.5rem_minmax(0,1fr)] items-center rounded-sm bg-primary/10 px-1 ring-1 ring-primary/35 ring-inset"
				style:padding-inline-start={`min(${1.25 + node.depth}rem, 40%)`}
				role="treeitem"
				aria-label="New folder"
				aria-selected="true"
				aria-level={node.depth + 2}
			>
				<div class="col-start-2 min-w-0">{@render draft()}</div>
			</div>
		{/if}
	{/each}
</div>
