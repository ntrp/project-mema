<script lang="ts">
	import * as Table from '$lib/components/ui/table';
	import type { DLNAStatus } from '$lib/settings/types';

	interface Props {
		status?: DLNAStatus;
	}

	let { status }: Props = $props();
</script>

<div class="grid gap-4">
	<div class="grid gap-2">
		<h3 class="m-0 text-sm font-semibold">Advertised URLs</h3>
		{#if status?.advertisedUrls?.length}
			<ul class="m-0 grid gap-1 pl-4 text-sm text-muted-foreground">
				{#each status.advertisedUrls as url (url)}
					<li class="break-all">{url}</li>
				{/each}
			</ul>
		{:else}
			<p class="m-0 text-sm text-muted-foreground">No advertised URLs</p>
		{/if}
	</div>

	<div class="grid gap-2">
		<h3 class="m-0 text-sm font-semibold">Recent clients</h3>
		<Table.Root
			containerClass="overflow-x-auto rounded-md border border-border"
			aria-label="Recent clients"
			class="min-w-[720px]"
		>
			<Table.Header class="bg-muted/50 text-xs text-muted-foreground uppercase">
				<Table.Row>
					<Table.Head class="px-3 py-2 font-medium">Client IP</Table.Head>
					<Table.Head class="px-3 py-2 font-medium">Profile</Table.Head>
					<Table.Head class="px-3 py-2 font-medium">Last SOAP</Table.Head>
					<Table.Head class="px-3 py-2 font-medium">Last seen</Table.Head>
					<Table.Head class="px-3 py-2 font-medium">Last error</Table.Head>
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#each status?.recentClients ?? [] as client (client.ip)}
					<Table.Row>
						<Table.Cell class="px-3 py-2 font-medium">{client.ip}</Table.Cell>
						<Table.Cell class="px-3 py-2 whitespace-normal">{client.profileId}</Table.Cell>
						<Table.Cell class="px-3 py-2 whitespace-normal"
							>{client.lastSoapAction || 'None'}</Table.Cell
						>
						<Table.Cell class="px-3 py-2 whitespace-normal"
							>{new Date(client.lastSeen).toLocaleString()}</Table.Cell
						>
						<Table.Cell class="px-3 py-2 whitespace-normal">{client.lastError ?? 'None'}</Table.Cell
						>
					</Table.Row>
				{:else}
					<Table.Row>
						<Table.Cell class="px-3 py-4 text-muted-foreground" colspan={5}
							>No recent clients</Table.Cell
						>
					</Table.Row>
				{/each}
			</Table.Body>
		</Table.Root>
	</div>

	<div class="grid gap-2">
		<h3 class="m-0 text-sm font-semibold">Active streams</h3>
		<p class="m-0 text-sm text-muted-foreground">
			{status?.activeStreams?.length ?? 0} streams, {status?.activeTranscodes?.length ?? 0} transcodes
		</p>
	</div>
</div>
