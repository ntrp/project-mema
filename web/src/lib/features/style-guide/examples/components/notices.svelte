<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import NoticeStack from '$lib/components/settings/shared/NoticeStack.svelte';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import Examples from '../../Examples.svelte';
	import Preview from '../../Preview.svelte';
	let result = $state('');
</script>

<Preview>
	<Button onclick={() => (result = 'saved')}>Show success</Button>
	<Button variant="destructive" onclick={() => (result = 'error')}>Show error</Button>
</Preview>

<p class="mt-5 text-sm text-muted-foreground">
	Select a notice to dismiss it. The five-second timer pauses while you hover or focus it.
</p>

<NoticeStack
	message={result === 'saved' ? 'Library settings saved' : ''}
	errorMessage={result === 'error' ? 'Could not save library settings' : ''}
	onDismiss={() => (result = '')}
/>

<Examples
	title="Inline feedback"
	description="Keep errors and next steps beside the affected content."
>
	<div class="grid w-full gap-3">
		<Notice tone="info">The library scan will run in the background.</Notice>
		<Notice tone="success">All 12 files were imported.</Notice>
		<Notice tone="warning">Three files still need a quality profile.</Notice>
		<Notice>Unable to read the folder. Check its permissions and try again.</Notice>
	</div>
</Examples>
