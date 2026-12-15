import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

const SHORTCUTS = [
  { keys: ["Ctrl", "F"], description: "Focus search (Command+F on Mac)" },
  { keys: ["↑", "↓"], description: "Step to previous or next event row" },
  { keys: ["Home", "End"], description: "Jump to the first or last row on this page" },
  { keys: ["Space"], description: "Select the focused row" },
  { keys: ["Enter"], description: "Open the focused row in the inspector" },
  { keys: ["[", "]"], description: "Previous or next event page" },
  { keys: ["1", "2", "3"], description: "Switch inspector tab (Decoded / Raw JSON / Blob Bytes)" },
  { keys: ["Esc"], description: "Return from the inspector, clear selection or cancel a page jump" },
];

export function ShortcutsDialog({
  open,
  onOpenChange,
  onCloseAutoFocus,
}: {
  open: boolean;
  onCloseAutoFocus: (event: Event) => void;
  onOpenChange: (open: boolean) => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent onCloseAutoFocus={onCloseAutoFocus}
        className="themed-scroll max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Keyboard Shortcuts</DialogTitle>
          <DialogDescription>
            Tab to a row to navigate events. Tab again to mark that event.
          </DialogDescription>
        </DialogHeader>
        <div className="divide-y rounded-md border bg-card/50">
          {SHORTCUTS.map((item) => (
            <div
              key={item.description}
              className="flex items-center justify-between gap-4 px-3 py-2 text-xs"
            >
              <span className="text-muted-foreground">{item.description}</span>
              <div className="flex items-center gap-1 shrink-0">
                {item.keys.map((key) => (
                  <kbd
                    key={key}
                    className="rounded border bg-muted px-1.5 py-0.5 font-mono text-[10px] text-foreground"
                  >
                    {key}
                  </kbd>
                ))}
              </div>
            </div>
          ))}
        </div>
      </DialogContent>
    </Dialog>
  );
}
