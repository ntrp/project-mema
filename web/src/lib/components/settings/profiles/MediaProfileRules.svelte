<script lang="ts">
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import * as Card from '$lib/components/ui/card';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import type { MediaProfileForm, QualitySizeSetting } from '$lib/settings/types';
	import MediaProfileDecisionSettings from './MediaProfileDecisionSettings.svelte';

	interface Props {
		form: MediaProfileForm;
		qualities: QualitySizeSetting[];
		onChange: (_form: MediaProfileForm) => void;
	}

	let { form, qualities, onChange }: Props = $props();

	let qualityNames = $derived(
		new Map(qualities.map((quality) => [quality.qualityId, quality.name]))
	);
	let selectedQualities = $derived(
		form.qualityIds.map((qualityId) => ({
			value: qualityId,
			label: qualityNames.get(qualityId) ?? qualityId
		}))
	);
	function patch(patchValue: Partial<MediaProfileForm>) {
		onChange({ ...form, ...patchValue });
	}
</script>

<Card.Root class="md:col-span-2">
	<Card.Header>
		<Card.Title>General</Card.Title>
	</Card.Header>
	<Card.Content class="grid gap-4">
		<div class="grid gap-4 md:grid-cols-2">
			<div class="grid gap-2 text-sm">
				<Label for="profile-name">Name</Label>
				<Input
					id="profile-name"
					value={form.name}
					type="text"
					maxlength={200}
					required
					oninput={(event) => patch({ name: event.currentTarget.value })}
				/>
			</div>
			<Label class="flex h-10 items-center gap-2 self-end text-muted-foreground">
				<Checkbox
					checked={form.isDefault}
					onCheckedChange={(checked) => patch({ isDefault: checked === true })}
				/>
				<span>Default profile</span>
			</Label>
		</div>

		<div class="grid gap-4 md:grid-cols-2">
			<div class="grid gap-2 text-sm">
				<Label for="profile-container">Target container</Label>
				<Choice
					id="profile-container"
					options={[
						{ value: 'mkv', label: 'MKV' },
						{ value: 'mp4', label: 'MP4' }
					]}
					value={form.finalContainer}
					onValueChange={(value: string) => patch({ finalContainer: value as 'mkv' | 'mp4' })}
				/>
			</div>
		</div>

		<Label class="flex items-center gap-2 text-muted-foreground">
			<Checkbox
				checked={form.upgradesAllowed}
				onCheckedChange={(checked) => patch({ upgradesAllowed: checked === true })}
			/>
			<span>Allow replacing existing releases when the candidate is better</span>
		</Label>

		<div class="grid gap-4 md:grid-cols-2">
			<div class="grid gap-2 text-sm">
				<Label for="profile-cutoff">Upgrade until</Label>
				<Choice
					id="profile-cutoff"
					placeholder="No quality cutoff"
					options={[{ value: '', label: 'No quality cutoff' }, ...selectedQualities]}
					value={form.upgradeUntilQualityId ?? ''}
					disabled={!form.upgradesAllowed || selectedQualities.length === 0}
					onValueChange={(value: string) => patch({ upgradeUntilQualityId: value || undefined })}
				/>
			</div>
			<MediaProfileDecisionSettings {form} onChange={(value) => onChange(value)} />

			<div class="grid gap-2 text-sm">
				<Label for="minimum-score">Minimum custom format score</Label>
				<Input
					id="minimum-score"
					type="number"
					value={form.minimumCustomFormatScore}
					inputmode="numeric"
					oninput={(event) =>
						patch({ minimumCustomFormatScore: event.currentTarget.valueAsNumber })}
				/>
			</div>
			<div class="grid gap-2 text-sm">
				<Label for="upgrade-score">Upgrade until custom format score</Label>
				<Input
					id="upgrade-score"
					type="number"
					value={form.upgradeUntilCustomFormatScore}
					inputmode="numeric"
					oninput={(event) =>
						patch({ upgradeUntilCustomFormatScore: event.currentTarget.valueAsNumber })}
				/>
			</div>
			<div class="grid gap-2 text-sm">
				<Label for="score-increment">Minimum score increment</Label>
				<Input
					id="score-increment"
					type="number"
					min="0"
					value={form.minimumCustomFormatScoreIncrement}
					inputmode="numeric"
					oninput={(event) =>
						patch({ minimumCustomFormatScoreIncrement: event.currentTarget.valueAsNumber })}
				/>
			</div>
		</div>
	</Card.Content>
</Card.Root>
