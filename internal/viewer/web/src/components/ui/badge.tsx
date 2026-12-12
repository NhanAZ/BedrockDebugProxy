import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const badgeVariants = cva(
  "inline-flex items-center justify-center rounded-md border px-2 py-0.5 text-[11px] font-medium w-fit whitespace-nowrap shrink-0 [&>svg]:size-3 gap-1 [&>svg]:pointer-events-none transition-colors",
  {
    variants: {
      variant: {
        default: "border-transparent bg-primary text-primary-foreground",
        secondary: "border-transparent bg-secondary text-secondary-foreground",
        destructive:
          "border-destructive/30 bg-destructive/15 text-red-700 dark:text-red-300",
        outline: "border-border text-foreground bg-transparent",
        amber:
          "border-amber-500/30 bg-amber-500/15 text-amber-800 dark:text-amber-300",
        emerald:
          "border-emerald-500/30 bg-emerald-500/15 text-emerald-800 dark:text-emerald-300",
        sky: "border-sky-500/30 bg-sky-500/15 text-sky-800 dark:text-sky-300",
        violet:
          "border-violet-500/30 bg-violet-500/15 text-violet-800 dark:text-violet-300",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  },
);

export function Badge({
  className,
  variant,
  ...props
}: React.ComponentProps<"span"> & VariantProps<typeof badgeVariants>) {
  return (
    <span
      data-slot="badge"
      className={cn(badgeVariants({ variant }), className)}
      {...props}
    />
  );
}

export { badgeVariants };
