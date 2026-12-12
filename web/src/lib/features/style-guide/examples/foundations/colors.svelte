<script lang="ts">
	import NoticeStack from '$lib/components/settings/shared/NoticeStack.svelte';
	import { onMount } from 'svelte';
	import { Button } from '$lib/components/ui/button';
	import Copy from '@lucide/svelte/icons/copy';
	import Check from '@lucide/svelte/icons/check';

	const palettes = [
		{ name: 'Surfaces', colors: ['background', 'card', 'popover', 'sidebar', 'muted', 'accent'] },
		{
			name: 'Text & boundaries',
			colors: ['foreground', 'muted-foreground', 'accent-foreground', 'border', 'input', 'ring']
		},
		{
			name: 'Actions',
			colors: [
				'primary',
				'primary-foreground',
				'secondary',
				'secondary-foreground',
				'destructive',
				'destructive-foreground'
			]
		},
		{
			name: 'Feedback & links',
			colors: ['success', 'info', 'warning', 'danger', 'link', 'primary-hover']
		},
		{ name: 'Charts', colors: ['chart-1', 'chart-2', 'chart-3', 'chart-4', 'chart-5'] }
	];
	let values = $state<Record<string, string>>({});
	let copied = $state('');
	let message = $state('');

	onMount(() => {
		const theme = window.getComputedStyle(document.documentElement);
		for (const { colors } of palettes) {
			for (const color of colors) values[color] = theme.getPropertyValue('--' + color).trim();
		}
	});

	async function copy(color: string) {
		const token = `var(--${color})`;
		try {
			await window.navigator.clipboard.writeText(token);
			copied = color;
			message = 'Copied ' + token;
		} catch {
			copied = '';
			message = 'Copy manually — ' + token;
		}
	}
</script>

<div class="grid gap-8">
	{#each palettes as palette (palette.name)}
		<section>
			<h2 class="mb-4 text-xl font-semibold">{palette.name}</h2>
			<div class="grid grid-cols-[repeat(auto-fit,minmax(min(100%,14rem),1fr))] gap-3">
				{#each palette.colors as color (color)}
					<Button
						variant="outline"
						onclick={() => copy(color)}
						class="grid h-auto grid-cols-[1fr_auto] justify-start gap-x-1 gap-y-2 bg-card p-3 text-left font-mono text-xs whitespace-normal wrap-anywhere"
					>
						<span
							class="col-span-full h-16 rounded border border-foreground/10"
							style:background-color={`var(--${color})`}
						></span>
						<span><span class="sr-only">Copy </span>--{color}</span>
						{#if copied === color}
							<Check aria-hidden="true" class="text-success" />
						{:else}
							<Copy aria-hidden="true" class="text-muted-foreground" />
						{/if}
						<span class="text-muted-foreground">{values[color]}</span>
					</Button>
				{/each}
			</div>
		</section>
	{/each}
</div>
<NoticeStack
	{message}
	errorMessage=""
	onDismiss={() => {
		message = '';
	}}
/>
