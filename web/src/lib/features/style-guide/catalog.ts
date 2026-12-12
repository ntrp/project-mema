import type { Component } from 'svelte';
import type { LucideIcon } from '@lucide/svelte';
import Palette from '@lucide/svelte/icons/palette';
import Type from '@lucide/svelte/icons/type';
import Ruler from '@lucide/svelte/icons/ruler';
import MousePointerClick from '@lucide/svelte/icons/mouse-pointer-click';
import TextCursorInput from '@lucide/svelte/icons/text-cursor-input';
import Sliders from '@lucide/svelte/icons/sliders-horizontal';
import Tag from '@lucide/svelte/icons/tag';
import Loader from '@lucide/svelte/icons/loader-circle';
import Panels from '@lucide/svelte/icons/panels-top-left';
import Menu from '@lucide/svelte/icons/list-filter';
import Bell from '@lucide/svelte/icons/bell';
import Layout from '@lucide/svelte/icons/layout-grid';
import Table from '@lucide/svelte/icons/table-2';
import Compass from '@lucide/svelte/icons/compass';
import Film from '@lucide/svelte/icons/film';
import PanelLeft from '@lucide/svelte/icons/panel-left';

const demos = import.meta.glob<Component>('./examples/*/*.svelte', {
	eager: true,
	import: 'default'
});
const sources = import.meta.glob<string>('./examples/*/*.svelte', {
	query: '?raw',
	import: 'default'
});

export const groups = ['Foundations', 'Components', 'Patterns'] as const;

function story(
	group: (typeof groups)[number],
	id: string,
	name: string,
	icon: LucideIcon,
	description: string,
	keywords: string
) {
	const file = `./examples/${group.toLowerCase()}/${id}.svelte`;
	return { group, id, name, icon, description, keywords, demo: demos[file], source: sources[file] };
}

export const catalog = [
	story(
		'Foundations',
		'colors',
		'Colors',
		Palette,
		'Use theme tokens for surfaces, text and interaction states. Select a swatch to copy its CSS variable.',
		'palette dark theme primary secondary border focus ring token contrast'
	),
	story(
		'Foundations',
		'typography',
		'Typography',
		Type,
		'Inter Variable carries the hierarchy from page titles to compact metadata.',
		'font type scale text heading pageheading sectionheading title body caption label'
	),
	story(
		'Foundations',
		'spacing',
		'Spacing & shape',
		Ruler,
		'Use smaller gaps within a control and larger gaps to separate related groups.',
		'radius corner padding gap space separator'
	),
	story(
		'Components',
		'buttons',
		'Buttons',
		MousePointerClick,
		'Use one primary action per group. Give each action a short, specific label.',
		'button addbutton iconbutton link action destructive tooltip disabled sizes'
	),
	story(
		'Components',
		'fields',
		'Text fields',
		TextCursorInput,
		'Keep labels visible and put hints and validation messages next to the relevant field.',
		'input password secretinput label textarea form error validation disabled'
	),
	story(
		'Components',
		'selection',
		'Selection controls',
		Sliders,
		'Use a switch for an immediate change, a checkbox for a choice and a select for a list of options.',
		'select choice multi multiselect filter checkbox switch slider range toggle'
	),
	story(
		'Components',
		'badges',
		'Badges',
		Tag,
		'Pair status colors with meaningful text so the state is clear without color.',
		'badge pill status tag integrationteststatus success error pending'
	),
	story(
		'Components',
		'progress',
		'Progress & loading',
		Loader,
		'Show progress when the total is known. Reserve space with a skeleton while content loads.',
		'progress skeleton inlinespinner livepulsedot loading download activityactions activityprogresscell'
	),
	story(
		'Components',
		'dialogs',
		'Dialogs & sheets',
		Panels,
		'Use a dialog for a decision or a short form. Keep filters in a sheet alongside the page.',
		'dialog modal confirmation confirmactionbutton settingsformmodal sheet drawer'
	),
	story(
		'Components',
		'menus',
		'Menus & tooltips',
		Menu,
		'Group secondary actions in a menu. Tooltips supplement the accessible names of icon buttons.',
		'dropdownmenu dropdown menu tooltip iconbutton shortcut'
	),
	story(
		'Components',
		'notices',
		'Notifications',
		Bell,
		'Give brief feedback after an action. Keep information that requires a response on the page.',
		'notice noticestack toast alert feedback success error'
	),
	story(
		'Patterns',
		'cards',
		'Cards & empty states',
		Layout,
		'Group related details on a card. When there is no content, offer a way to get started.',
		'card emptystate avatar profileavatarpreview separator'
	),
	story(
		'Patterns',
		'tables',
		'Tables',
		Table,
		'Align comparable values in columns. Include the row name in each action’s accessible label.',
		'table row action checkbox list data qualitysizefield qualitysizerow slider'
	),
	story(
		'Patterns',
		'discovery',
		'Discovery filters',
		Compass,
		'Try sorting titles and narrowing the results with filters. These choices only affect the demo.',
		'discovertoolbar discoverfilters sort filter sheet facetautocomplete movierangefilter moviesinglerangefilter movies series'
	),
	story(
		'Patterns',
		'media',
		'Media',
		Film,
		'Use poster cards for discovery and a bookmark to toggle monitoring. All changes here stay in the demo.',
		'mediapostercard postergrid resultcard posterplaceholder posterrowcontrols mediamonitorbookmark mediareleasedatevalue film movie series'
	),
	story(
		'Patterns',
		'navigation',
		'Navigation & search',
		PanelLeft,
		'Use the sidebar to move between sections and search to jump to a title. Try searching for “moon”.',
		'sidebar brand trigger menu appnavsearch scrolltopbutton search navigation keyboard'
	)
];

function searchable(value: string) {
	return value.toLowerCase().replace(/[-_\s]+/g, '');
}

export function matches(query: string) {
	const term = searchable(query);
	return catalog.filter(({ name, group, keywords }) =>
		searchable(`${group} ${name} ${keywords}`).includes(term)
	);
}
