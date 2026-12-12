<script lang="ts">
	import SecretInput from '$lib/components/settings/shared/SecretInput.svelte';
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Card } from '$lib/components/ui/card';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';

	interface Props {
		username: string;
		password: string;
		onLogin: (_event: SubmitEvent) => void | Promise<void>;
		bootstrap?: boolean;
		busy?: boolean;
	}

	let {
		username = $bindable(),
		password = $bindable(),
		onLogin,
		bootstrap = false,
		busy = false
	}: Props = $props();
</script>

<Card class="w-full max-w-[420px] p-5" aria-labelledby="login-title">
	<SectionHeading
		titleId="login-title"
		title={bootstrap ? 'Admin user' : 'Admin login'}
		class="mb-0"
	/>
	{#if bootstrap}<p class="mb-4 text-sm text-muted-foreground">
			Create the first administrator to continue setup.
		</p>{/if}
	<form class="grid gap-4" onsubmit={onLogin}>
		<div class="grid gap-2">
			<Label for="login-username">Username</Label>
			<Input id="login-username" bind:value={username} autocomplete="username" required />
		</div>
		<div class="grid gap-2">
			<Label for="login-password">Password</Label>
			<SecretInput
				id="login-password"
				bind:value={password}
				autocomplete={bootstrap ? 'new-password' : 'current-password'}
				required
			/>
		</div>
		<Button type="submit" disabled={busy} aria-busy={busy}
			>{bootstrap ? 'Create admin' : 'Log in'}</Button
		>
	</form>
</Card>
