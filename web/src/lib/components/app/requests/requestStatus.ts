import type { MediaRequest } from '$lib/settings/types';
export function requestStatusVariant(status: MediaRequest['status']) {
	return status === 'approved' ? 'success' : 'pending';
}
