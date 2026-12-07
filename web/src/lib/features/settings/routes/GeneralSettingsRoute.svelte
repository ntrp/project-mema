<script lang="ts">
	import { resolve } from '$app/paths';
	import { Button } from '$lib/components/ui/button';
	import SystemGeneralSettings from '$lib/components/settings/system/SystemGeneralSettings.svelte';
	import SettingsRouteFrame from '../SettingsRouteFrame.svelte';
</script>

<SettingsRouteFrame>
	<SystemGeneralSettings />
	<div><Button href={resolve('/setup')} variant="outline">Setup wizard</Button></div>
</SettingsRouteFrame>
