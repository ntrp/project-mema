<script lang="ts">
	import ArchiveIcon from '@lucide/svelte/icons/archive';
	import KeyRoundIcon from '@lucide/svelte/icons/key-round';
	import * as Card from '$lib/components/ui/card';
	import CreateBackup from './CreateBackup.svelte';
	import RestoreBackup from './RestoreBackup.svelte';
</script>

<div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)]">
	<CreateBackup />
	<div class="grid gap-5">
		<Card.Root>
			<Card.Header>
				<h2 class="flex items-center gap-2 text-lg font-semibold">
					<ArchiveIcon class="size-5 text-muted-foreground" aria-hidden="true" />
					Recover an installation
				</h2>
				<Card.Description>
					Preview a backup here. To restore, create a temporary admin on a fresh installation, then
					choose Restore backup on the Library step before changing any settings.
				</Card.Description>
			</Card.Header>
			<Card.Content>
				<RestoreBackup />
			</Card.Content>
		</Card.Root>
		<div class="flex gap-3 px-1 text-sm text-muted-foreground">
			<KeyRoundIcon class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
			<p>
				Provider credentials and user password hashes are encrypted with your passphrase. Store it
				separately from the file. Mema cannot recover a lost passphrase.
			</p>
		</div>
	</div>
</div>
