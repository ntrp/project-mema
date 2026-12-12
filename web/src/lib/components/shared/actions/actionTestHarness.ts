import { mount, unmount, type Component } from 'svelte';
import { onTestFinished } from 'vitest';
import RenderWithTooltip from '$lib/components/rendered/RenderWithTooltip.svelte';

export function mountAction<Props extends object>(
	component: Component<Props>,
	componentProps: NoInfer<Props>,
	wrapper = RenderWithTooltip
) {
	return mountComponent(wrapper, {
		component: component as Component<Record<string, unknown>>,
		componentProps: componentProps as Record<string, unknown>
	});
}

export function mountComponent<Props extends object>(
	component: Component<Props>,
	props: NoInfer<Props>
) {
	const target = document.createElement('div');
	document.body.append(target);
	const instance = mount(component, { target, props });
	onTestFinished(async () => {
		await unmount(instance);
		target.remove();
	});
	return target;
}
