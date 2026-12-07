<script lang="ts">
	import MetadataProviderSettings from '$lib/components/settings/metadata/MetadataProviderSettings.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import { getAppShellContext } from '$lib/features/app/appShellContext';
	import type { MetadataProviderForm } from '$lib/settings/types';
	import SettingsRouteFrame from '../SettingsRouteFrame.svelte';

	let { setup = false }: { setup?: boolean } = $props();
	const app = getAppShellContext();
	// Don't let an in-flight test restore a result invalidated by a save.
	const setupActionPending = $derived(
		setup && !!(app.testingMetadataProviderId || app.savingMetadataProviderId)
	);

	function saveForSetup(form: MetadataProviderForm) {
		if (setupActionPending) return;
		if (form.id) delete app.metadataProviderTests[form.id];
		return app.saveMetadataProvider(form);
	}

	function testForSetup(id: string) {
		if (setupActionPending) return;
		delete app.metadataProviderTests[id];
		return app.testMetadataProvider(id);
	}
</script>

<SettingsRouteFrame {setup}>
	{#if !setup}
		<PageHeading eyebrow="Settings" title="Metadata" titleId="settings-title" />
	{/if}
	<div class="space-y-4">
		<MetadataProviderSettings
			metadataProviders={app.metadataProviders}
			onSave={setup ? saveForSetup : app.saveMetadataProvider}
			onTest={setup ? testForSetup : app.testMetadataProvider}
			actionsDisabled={setupActionPending}
			testingId={app.testingMetadataProviderId}
			savingId={app.savingMetadataProviderId}
			testResults={app.metadataProviderTests}
			singleColumn={setup}
		/>
	</div>
</SettingsRouteFrame>
