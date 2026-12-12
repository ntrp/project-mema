<script lang="ts">
	import { Card } from '$lib/components/ui/card';
	import { Button } from '$lib/components/ui/button';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import SecretInput from '$lib/components/settings/shared/SecretInput.svelte';
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import IntegrationTestStatus from '../shared/IntegrationTestStatus.svelte';
	import { metadataProviderFormFromProvider } from '$lib/settings/providerIntegrationForms';
	import type { MetadataProviderDefinition } from './metadataProviderDefinitions';
	import type {
		IntegrationTestResponse,
		MetadataProvider,
		MetadataProviderForm
	} from '$lib/settings/types';

	interface Props {
		definition: MetadataProviderDefinition;
		provider?: MetadataProvider;
		onSave: (_form: MetadataProviderForm) => void | Promise<void>;
		onTest: (_id: string) => void | Promise<void>;
		testingId?: string;
		savingId?: string;
		testResult?: IntegrationTestResponse;
		actionsDisabled?: boolean;
	}

	let {
		definition,
		provider,
		onSave,
		onTest,
		testingId,
		savingId,
		testResult,
		actionsDisabled = false
	}: Props = $props();
	let form = $derived(
		provider ? metadataProviderFormFromProvider(provider) : defaultForm(definition)
	);
	let saving = $derived(savingId === (form.id ?? form.type));
	function defaultForm(value: MetadataProviderDefinition): MetadataProviderForm {
		const form: MetadataProviderForm = {
			name: value.name,
			type: value.type,
			baseUrl: value.baseUrl,
			enabled: value.type === 'tmdb',
			fallbackEnabled: false,
			priority: value.priority
		};
		return value.fields === 'anilist' ? form : { ...form, apiKey: '', pin: '', accessToken: '' };
	}

	function save(event: SubmitEvent) {
		event.preventDefault();
		void onSave(form);
	}

	function updateText(field: 'baseUrl' | 'apiKey' | 'pin' | 'accessToken', value: string) {
		form = { ...form, [field]: value };
	}

	function updateEnabled(value: boolean) {
		form = { ...form, enabled: value };
	}
	function updateFallback(value: boolean) {
		form = { ...form, fallbackEnabled: value };
	}
	function updatePriority(value: number) {
		form = { ...form, priority: Number.isFinite(value) ? value : 0 };
	}
</script>

<Card class="min-w-0 p-5" aria-labelledby={`${definition.type}-metadata-title`}>
	<form class="grid gap-3.5" onsubmit={save}>
		<SectionHeading
			title={definition.name}
			titleId={`${definition.type}-metadata-title`}
			kicker="Metadata provider"
		>
			{#snippet actions()}
				<div class="grid gap-1">
					<div class="flex items-center gap-2">
						<Checkbox
							id={`${definition.type}-metadata-enabled`}
							checked={form.enabled}
							onCheckedChange={(checked) => updateEnabled(checked === true)}
						/>
						<Label for={`${definition.type}-metadata-enabled`}>Enabled</Label>
					</div>
					<IntegrationTestStatus
						result={testResult}
						testing={form.id ? testingId === form.id : false}
					/>
				</div>
			{/snippet}
		</SectionHeading>

		<div class="mb-4 grid gap-4 md:grid-cols-2">
			{#if definition.type === 'tmdb'}
				<div class="flex min-h-9 items-center gap-2 self-end">
					<Checkbox
						id="tmdb-metadata-fallback"
						checked={form.fallbackEnabled}
						onCheckedChange={(checked) => updateFallback(checked === true)}
					/>
					<Label for="tmdb-metadata-fallback">Fill missing metadata</Label>
				</div>
			{/if}
			<Label class="grid gap-1.5 md:col-span-2">
				<span>Base URL</span>
				<Input
					value={form.baseUrl}
					required
					maxlength={2000}
					oninput={(event) => updateText('baseUrl', event.currentTarget.value)}
				/>
			</Label>
			{#if definition.fields === 'anilist'}
				<p class="text-sm text-muted-foreground md:col-span-2">
					No credentials required. AniList uses its public GraphQL API.
				</p>
			{:else if definition.fields === 'anidb'}
				<Label class="grid gap-1.5">
					<span>Registered client name</span>
					<Input
						value={form.apiKey}
						required
						pattern="[a-z0-9]+"
						oninput={(event) => updateText('apiKey', event.currentTarget.value)}
					/>
				</Label>
				<Label class="grid gap-1.5">
					<span>Client version</span>
					<Input
						value={form.pin}
						required
						min="1"
						type="number"
						oninput={(event) => updateText('pin', event.currentTarget.value)}
					/>
				</Label>
			{:else}
				<SecretInput
					label="API key"
					value={form.apiKey}
					autocomplete="off"
					onValueChange={(value) => updateText('apiKey', value)}
				/>
				{#if definition.fields === 'tvdb'}
					<SecretInput
						label="PIN"
						value={form.pin}
						autocomplete="off"
						onValueChange={(value) => updateText('pin', value)}
					/>
				{/if}
				<SecretInput
					label="Access token"
					value={form.accessToken}
					autocomplete="off"
					onValueChange={(value) => updateText('accessToken', value)}
				/>
			{/if}
			<Label class="grid gap-1.5">
				<span>Priority</span>
				<Input
					value={form.priority}
					min="0"
					max="1000"
					type="number"
					oninput={(event) => updatePriority(event.currentTarget.valueAsNumber)}
				/>
			</Label>
		</div>

		<div class="flex flex-wrap justify-end gap-2.5">
			<Button type="submit" disabled={saving || actionsDisabled}>
				{saving ? 'Saving' : 'Save'}
			</Button>
			<Button
				type="button"
				variant="outline"
				disabled={!form.id || testingId === form.id || actionsDisabled}
				onclick={() => form.id && onTest(form.id)}
			>
				{testingId === form.id ? 'Testing' : 'Test'}
			</Button>
		</div>
	</form>
</Card>
