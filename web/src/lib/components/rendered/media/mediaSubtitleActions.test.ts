import { describe, expect, it, vi } from 'vitest';

import MediaFileFulfillmentActions from '$lib/components/app/media/files/MediaFileFulfillmentActions.svelte';
import type { MediaFileDetailRow } from '$lib/components/app/media/files/mediaFileDetails';
import { renderWithTooltip } from '$lib/components/rendered/renderHelpers';

function renderActions(state: Partial<MediaFileDetailRow>) {
	const row: MediaFileDetailRow = {
		key: 'subtitle-1',
		trackNumber: '1',
		type: 'subtitle',
		language: 'English',
		description: 'PGS',
		...state
	};
	return renderWithTooltip(MediaFileFulfillmentActions, {
		row,
		canManage: true,
		onFulfillmentAction: vi.fn()
	}).body;
}

describe('subtitle fulfillment actions', () => {
	it('does not infer conversion from a partial bitmap subtitle', () => {
		const body = renderActions({
			visualState: 'partial',
			statusLabel: 'Manual review',
			details: ['PGS/SUP bitmap subtitles require OCR.']
		});
		expect(body).not.toContain('<button');
	});

	it.each(['Convert subtitle', 'Extract subtitle', 'Embed subtitle'])(
		'offers the available operation %s',
		(operationLabel) => {
			const body = renderActions({ visualState: 'pending_operation', operationLabel });
			expect(body).toContain(`aria-label="${operationLabel}"`);
		}
	);
});
