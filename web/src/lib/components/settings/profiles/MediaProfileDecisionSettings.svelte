<script lang="ts">
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import { Label } from '$lib/components/ui/label';
	import type { MediaProfileForm } from '$lib/settings/types';

	interface Props {
		form: MediaProfileForm;
		onChange: (_form: MediaProfileForm) => void;
	}

	let { form, onChange }: Props = $props();

	function patch(patchValue: Partial<MediaProfileForm>) {
		onChange({ ...form, ...patchValue });
	}
</script>

<div class="grid gap-2 text-sm">
	<Label for="preferred-protocol">Preferred protocol</Label>
	<Choice
		id="preferred-protocol"
		options={[
			{ value: 'any', label: 'No protocol preference' },
			{ value: 'torrent', label: 'Prefer torrents' },
			{ value: 'usenet', label: 'Prefer Usenet' }
		]}
		value={form.preferredProtocol}
		onValueChange={(value: string) =>
			patch({ preferredProtocol: value as MediaProfileForm['preferredProtocol'] })}
	/>
</div>

<div class="grid gap-2 text-sm">
	<Label for="pack-preference">Series pack preference</Label>
	<Choice
		id="pack-preference"
		options={[
			{ value: 'auto', label: 'Automatic' },
			{ value: 'preferPacks', label: 'Prefer season packs' },
			{ value: 'preferEpisodes', label: 'Prefer episodes' }
		]}
		value={form.seriesPackPreference}
		onValueChange={(value: string) =>
			patch({ seriesPackPreference: value as MediaProfileForm['seriesPackPreference'] })}
	/>
</div>
