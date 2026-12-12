<script lang="ts">
	import BellIcon from '@lucide/svelte/icons/bell';
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { subscribeToAppEvent } from '$lib/app/realtime/appEventSource';
	import { createEventNotificationsResource } from '$lib/features/settings/resources/eventNotifications.svelte';
	import { formatCompactDateTime } from '$lib/settings/dateFormat';
	import type { SystemEvent } from '$lib/settings/types';

	import { Badge } from '$lib/components/ui/badge';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import { Button } from '$lib/components/ui/button';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';

	const maxEvents = 20;

	let open = $state(false);
	const resource = createEventNotificationsResource(() => open);
	const events = $derived(
		(resource.query.data?.events ?? []).filter(
			(event) => event.severity === 'warning' || event.severity === 'error'
		)
	);
	const loaded = $derived(!resource.query.isPending && !resource.query.isFetching);

	const visibleEvents = $derived(events.slice(0, maxEvents));
	const errorTotal = $derived(events.filter((event) => event.severity === 'error').length);

	onMount(() => {
		const unsubscribeCreated = subscribeToAppEvent<SystemEvent>(
			'system.event.created',
			({ data: nextEvent }) => {
				if (!nextEvent || (nextEvent.severity !== 'warning' && nextEvent.severity !== 'error')) {
					return;
				}
				resource.created(nextEvent);
			}
		);
		const unsubscribeDeleted = subscribeToAppEvent<{ id: string }>(
			'system.event.deleted',
			({ data: deleted }) => {
				if (deleted?.id) {
					resource.deleted(deleted.id);
				}
			}
		);
		const unsubscribeCleared = subscribeToAppEvent('system.events.cleared', () => {
			resource.cleared();
		});
		return () => {
			unsubscribeCreated();
			unsubscribeDeleted();
			unsubscribeCleared();
		};
	});

	function handleOpenChange(nextOpen: boolean) {
		if (nextOpen) void resource.query.refetch();
	}
</script>

<DropdownMenu.Root bind:open onOpenChange={handleOpenChange}>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				type="button"
				variant="outline"
				size="icon"
				class="relative"
				aria-label={errorTotal
					? 'Warning and error events, ' + errorTotal + (errorTotal === 1 ? ' error' : ' errors')
					: 'Warning and error events'}
				{...props}
			>
				<BellIcon aria-hidden="true" />
				{#if errorTotal > 0}
					<Badge
						aria-hidden="true"
						variant="destructive"
						class="absolute -top-1 -right-1 min-w-5 rounded-full border-background px-1"
					>
						{errorTotal}
					</Badge>
				{/if}
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content
		align="end"
		class="grid max-h-[min(460px,calc(100vh-72px))] w-[min(380px,calc(100vw-28px))] gap-1 overflow-auto"
	>
		{#if open}
			{#if visibleEvents.length > 0}
				{#each visibleEvents as event (event.id)}
					<DropdownMenu.Item
						class="grid min-w-0 grid-cols-[auto_1fr] items-start gap-2 p-2"
						onSelect={() => (open = false)}
					>
						{#snippet child({ props })}
							<a {...props} href={resolve('/system/events')}>
								<Badge variant={event.severity === 'error' ? 'destructive' : 'pending'}>
									{event.severity === 'error' ? 'Error' : 'Warning'}
								</Badge>
								<span class="grid min-w-0 gap-1">
									<strong class="font-medium wrap-anywhere">{event.message}</strong>
									<span class="text-xs text-muted-foreground"
										>{event.category} · {formatCompactDateTime(event.createdAt)}</span
									>
								</span>
							</a>
						{/snippet}
					</DropdownMenu.Item>
				{/each}
			{:else}
				<DropdownMenu.Item disabled>
					{#if loaded}
						No warning or error events.
					{:else}
						<InlineSpinner label="Loading events" />
					{/if}
				</DropdownMenu.Item>
			{/if}
		{/if}
	</DropdownMenu.Content>
</DropdownMenu.Root>
