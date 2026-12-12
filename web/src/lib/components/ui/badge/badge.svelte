<script lang="ts" module>
	import { type VariantProps, tv } from 'tailwind-variants';

	export const badgeVariants = tv({
		base: 'h-5 gap-1 rounded-[3px] border border-transparent px-2 py-0.5 text-xs font-medium has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&>svg]:size-3! focus-visible:border-ring focus-visible:ring-ring aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive group/badge inline-flex w-fit shrink-0 items-center justify-center overflow-hidden whitespace-nowrap motion-safe:transition-colors focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:ring-offset-background [&>svg]:pointer-events-none',
		variants: {
			variant: {
				default: 'bg-primary text-primary-foreground [&:is(a)]:hover:bg-primary/80',
				secondary: 'bg-secondary text-secondary-foreground [&:is(a)]:hover:bg-secondary/80',
				muted:
					'gap-1.5 bg-muted text-muted-foreground [&:is(a)]:hover:bg-primary [&:is(a)]:hover:text-primary-foreground',
				info: 'bg-sky-950 text-info',
				success: 'bg-emerald-950 text-success',
				pending: 'bg-amber-950 text-warning',
				destructive: 'bg-red-950 text-danger',
				outline:
					'border-border text-foreground [&:is(a)]:hover:bg-muted [&:is(a)]:hover:text-muted-foreground',
				ghost: '[&:is(a)]:hover:bg-muted [&:is(a)]:hover:text-muted-foreground',
				link: 'text-link underline underline-offset-4 [&:is(a)]:hover:text-primary-hover'
			}
		},
		defaultVariants: {
			variant: 'default'
		}
	});

	export type BadgeVariant = VariantProps<typeof badgeVariants>['variant'];
</script>

<script lang="ts">
	import type { HTMLAnchorAttributes } from 'svelte/elements';
	import { cn, type WithElementRef } from '$lib/utils.js';

	let {
		ref = $bindable(null),
		href,
		class: className,
		variant = 'default',
		children,
		...restProps
	}: WithElementRef<HTMLAnchorAttributes> & {
		variant?: BadgeVariant;
	} = $props();
</script>

<svelte:element
	this={href ? 'a' : 'span'}
	bind:this={ref}
	data-slot="badge"
	data-variant={variant}
	{href}
	class={cn(badgeVariants({ variant }), href && 'min-h-6', className)}
	{...restProps}
>
	{@render children?.()}
</svelte:element>
