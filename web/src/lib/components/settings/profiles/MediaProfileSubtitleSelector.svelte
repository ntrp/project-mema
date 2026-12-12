<script lang="ts">
	import AddButton from '$lib/components/shared/actions/AddButton.svelte';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import * as Tooltip from '$lib/components/ui/tooltip';
	import CaptionsIcon from '@lucide/svelte/icons/captions';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import * as Card from '$lib/components/ui/card';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import * as Table from '$lib/components/ui/table';
	import MultiSelect from '$lib/components/shared/filters/MultiSelect.svelte';
	import { defaultSubtitleTarget } from '$lib/settings/forms';
	import { subtitleFormatOptions } from './profileTargetOptions';
	import {
		nextTargetLanguageId,
		targetLanguageChoices,
		targetLanguageDisplayLabel,
		targetLanguageKey,
		targetLanguageValue
	} from './profileTargetLanguages';
	import type { Language, MediaProfileForm, MediaProfileSubtitleTarget } from '$lib/settings/types';

	interface Props {
		form: MediaProfileForm;
		languages: Language[];
		onChange: (_form: MediaProfileForm) => void;
	}

	let { form, languages, onChange }: Props = $props();
	let targets = $derived(form.subtitleTargets ?? []);
	let selected = $derived(
		new Set(targets.map((target) => targetLanguageKey(target.languageId, languages)))
	);
	let nextLanguageId = $derived(nextTargetLanguageId(languages, selected));

	function patch(subtitleTargets: MediaProfileSubtitleTarget[]) {
		onChange({ ...form, subtitleTargets });
	}
	function add() {
		if (!nextLanguageId) return;
		patch([...targets, { ...defaultSubtitleTarget(), languageId: nextLanguageId }]);
	}
	function update(index: number, value: Partial<MediaProfileSubtitleTarget>) {
		patch(targets.map((target, row) => (row === index ? { ...target, ...value } : target)));
	}
	function remove(index: number) {
		patch(targets.filter((_, row) => row !== index));
	}
	function patchForm(value: Partial<MediaProfileForm>) {
		onChange({ ...form, ...value });
	}
</script>

<Tooltip.Provider
	><Card.Root>
		<Card.Header class="flex flex-row items-center justify-between gap-3">
			<Card.Title class="flex items-center gap-2">
				<CaptionsIcon aria-hidden="true" />
				<span>Subtitle targets</span>
			</Card.Title>
			<AddButton label="Add subtitle target" size="sm" disabled={!nextLanguageId} onclick={add} />
		</Card.Header>
		<Card.Content class="mt-2 grid gap-4">
			<div class="grid gap-3">
				<div class="grid gap-2 text-sm md:max-w-xs">
					<Label for="subtitle-mode">Mode</Label>
					<Choice
						id="subtitle-mode"
						options={[
							{ value: 'mixed', label: 'Mixed' },
							{ value: 'embedded', label: 'Embedded' },
							{ value: 'external', label: 'External' }
						]}
						value={form.subtitleMode ?? 'mixed'}
						onValueChange={(value: string) =>
							patchForm({
								subtitleMode: value as MediaProfileForm['subtitleMode']
							})}
					/>
				</div>
				<Label class="flex items-center gap-2 text-sm text-muted-foreground">
					<Checkbox
						checked={form.removeUnwantedSubtitles}
						onCheckedChange={(checked) => patchForm({ removeUnwantedSubtitles: checked === true })}
					/>
					Remove subtitle tracks that are not wanted
				</Label>
				<Label class="flex items-center gap-2 text-sm text-muted-foreground">
					<Checkbox
						checked={form.allowSubtitleReleaseFallback}
						onCheckedChange={(checked) =>
							patchForm({ allowSubtitleReleaseFallback: checked === true })}
					/>
					Allow searching subtitles in other releases
				</Label>
			</div>

			<Table.Root aria-label="Subtitle targets" class="min-w-128 table-fixed">
				<Table.Header>
					<Table.Row>
						<Table.Head class="w-60 text-left">Language</Table.Head>
						<Table.Head class="w-44 text-left">Format</Table.Head>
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
									label={`Subtitle language for ${languageLabel}`}
									options={targetLanguageChoices(languages, target.languageId, selected)}
									value={targetLanguageValue(target.languageId, languages)}
									onValueChange={(value) => update(index, { languageId: value })}
								/>
							</Table.Cell>
							<Table.Cell>
								<MultiSelect
									id={`subtitle-target-formats-${target.languageId}`}
									label={`Format for ${languageLabel}`}
									labelClass="sr-only"
									values={target.formats ?? []}
									options={subtitleFormatOptions}
									placeholder="Any format"
									onChange={(values) => update(index, { formats: values })}
								/>
							</Table.Cell>
							<Table.Cell class="text-right">
								<Input
									aria-label={`Subtitle score for ${languageLabel}`}
									class="ml-auto w-20 text-right"
									type="number"
									value={target.score}
									oninput={(event) => update(index, { score: event.currentTarget.valueAsNumber })}
								/>
							</Table.Cell>
							<Table.Cell class="pl-3 text-right">
								<IconButton
									icon={TrashIcon}
									label={`Remove subtitle target for ${languageLabel}`}
									variant="destructive"
									onclick={() => remove(index)}
								/>
							</Table.Cell>
						</Table.Row>
					{:else}
						<Table.Row>
							<Table.Cell colspan={4} class="py-6 text-center text-muted-foreground">
								No subtitle targets configured.
							</Table.Cell>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>
		</Card.Content>
	</Card.Root></Tooltip.Provider
>
