<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import * as Card from '$lib/components/ui/card';
	import { Label } from '$lib/components/ui/label';
	import { Switch } from '$lib/components/ui/switch';
	import ProfileAvatarPreview from '$lib/components/profile/ProfileAvatarPreview.svelte';
	import AddButton from '$lib/components/shared/actions/AddButton.svelte';
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import Preview from '../../Preview.svelte';
	import Examples from '../../Examples.svelte';

	let enabled = $state(true);
	let hasFolder = $state(false);
</script>

<Preview>
	<Card.Root class="w-full max-w-sm gap-5">
		<Card.Header>
			<Card.Title>Library updates</Card.Title>
			<Card.Description>Get notified when a new title arrives.</Card.Description>
			<Card.Action
				><Badge variant={enabled ? 'success' : 'muted'}>{enabled ? 'On' : 'Off'}</Badge
				></Card.Action
			>
		</Card.Header>
		<Card.Content>
			<Label><Switch bind:checked={enabled} />Send notifications</Label>
		</Card.Content>
	</Card.Root>
</Preview>

<Examples title="Empty state">
	{#if hasFolder}
		<span role="status">Movies folder created</span>
		<Button variant="outline" onclick={() => (hasFolder = false)}>Clear example</Button>
	{:else}
		<EmptyState
			class="w-full items-start"
			title="No folders"
			description="Add a folder to start your library."
		>
			<AddButton label="Add folder" onclick={() => (hasFolder = true)} />
		</EmptyState>
	{/if}
</Examples>

<Examples
	title="Profile avatar"
	description="Use a name or username initial when there is no profile picture."
>
	<ProfileAvatarPreview name="Mina" username="mina" pictureUrl="" />Mina
</Examples>
