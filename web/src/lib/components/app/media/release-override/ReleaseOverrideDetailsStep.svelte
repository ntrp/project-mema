<script lang="ts">
	import { Textarea } from '$lib/components/ui/textarea';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { untrack } from 'svelte';
	import { languageOptionsFromCatalog } from '$lib/settings/languageCatalog';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import type {
		Language,
		MediaItem,
		ReleaseCandidate,
		ReleaseOverrideDetails
	} from '$lib/settings/types';
	import {
		detailsFromOverrideDraft,
		overrideDraftFromRelease,
		type ReleaseOverrideDraft
	} from '$lib/components/app/media/release-override/releaseOverrideDetails';
	import MultiSelect from '$lib/components/shared/filters/MultiSelect.svelte';
	import ReleaseOverrideMovieField from '$lib/components/app/media/release-override/ReleaseOverrideMovieField.svelte';
	import ReleaseOverrideSeriesFields from '$lib/components/app/media/release-override/ReleaseOverrideSeriesFields.svelte';
	import ReleaseOverrideIcon from '$lib/components/app/media/release-override/ReleaseOverrideIcon.svelte';

	interface Props {
		item: MediaItem;
		release: ReleaseCandidate;
		languages: Language[];
		qualityOptions: string[];
		grabbing?: boolean;
		onBack: () => void;
		onConfirm: (
			_item: MediaItem,
			_release: ReleaseCandidate,
			_overrideMatch: boolean,
			_details: ReleaseOverrideDetails
		) => void;
	}

	let {
		item,
		release,
		languages,
		qualityOptions,
		grabbing = false,
		onBack,
		onConfirm
	}: Props = $props();
	let draft = $state<ReleaseOverrideDraft>(
		untrack(() => overrideDraftFromRelease(item, release, languages))
	);

	const languageOptions = $derived(
		languageOptionsFromCatalog(languages).map(({ id, label, displayLabel }) => ({
			value: id,
			label,
			menuLabel: displayLabel
		}))
	);
	const isSeries = $derived(item.type === 'serie');
	const qualities = $derived([...new Set([draft.quality, ...qualityOptions].filter(Boolean))]);

	function submit(event: SubmitEvent) {
		event.preventDefault();
		onConfirm(item, release, true, detailsFromOverrideDraft(draft, languages));
	}
</script>

<form class="grid gap-5" onsubmit={submit}>
	<div class="grid gap-3">
		<div class="grid gap-1.5">
			<Label for="override-title">Title</Label>
			<Textarea
				id="override-title"
				readonly
				value={release.title}
				class="min-h-12 resize-y bg-muted break-all"
			/>
		</div>
		{#if isSeries}
			<ReleaseOverrideSeriesFields {item} {draft} />
		{:else}
			<ReleaseOverrideMovieField bind:value={draft.movieTitle} />
		{/if}
		<div class="grid gap-3 md:grid-cols-2">
			<div class="grid gap-1.5">
				<Label for="override-quality">Quality</Label>
				<Choice
					id="override-quality"
					bind:value={draft.quality}
					options={qualities}
					placeholder="Quality"
				/>
			</div>
			<MultiSelect
				id="override-languages"
				label="Languages"
				options={languageOptions}
				values={draft.languages}
				placeholder="Select languages"
				onChange={(values) => {
					draft.languages = values;
				}}
			/>
		</div>
		{#if isSeries}
			<div class="grid gap-1.5">
				<Label for="override-release-group">Release group</Label>
				<Input id="override-release-group" bind:value={draft.releaseGroup} />
			</div>
		{/if}
	</div>
	<div class="flex items-center justify-between gap-2">
		<Button type="button" variant="outline" onclick={onBack}>
			<ArrowLeftIcon aria-hidden="true" />
			<span>Back</span>
		</Button>
		<Button type="submit" aria-busy={grabbing} disabled={grabbing}>
			<ReleaseOverrideIcon />
			<span>{grabbing ? 'Queueing' : 'Grab with override'}</span>
		</Button>
	</div>
</form>
