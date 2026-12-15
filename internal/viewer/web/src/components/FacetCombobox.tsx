import * as React from "react";
import { Check, ChevronsUpDown } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { cn } from "@/lib/utils";

interface FacetComboboxProps {
  id: string;
  label: string;
  allLabel: string;
  value: string;
  options: string[];
  onChange: (value: string) => void;
  className?: string;
}

export function FacetCombobox({
  id,
  label,
  allLabel,
  value,
  options,
  onChange,
  className,
}: FacetComboboxProps) {
  const [open, setOpen] = React.useState(false);
  const listRef = React.useRef<HTMLDivElement | null>(null);
  const savedScrollTop = React.useRef(0);

  // Preserve open menu scroll position when live session polls update option lists.
  React.useLayoutEffect(() => {
    if (open && listRef.current) {
      listRef.current.scrollTop = savedScrollTop.current;
    }
  }, [open, options]);

  const activeLabel = value || allLabel;

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          id={id}
          variant="outline"
          role="combobox"
          aria-expanded={open}
          aria-label={label}
          className={cn(
            "h-8 justify-between gap-1.5 px-2.5 font-normal text-xs min-w-0",
            value ? "border-ring/60 bg-accent/40 text-foreground" : "text-muted-foreground",
            className,
          )}
        >
          <span className="flex items-center gap-1.5 min-w-0">
            {value && <span className="text-[11px] text-muted-foreground shrink-0">{label}</span>}
            <span className="truncate font-mono text-[11px] text-foreground">{activeLabel}</span>
          </span>
          <ChevronsUpDown className="size-3 opacity-50 shrink-0" />
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-[min(360px,calc(100vw-24px))]" align="start">
        <Command>
          <CommandInput placeholder={`Filter ${label.toLowerCase()}...`} />
          <CommandList
            ref={listRef}
            onScroll={(e) => {
              savedScrollTop.current = e.currentTarget.scrollTop;
            }}
          >
            <CommandEmpty>No matching {label.toLowerCase()}.</CommandEmpty>
            <CommandGroup>
              <CommandItem
                value="__all__"
                onSelect={() => {
                  onChange("");
                  setOpen(false);
                }}
              >
                <Check className={cn("size-3.5 shrink-0", value === "" ? "opacity-100" : "opacity-0")} />
                <span className="text-muted-foreground">{allLabel}</span>
                <span className="ml-auto font-mono text-[10px] text-muted-foreground tabular-nums">
                  {options.length}
                </span>
              </CommandItem>
              {options.map((option) => (
                <CommandItem
                  key={option}
                  value={option}
                  onSelect={() => {
                    onChange(option === value ? "" : option);
                    setOpen(false);
                  }}
                >
                  <Check
                    className={cn("size-3.5 shrink-0", value === option ? "opacity-100" : "opacity-0")}
                  />
                  <span className="truncate font-mono text-[11px]">{option}</span>
                </CommandItem>
              ))}
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  );
}
