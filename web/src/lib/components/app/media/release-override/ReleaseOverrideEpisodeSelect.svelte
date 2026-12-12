<script lang="ts">
	import MultiSelect from '$lib/components/shared/filters/MultiSelect.svelte';
	import type { MediaMetadataEpisode } from '$lib/settings/types';
	import {
		episodeKey,
		episodeLabel,
		episodeNumbers,
		episodeValueFromNumbers
	} from './releaseOverrideSeriesOptions';

	interface Props {
		value: string;
		episodes: MediaMetadataEpisode[];
		onChange: (_value: string) => void;
	}

	let { value, episodes, onChange }: Props = $props();

	const options = $derived(
		episodes.map((episode) => ({
			value: episodeKey(episode.episodeNumber),
			label: episodeLabel(episode)
		}))
	);

	function update(keys: string[]) {
		onChange(episodeValueFromNumbers(keys.map((key) => Number(key.slice(1)))));
	}
</script>

<MultiSelect
	id="override-episodes"
	label="Episodes"
	placeholder="Select episodes"
	values={episodeNumbers(value).map(episodeKey)}
	{options}
	disabled={episodes.length === 0}
	onChange={update}
/>
