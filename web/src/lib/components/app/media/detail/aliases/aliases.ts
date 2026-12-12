import type { components } from '$lib/api/generated/schema';

export type Alias = components['schemas']['MediaItemAlias'];
export type AliasInput = components['schemas']['MediaAliasInput'];
export type AliasChange =
	| { action: 'create'; body: AliasInput }
	| { action: 'edit'; id: string; body: AliasInput }
	| { action: 'toggle'; id: string; enabled: boolean }
	| { action: 'delete'; id: string };

export const kindLabels = {
	canonical: 'Canonical',
	romaji: 'Romaji',
	english: 'English',
	native: 'Native',
	synonym: 'Synonym',
	release_title: 'Release title'
} satisfies Record<Alias['kind'], string>;

export const kindOptions = Object.entries(kindLabels).map(([value, label]) => ({ value, label }));

export function aliasProblem(input: AliasInput) {
	if (!/[\p{L}\p{N}]/u.test(input.alias.normalize('NFKC')))
		return 'Enter an alias with at least one letter or number.';
	if (Array.from(input.alias).length > 512) return 'Use at most 512 characters for the alias.';
	if (input.language && Array.from(input.language).length > 64)
		return 'Use at most 64 characters for the language.';
	return '';
}
