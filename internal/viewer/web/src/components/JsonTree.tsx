import * as React from "react";
import { AlertTriangle, Check, ChevronRight, Copy, Search, X } from "lucide-react";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  buildBoundedJsonTree,
  formatCount,
  MAX_JSON_TREE_NODES,
  type JsonContainerNode,
  type JsonTreeNode,
} from "@/lib/logic";
import { cn } from "@/lib/utils";

interface JsonTreeProps {
  value: unknown;
}

function nodeMatchesFilter(node: JsonTreeNode, query: string): boolean {
  if (!query) return true;
  if (node.key.toLowerCase().includes(query)) return true;
  if (node.kind === "primitive") {
    return node.displayValue.toLowerCase().includes(query);
  }
  return node.children.some((child) => nodeMatchesFilter(child, query));
}

function collectExpandablePaths(node: JsonTreeNode, out: Set<string>) {
  if (node.kind !== "primitive") {
    out.add(node.path);
    for (const child of node.children) {
      collectExpandablePaths(child, out);
    }
  }
}

export function JsonTree({ value }: JsonTreeProps) {
  const [filterText, setFilterText] = React.useState("");
  const [expandedPaths, setExpandedPaths] = React.useState<Set<string>>(
    () => new Set(["event", "event.data"]),
  );

  const tree = React.useMemo(
    () => buildBoundedJsonTree("event", value, MAX_JSON_TREE_NODES),
    [value],
  );

  // Reset default open branches when switching to another event sequence.
  React.useEffect(() => {
    setExpandedPaths(new Set(["event", "event.data"]));
  }, [value]);

  const query = filterText.trim().toLowerCase();

  const handleExpandAll = () => {
    if (!tree.root) return;
    const all = new Set<string>();
    collectExpandablePaths(tree.root, all);
    setExpandedPaths(all);
  };

  const handleCollapseTop = () => {
    setExpandedPaths(new Set(["event"]));
  };

  const togglePath = (path: string) => {
    setExpandedPaths((prev) => {
      const next = new Set(prev);
      if (next.has(path)) next.delete(path);
      else next.add(path);
      return next;
    });
  };

  return (
    <div className="flex flex-col gap-2.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="relative flex-1 min-w-[160px]">
          <Search className="pointer-events-none absolute left-2 top-1/2 -translate-y-1/2 size-3 text-muted-foreground" />
          <Input
            type="search"
            value={filterText}
            onChange={(e) => setFilterText(e.target.value)}
            placeholder="Filter keys or values..."
            aria-label="Filter JSON tree"
            className="h-7 pl-7 pr-6 font-mono text-[11px]"
          />
          {filterText && (
            <button
              type="button"
              onClick={() => setFilterText("")}
              aria-label="Clear JSON filter"
              className="absolute right-1.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground cursor-pointer"
            >
              <X className="size-3" />
            </button>
          )}
        </div>

        <div className="flex items-center gap-1">
          <Badge variant="outline" className="font-mono text-[10px] tabular-nums">
            {formatCount(tree.nodeCount)} nodes
          </Badge>
          <Button variant="ghost" size="sm" onClick={handleExpandAll} className="h-7 px-2 text-[11px]">
            Expand
          </Button>
          <Button variant="ghost" size="sm" onClick={handleCollapseTop} className="h-7 px-2 text-[11px]">
            Collapse
          </Button>
        </div>
      </div>

      {tree.clipped && (
        <Alert variant="amber">
          <AlertTriangle className="size-4" />
          <AlertDescription>
            The decoded tree display stopped after {formatCount(MAX_JSON_TREE_NODES)} nodes. The
            canonical event remains complete.
          </AlertDescription>
        </Alert>
      )}

      <div className="rounded-md border bg-background/60 p-2.5 font-mono text-[12px] leading-relaxed">
        {tree.root ? (
          <TreeNodeView
            node={tree.root}
            depth={0}
            query={query}
            expandedPaths={expandedPaths}
            onToggle={togglePath}
          />
        ) : null}
      </div>
    </div>
  );
}

function TreeNodeView({
  node,
  depth,
  query,
  expandedPaths,
  onToggle,
}: {
  node: JsonTreeNode;
  depth: number;
  query: string;
  expandedPaths: Set<string>;
  onToggle: (path: string) => void;
}) {
  if (query && !nodeMatchesFilter(node, query)) {
    return null;
  }

  if (node.kind === "primitive") {
    return <PrimitiveRow node={node} depth={depth} />;
  }

  return (
    <ContainerRow
      node={node}
      depth={depth}
      query={query}
      expandedPaths={expandedPaths}
      onToggle={onToggle}
    />
  );
}

function ContainerRow({
  node,
  depth,
  query,
  expandedPaths,
  onToggle,
}: {
  node: JsonContainerNode;
  depth: number;
  query: string;
  expandedPaths: Set<string>;
  onToggle: (path: string) => void;
}) {
  const isOpen = query ? true : expandedPaths.has(node.path);
  const bracketSummary =
    node.kind === "array" ? `[${node.totalChildren}]` : `{${node.totalChildren}}`;

  return (
    <div style={{ paddingLeft: depth === 0 ? 0 : 14 }}>
      <button
        type="button"
        onClick={() => onToggle(node.path)}
        aria-expanded={isOpen}
        className="group flex w-full items-center gap-1 rounded-xs px-1 py-0.5 text-left hover:bg-accent/60 cursor-pointer"
      >
        <ChevronRight
          className={cn(
            "size-3.5 shrink-0 text-muted-foreground transition-transform",
            isOpen && "rotate-90",
          )}
        />
        <span className="text-sky-600 dark:text-sky-400">{node.key}</span>
        <span className="text-muted-foreground">{bracketSummary}</span>
      </button>

      {isOpen && (
        <div className="border-l border-border/60 ml-2.5 pl-1">
          {node.children.map((child) => (
            <TreeNodeView
              key={child.path}
              node={child}
              depth={depth + 1}
              query={query}
              expandedPaths={expandedPaths}
              onToggle={onToggle}
            />
          ))}
          {node.children.length < node.totalChildren && (
            <div className="pl-4 py-0.5 text-[11px] text-muted-foreground italic">
              ... {node.totalChildren - node.children.length} omitted at display cap
            </div>
          )}
        </div>
      )}
    </div>
  );
}

function PrimitiveRow({
  node,
  depth,
}: {
  node: Extract<JsonTreeNode, { kind: "primitive" }>;
  depth: number;
}) {
  const [copied, setCopied] = React.useState(false);

  const valueClass =
    node.valueType === "string"
      ? "text-emerald-700 dark:text-emerald-400 break-all"
      : node.valueType === "number"
        ? "text-amber-700 dark:text-amber-300"
        : node.valueType === "boolean"
          ? "text-violet-700 dark:text-violet-400"
          : "text-muted-foreground italic";

  const copyScalar = async () => {
    const raw =
      typeof node.rawValue === "string" ? node.rawValue : String(node.rawValue ?? "null");
    await navigator.clipboard.writeText(raw);
    setCopied(true);
    setTimeout(() => setCopied(false), 1200);
  };

  return (
    <div
      style={{ paddingLeft: depth === 0 ? 0 : 14 }}
      className="group flex items-start justify-between gap-2 rounded-xs px-1 py-0.5 hover:bg-accent/40"
    >
      <div className="min-w-0 leading-relaxed">
        <span className="text-sky-600 dark:text-sky-400">{node.key}</span>
        <span className="text-muted-foreground">: </span>
        <span className={valueClass}>{node.displayValue}</span>
      </div>
      <button
        type="button"
        onClick={copyScalar}
        aria-label={`Copy ${node.key}`}
        className="opacity-0 group-hover:opacity-100 focus:opacity-100 shrink-0 rounded p-0.5 text-muted-foreground hover:text-foreground cursor-pointer transition-opacity"
      >
        {copied ? <Check className="size-3 text-emerald-500" /> : <Copy className="size-3" />}
      </button>
    </div>
  );
}
