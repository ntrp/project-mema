<script lang="ts">
	import EyeOffIcon from '@lucide/svelte/icons/eye-off';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import { resolve } from '$app/paths';
	import { Badge, type BadgeVariant } from '$lib/components/ui/badge';
	import AddButton from '$lib/components/shared/actions/AddButton.svelte';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import type { MediaSearchResult } from '$lib/settings/types';
	import { mediaBadgeToneClass } from '$lib/components/app/media/shared/mediaBadge';
	import { isUnreleasedMedia } from '$lib/components/app/media/shared/mediaRelease';
	import { mediaImageUrl } from '$lib/components/app/media/shared/mediaImage';
	import PosterPlaceholder from './PosterPlaceholder.svelte';

	interface Props {
		result: MediaSearchResult;
		detailsHref?: string;
		status?: { label: string; variant: BadgeVariant };
		adding?: boolean;
		actionLabel?: string;
		inLibrary?: boolean;
		onAdd?: (_candidate: MediaSearchResult) => void;
		onBlacklist?: (_candidate: MediaSearchResult) => void;
		onRestore?: () => void;
		blacklisting?: boolean;
		showBlacklistAction?: boolean;
		unreleased?: boolean;
	}

	let {
		result,
		detailsHref,
		status,
		adding = false,
		actionLabel = 'Add',
		inLibrary = false,
		onAdd,
		onBlacklist,
		onRestore,
		blacklisting = false,
		showBlacklistAction = false,
		unreleased
	}: Props = $props();

	const isUnreleased = $derived(unreleased ?? isUnreleasedMedia(result));
	const poster = $derived(mediaImageUrl(result.posterPath, detailsHref ? 'w500' : 'w342'));
	const href = $derived(
		detailsHref ??
			(result.externalProvider && result.externalId
				? resolve('/media/[provider]/[type]/[externalId]', {
						provider: result.externalProvider,
						type: result.type,
						externalId: result.externalId
					})
				: undefined)
	);
	const statusId = $props.id();
</script>

<article class="group/poster @container relative min-w-0 snap-start" aria-label={result.title}>
	<div
		class={[
			'relative aspect-2/3 overflow-hidden rounded-md border bg-card motion-safe:transition-[transform,border-color,box-shadow] has-[a:focus-visible]:outline-2 has-[a:focus-visible]:outline-ring group-focus-within/poster:z-[2] group-hover/poster:z-[2] motion-safe:group-hover/poster:-translate-y-1 motion-safe:group-hover/poster:shadow-xl',
			isUnreleased ? 'border-warning' : 'border-border group-hover/poster:border-primary/50'
		]}
	>
		{#if poster}
			<img class="block size-full object-cover" src={poster} alt="" loading="lazy" />
		{:else}
			<PosterPlaceholder label={result.title} />
		{/if}
		{#if !onRestore && href}
			<a
				class="absolute inset-0 z-[1] rounded-md focus-visible:outline-none"
				{href}
				aria-describedby={status || inLibrary ? statusId : undefined}
				aria-label={`Open ${result.title} details`}
			></a>
		{/if}
		<Badge
			class={`pointer-events-none absolute top-2 left-2 z-[3] h-auto py-1 font-bold uppercase ${mediaBadgeToneClass(result.type)}`}
		>
			{result.type === 'movie' ? 'Movie' : 'Series'}
		</Badge>
		{#if isUnreleased}
			<Badge
				variant="pending"
				class="pointer-events-none absolute top-11 left-2 z-[3] group-focus-within/poster:sr-only group-hover/poster:sr-only"
				>Unreleased</Badge
			>
		{/if}
		{#if status || inLibrary}
			<Badge
				id={statusId}
				variant={status?.variant ?? 'success'}
				class="pointer-events-none absolute bottom-2 left-2 z-[3] h-auto min-h-6 max-w-[calc(100%-1rem)] text-center leading-tight whitespace-normal"
			>
				{status?.label ?? 'In library'}
			</Badge>
		{/if}
		<div
			class={[
				'poster-info pointer-events-none absolute inset-0 z-[2] flex flex-col justify-end gap-1.5 bg-card/85 px-2 pt-12 text-primary-foreground opacity-0 motion-safe:transition-opacity group-hover/poster:opacity-100 group-focus-within/poster:opacity-100 @[190px]:px-3',
				status ? 'pb-14' : inLibrary ? 'pb-10' : 'pb-2'
			]}
		>
			<span class="text-sm leading-none">{result.year ?? 'Unknown'}</span>
			<h3 class="line-clamp-2 text-base leading-tight wrap-anywhere @[190px]:text-xl">
				{result.title}
			</h3>
			<p class="hidden text-[13px] leading-tight @[190px]:line-clamp-4">
				{result.overview ?? 'No overview available.'}
			</p>
			{#if onRestore || (showBlacklistAction && onBlacklist)}
				<div class="pointer-events-auto absolute top-2 right-2">
					{#if onRestore}
						<IconButton
							icon={EyeIcon}
							label={`Remove ${result.title} from blacklist`}
							confirm={{
								title: 'Remove from blacklist',
								description: `Remove "${result.title}" from the discovery blacklist?`,
								confirmLabel: 'Remove',
								confirmingLabel: 'Removing'
							}}
							disabled={blacklisting}
							tooltip="Remove from blacklist"
							onclick={onRestore}
						/>
					{:else}
						<IconButton
							icon={EyeOffIcon}
							label={`Hide ${result.title} from discover`}
							tooltip="Hide from discover"
							disabled={blacklisting}
							onclick={() => onBlacklist?.(result)}
						/>
					{/if}
				</div>
			{/if}
			{#if !inLibrary && onAdd}
				<AddButton
					{adding}
					label={actionLabel}
					aria-label={`${actionLabel} — ${result.title}`}
					class="pointer-events-auto h-auto min-h-9 max-w-full self-start px-2 py-1 text-[13px] leading-tight whitespace-normal"
					onclick={() => onAdd?.(result)}
				/>
			{/if}
		</div>
	</div>
</article>

<style>
	@media (hover: none), (pointer: coarse) {
		.poster-info {
			opacity: 1;
			background: linear-gradient(transparent 12%, var(--card) 47%);
		}

		.poster-info p {
			display: none;
		}
	}
</style>
