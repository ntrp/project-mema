<script lang="ts">
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import { Button } from '$lib/components/ui/button';
	import { getAppShellContext } from '$lib/features/app/appShellContext';
	import type { UserProfile } from '$lib/settings/types';
	import ProfileForm from './ProfileForm.svelte';

	interface Props {
		profile?: UserProfile;
		loading: boolean;
		saving: boolean;
		errorMessage: string;
		onRetry: () => void | Promise<void>;
		onSave: (_value: { displayName: string; pictureUrl: string }) => void | Promise<void>;
	}

	let { profile, loading, saving, errorMessage, onRetry, onSave }: Props = $props();
	const tour = getAppShellContext()?.tour;
</script>

<div class="mx-auto grid w-full max-w-3xl gap-4">
	<PageHeading eyebrow="Account" title="Profile" titleId="profile-title">
		{#snippet actions()}
			{#if tour}
				<Button variant="outline" disabled={tour.busy} onclick={() => tour.update(1)}>
					Restart tour
				</Button>
			{/if}
		{/snippet}
	</PageHeading>

	{#if tour?.error && !tour.current}
		<p role="alert" class="text-sm text-destructive">{tour.error}</p>
	{/if}

	{#if errorMessage}
		<Notice>
			<p class="m-0 text-sm font-bold">{errorMessage}</p>
			<Button type="button" variant="outline" class="mt-3" onclick={() => void onRetry()}>
				Retry
			</Button>
		</Notice>
	{/if}

	{#if loading}
		<InlineSpinner label="Loading profile" />
	{:else if profile}
		{#key `${profile.id}:${profile.updatedAt}`}
			<ProfileForm {profile} {saving} {onSave} />
		{/key}
	{/if}
</div>
