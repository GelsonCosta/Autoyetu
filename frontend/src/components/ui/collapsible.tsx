"use client";

import { Collapsible as CollapsiblePrimitive } from "@base-ui/react/collapsible";
import { cn } from "@/lib/utils";

function Collapsible({ ...props }: CollapsiblePrimitive.Root.Props) {
  return <CollapsiblePrimitive.Root data-slot="collapsible" {...props} />;
}

function CollapsibleTrigger({ className, ...props }: CollapsiblePrimitive.Trigger.Props) {
  return (
    <CollapsiblePrimitive.Trigger
      data-slot="collapsible-trigger"
      className={cn("group/collapsible-trigger transition-all outline-none", className)}
      {...props}
    />
  );
}

function CollapsibleContent({ className, children, ...props }: CollapsiblePrimitive.Panel.Props) {
  return (
    <CollapsiblePrimitive.Panel
      data-slot="collapsible-content"
      className="grid text-sm transition-[grid-template-rows,opacity] duration-200 ease-out data-open:grid-rows-[1fr] data-open:opacity-100 data-closed:grid-rows-[0fr] data-closed:opacity-0 data-ending-style:grid-rows-[0fr] data-starting-style:grid-rows-[0fr]"
      {...props}
    >
      <div className={cn("overflow-hidden min-h-0 w-full", className)}>
        {children}
      </div>
    </CollapsiblePrimitive.Panel>
  );
}

export { Collapsible, CollapsibleTrigger, CollapsibleContent };
