<script lang="ts">
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	const severityOptions = ['info', 'warning', 'error'] as const;
	type SeverityFilter = (typeof severityOptions)[number];

	interface Props {
		severityFilter: SeverityFilter;
		loading: boolean;
		clearing: boolean;
		eventsEmpty: boolean;
		onSeverityChange: (severity: SeverityFilter) => void;
		onClear: () => void;
	}

	let { severityFilter, loading, clearing, eventsEmpty, onSeverityChange, onClear }: Props =
		$props();

	function severityLabel(severity: SeverityFilter) {
		return severity[0].toUpperCase() + severity.slice(1);
	}

	const severitySelectOptions = severityOptions.map((severity) => ({
		value: severity,
		label: severityLabel(severity)
	}));
</script>

<div class="flex flex-wrap items-center justify-end gap-3">
	<Choice
		label="Event severity"
		value={severityFilter}
		options={severitySelectOptions}
		size="sm"
		onValueChange={(value) => onSeverityChange(value as SeverityFilter)}
	/>
	<IconButton
		icon={TrashIcon}
		variant="destructive"
		label={clearing ? 'Clearing events' : 'Clear all events'}
		disabled={loading || clearing || eventsEmpty}
		onclick={onClear}
	/>
</div>
