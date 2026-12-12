<script lang="ts">
	import { Card } from '$lib/components/ui/card';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import { Label } from '$lib/components/ui/label';
	import { Input } from '$lib/components/ui/input';
	import { Separator } from '$lib/components/ui/separator';
	import Examples from '../../Examples.svelte';

	let sample = $state('Recently added');
	const text = $derived(sample.trim() || 'Recently added');
</script>

<Card class="grid gap-6 p-6 wrap-anywhere">
	<div class="grid max-w-lg gap-2">
		<Label for="sample">Sample text</Label>
		<Input id="sample" bind:value={sample} maxlength={48} />
	</div>
	<Separator />
	<div>
		<p class="mb-4 font-mono text-xs text-muted-foreground">Page heading · 30–36 / 600</p>
		<PageHeading
			class="mb-0"
			eyebrow="Library"
			title={text}
			description="Browse the latest movies and series."
		/>
	</div>
	<Separator />
	<div>
		<p class="mb-4 font-mono text-xs text-muted-foreground">Section heading · 24–30 / 600</p>
		<SectionHeading class="mb-0" title={text} />
	</div>
</Card>

<Examples title="Body and metadata">
	<div class="grid w-full gap-5 wrap-anywhere">
		<p class="text-base">{text} · Body</p>
		<p class="text-sm font-medium">{text} · Label</p>
		<p class="text-xs text-muted-foreground">{text} · Metadata</p>
		<p class="text-xs font-extrabold text-muted-foreground uppercase">{text} · Eyebrow</p>
	</div>
</Examples>
