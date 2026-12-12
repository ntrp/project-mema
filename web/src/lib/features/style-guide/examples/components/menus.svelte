<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import Eye from '@lucide/svelte/icons/eye';
	import EyeOff from '@lucide/svelte/icons/eye-off';
	import { Button } from '$lib/components/ui/button';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import Preview from '../../Preview.svelte';

	let hidden = $state(false);
	let action = $state('No action selected');
</script>

<Preview>
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button {...props} variant="outline">Actions <ChevronDown aria-hidden="true" /></Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content portalProps={{ disabled: true }} class="min-w-48">
			<DropdownMenu.Item onSelect={() => (action = 'Scan queued')}>Scan library</DropdownMenu.Item>
			<DropdownMenu.Item onSelect={() => (action = 'Metadata refreshed')}
				>Refresh metadata</DropdownMenu.Item
			>
			<DropdownMenu.Separator />
			<DropdownMenu.CheckboxItem bind:checked={hidden}>Hide watched</DropdownMenu.CheckboxItem>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
	<IconButton
		icon={hidden ? Eye : EyeOff}
		label={hidden ? 'Show watched' : 'Hide watched'}
		onclick={() => (hidden = !hidden)}
	/>
	{#snippet controls()}
		<span role="status" class="text-sm"
			>{action} · {hidden ? 'Watched titles hidden' : 'All titles visible'}</span
		>
	{/snippet}
</Preview>

<p class="mt-5 text-sm text-muted-foreground">
	Focus or hover over the icon for its tooltip. Use the arrow keys to navigate an open menu.
</p>
