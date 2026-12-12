<script lang="ts">
	import PauseIcon from '@lucide/svelte/icons/pause';
	import { onMount } from 'svelte';
	import PlayIcon from '@lucide/svelte/icons/play';
	import SquareIcon from '@lucide/svelte/icons/square';
	import Volume2Icon from '@lucide/svelte/icons/volume-2';
	import VolumeXIcon from '@lucide/svelte/icons/volume-x';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import { Slider } from '$lib/components/ui/slider';
	import { Card } from '$lib/components/ui/card';
	import type { Renderer, RendererStatus, RendererTransportRequest } from './types';
	import {
		rendererStatus,
		rendererTransport,
		seekRenderer,
		setRendererMute,
		setRendererVolume
	} from './api';

	interface Props {
		renderer: Renderer;
	}

	let { renderer }: Props = $props();
	let status = $state.raw<RendererStatus>();
	let error = $state('');
	let busy = $state(false);
	let refreshing = false;

	async function refresh() {
		if (refreshing) return;
		refreshing = true;
		try {
			status = await rendererStatus(renderer.id);
			error = '';
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'Renderer is offline.';
		} finally {
			refreshing = false;
		}
	}

	onMount(() => {
		void refresh();
		const timer = globalThis.setInterval(() => void refresh(), 2000);
		return () => globalThis.clearInterval(timer);
	});

	async function command(run: () => Promise<void>) {
		busy = true;
		error = '';
		try {
			await run();
			await refresh();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : 'Renderer action failed.';
		} finally {
			busy = false;
		}
	}

	function transport(action: RendererTransportRequest['action']) {
		void command(() => rendererTransport(renderer.id, action));
	}

	let position = $derived(status?.positionSeconds ?? 0);
	let volume = $derived(status?.volume ?? 0);
	const duration = $derived(status?.durationSeconds ?? 0);

	async function commit(field: 'position' | 'volume', value: number) {
		await command(() =>
			field === 'position'
				? seekRenderer(renderer.id, value)
				: setRendererVolume(renderer.id, value)
		);
		position = status?.positionSeconds ?? 0;
		volume = status?.volume ?? 0;
	}
</script>

<Card class="gap-4 p-3" role="group" aria-label={`${renderer.name} remote`}>
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<p class="font-semibold">{renderer.name}</p>
			<p role="status" class="text-xs text-muted-foreground">
				{status?.transportState?.replaceAll('_', ' ') ?? 'Connecting…'}
			</p>
		</div>
		<div class="flex gap-1">
			{#each [{ action: 'play', label: 'Play', icon: PlayIcon, supported: renderer.supports.play }, { action: 'pause', label: 'Pause', icon: PauseIcon, supported: renderer.supports.pause }, { action: 'stop', label: 'Stop', icon: SquareIcon, supported: renderer.supports.stop }] as control (control.action)}
				<IconButton
					icon={control.icon}
					label={control.label}
					disabled={busy || !control.supported}
					tooltip={control.supported ? control.label : `${control.label} is not supported`}
					onclick={() => transport(control.action as RendererTransportRequest['action'])}
				/>
			{/each}
		</div>
	</div>

	<div class="grid gap-1">
		<span class="text-xs font-medium">Position {position}s / {duration}s</span>
		<Slider
			ariaLabel="Position in seconds"
			max={Math.max(duration, 1)}
			value={[position]}
			disabled={busy || !renderer.supports.seek || !duration}
			onValueChange={([next]) => (position = next)}
			onValueCommit={([next]) => void commit('position', next)}
		/>
		{#if !renderer.supports.seek}<span class="text-xs text-muted-foreground"
				>Seek is not supported</span
			>{/if}
	</div>

	<div class="flex items-end gap-2">
		<div class="grid grow gap-1">
			<span class="text-xs font-medium">Volume {volume}%</span>
			<Slider
				ariaLabel="Volume in percent"
				value={[volume]}
				disabled={busy || !renderer.supports.volume || !status}
				onValueChange={([next]) => (volume = next)}
				onValueCommit={([next]) => void commit('volume', next)}
			/>
			{#if !renderer.supports.volume}<span class="text-xs text-muted-foreground"
					>Volume is not supported</span
				>{/if}
		</div>
		<IconButton
			icon={status?.muted ? VolumeXIcon : Volume2Icon}
			label={status?.muted ? 'Unmute' : 'Mute'}
			disabled={busy || !renderer.supports.mute || !status}
			onclick={() => void command(() => setRendererMute(renderer.id, !status?.muted))}
		/>
	</div>

	{#if error}
		<Notice>{error} Try again after checking the device.</Notice>
	{/if}
</Card>
