<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import type { IntegrationTestResponse } from '$lib/settings/types';

	interface Props {
		enabled?: boolean;
		result?: IntegrationTestResponse;
		testing?: boolean;
	}

	let { enabled, result, testing = false }: Props = $props();
</script>

<div class="grid min-w-30 gap-1" aria-live="polite">
	{#if enabled !== undefined}
		<Badge variant={enabled ? 'success' : 'muted'}>{enabled ? 'Enabled' : 'Disabled'}</Badge>
	{/if}
	{#if testing}
		<Badge variant="pending">Testing</Badge>
	{:else if result}
		<Badge variant={result.success ? 'success' : 'destructive'}>
			{result.success ? 'Test OK' : 'Test failed'}
		</Badge>
		<span class="max-w-55 text-xs text-muted-foreground"
			>{result.message} - {result.latencyMs} ms</span
		>
	{/if}
</div>
