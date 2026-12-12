<script lang="ts">
	import { Card } from '$lib/components/ui/card';
	import { Label } from '$lib/components/ui/label';
	import { Input } from '$lib/components/ui/input';
	import { Textarea } from '$lib/components/ui/textarea';
	import SecretInput from '$lib/components/settings/shared/SecretInput.svelte';
	import Preview from '../../Preview.svelte';
	import Examples from '../../Examples.svelte';

	let path = $state('movies');
	const invalid = $derived(!path.startsWith('/'));
</script>

<Preview>
	<Card class="grid w-full max-w-md gap-5 p-5">
		<div class="grid gap-2">
			<Label for="folder">Library name</Label>
			<Input id="folder" placeholder="Movies" />
		</div>
		<div class="grid gap-2">
			<Label for="key">API key</Label>
			<SecretInput id="key" value="sample-key" autocomplete="off" />
		</div>
		<div class="grid gap-2">
			<Label for="notes">Notes</Label>
			<Textarea id="notes" placeholder="Describe this folder" />
		</div>
	</Card>
</Preview>

<Examples title="Field states">
	<div class="grid min-w-40 flex-1 gap-2">
		<Label for="path">Folder path</Label>
		<Input id="path" bind:value={path} aria-invalid={invalid} aria-describedby="hint" />
		<p
			id="hint"
			aria-live="polite"
			class={['text-sm', invalid ? 'text-danger' : 'text-muted-foreground']}
		>
			{invalid ? 'Start the path with a slash (/).' : 'Valid absolute path.'}
		</p>
	</div>
	<div class="grid min-w-40 flex-1 gap-2">
		<Label for="owner">Owner</Label>
		<Input id="owner" disabled value="mema" />
		<p class="text-sm text-muted-foreground">Managed by the server.</p>
	</div>
</Examples>
