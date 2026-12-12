<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import { Switch } from '$lib/components/ui/switch';
	import { Label } from '$lib/components/ui/label';
	import IntegrationTestStatus from '$lib/components/settings/shared/IntegrationTestStatus.svelte';
	import Preview from '../../Preview.svelte';
	import Examples from '../../Examples.svelte';

	let success = $state(true);
	let testing = $state(false);
</script>

<Preview>
	<Badge variant="success">Available</Badge>
	<Badge variant="pending">Pending</Badge>
	<Badge variant="info">Queued</Badge>
	<Badge variant="destructive">Failed</Badge>
	<Badge variant="muted">Disabled</Badge>
</Preview>
<Examples title="Labels and links">
	<Badge>Movie</Badge>
	<Badge variant="secondary">Series</Badge>
	<Badge variant="outline">1080p</Badge>
	<Badge variant="ghost">Original</Badge>
	<Badge variant="link" href="#connection">Connection</Badge>
</Examples>
<div id="connection">
	<Examples title="Integration status">
		<IntegrationTestStatus
			enabled
			{testing}
			result={{
				success,
				latencyMs: 42,
				checkedAt: '2026-01-01',
				details: {},
				message: success ? 'Connected' : 'Connection refused'
			}}
		/>
		<Label><Switch bind:checked={testing} />Testing</Label>
		<Label><Switch bind:checked={success} />Successful result</Label>
	</Examples>
</div>
