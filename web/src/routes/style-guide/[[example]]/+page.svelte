<script lang="ts">
	import { page } from '$app/state';
	import StyleGuide from '$lib/features/style-guide/StyleGuide.svelte';
</script>

<StyleGuide example={page.params.example} />
