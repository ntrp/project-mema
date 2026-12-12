<script lang="ts">
	import AddButton from '$lib/components/shared/actions/AddButton.svelte';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import MusicIcon from '@lucide/svelte/icons/music';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import * as Card from '$lib/components/ui/card';
	import * as Table from '$lib/components/ui/table';
	import MultiSelect from '$lib/components/shared/filters/MultiSelect.svelte';
	import { defaultAudioTarget } from '$lib/settings/forms';
	import { audioChannelOptions, audioCodecOptions } from './profileTargetOptions';
	import {
		nextTargetLanguageId,
		targetLanguageChoices,
		targetLanguageDisplayLabel,
		targetLanguageKey,
		targetLanguageValue
	} from './profileTargetLanguages';
	import type { Language, MediaProfileForm } from '$lib/settings/types';

	type AudioTarget = MediaProfileForm['audioTargets'][number];

	interface Props {
		form: MediaProfileForm;
		languages: Language[];
		onChange: (_form: MediaProfileForm) => void;
	}

	let { form, languages, onChange }: Props = $props();
	let targets = $derived(form.audioTargets ?? []);
	let selected = $derived(
		new Set(targets.map((target) => targetLanguageKey(target.languageId, languages)))
	);
	let nextLanguageId = $derived(nextTargetLanguageId(languages, selected));
	const codecs = [{ value: '__any', label: 'Any codec' }, ...audioCodecOptions];

	function patch(audioTargets: AudioTarget[]) {
		onChange({ ...form, audioTargets });
	}
	function add() {
		if (!nextLanguageId) return;
		patch([...targets, { ...defaultAudioTarget(), languageId: nextLanguageId }]);
	}
	function update(index: number, value: Partial<AudioTarget>) {
		patch(targets.map((target, row) => (row === index ? { ...target, ...value } : target)));
	}
	function remove(index: number) {
		if (targets.length <= 1) return;
		patch(targets.filter((_, row) => row !== index));
	}
</script>

<Tooltip.Provider
	><Card.Root>
		<Card.Header class="flex flex-row items-center justify-between gap-3">
			<Card.Title class="flex items-center gap-2">
				<MusicIcon aria-hidden="true" />
				<span>Audio targets</span>
			</Card.Title>
			<AddButton label="Add audio target" size="sm" disabled={!nextLanguageId} onclick={add} />
		</Card.Header>
		<Card.Content class="mt-2 grid gap-4">
			<div class="grid gap-3 md:grid-cols-2">
				<Label class="flex items-center gap-2 text-sm text-muted-foreground">
					<Checkbox
						checked={form.removeUnwantedAudio}
						onCheckedChange={(checked) =>
							onChange({ ...form, removeUnwantedAudio: checked === true })}
					/>
					Remove audio tracks that are not wanted
				</Label>
				<div class="grid gap-2">
					<Label for="audio-lossy-transcode-policy">Conversion</Label><Choice
						id="audio-lossy-transcode-policy"
						options={[
							{ value: 'disabled', label: 'Disabled' },
							{ value: 'losslessToLossy', label: 'From lossless' },
							{ value: 'lossyToLossy', label: 'From lossy' }
						]}
						value={form.audioLossyTranscodePolicy ?? 'disabled'}
						onValueChange={(value) =>
							onChange({
								...form,
								audioLossyTranscodePolicy: value as MediaProfileForm['audioLossyTranscodePolicy']
							})}
					/>
				</div>
			</div>
			<Table.Root aria-label="Audio targets" class="min-w-190 table-fixed">
				<Table.Header>
					<Table.Row>
						<Table.Head class="w-60 text-left">Language</Table.Head>
						<Table.Head class="w-36 text-left">Target codec</Table.Head>
						<Table.Head class="w-36 text-left">Target channels</Table.Head>
						<Table.Head class="w-24 text-left">Minimum Bitrate</Table.Head>
						<Table.Head class="w-20 text-right">Score</Table.Head>
						<Table.Head class="w-14 text-right"><span class="sr-only">Actions</span></Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each targets as target, index (target.languageId)}
						{@const languageLabel = targetLanguageDisplayLabel(target.languageId, languages)}
						<Table.Row>
							<Table.Cell>
								<Choice
									label={`Audio language for ${languageLabel}`}
									options={targetLanguageChoices(languages, target.languageId, selected)}
									value={targetLanguageValue(target.languageId, languages)}
									onValueChange={(value) => update(index, { languageId: value })}
								/>
							</Table.Cell>
							<Table.Cell>
								<Choice
									label={`Target codec for ${languageLabel}`}
									options={codecs}
									placeholder="Any codec"
									value={target.targetCodec ?? '__any'}
									onValueChange={(value) =>
										update(index, { targetCodec: value === '__any' ? undefined : value })}
								/>
							</Table.Cell>
							<Table.Cell>
								<MultiSelect
									id={`audio-target-channels-${target.languageId}`}
									label={`Target channels for ${languageLabel}`}
									labelClass="sr-only"
									values={target.targetChannels ?? []}
									options={audioChannelOptions}
									placeholder="Any channels"
									onChange={(values) => update(index, { targetChannels: values })}
								/>
							</Table.Cell>
							<Table.Cell>
								<Input
									aria-label={`Minimum bitrate kbps for ${languageLabel}`}
									type="number"
									value={target.minimumBitrateKbps ?? ''}
									oninput={(event) =>
										update(index, { minimumBitrateKbps: event.currentTarget.valueAsNumber })}
								/>
							</Table.Cell>
							<Table.Cell class="text-right">
								<Input
									aria-label={`Audio score for ${languageLabel}`}
									class="ml-auto w-20 text-right"
									type="number"
									value={target.score}
									oninput={(event) => update(index, { score: event.currentTarget.valueAsNumber })}
								/>
							</Table.Cell>
							<Table.Cell class="pl-3 text-right">
								<IconButton
									icon={TrashIcon}
									label={`Remove audio target for ${languageLabel}`}
									variant="destructive"
									disabled={targets.length <= 1}
									onclick={() => remove(index)}
								/>
							</Table.Cell>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>
		</Card.Content>
	</Card.Root></Tooltip.Provider
>
