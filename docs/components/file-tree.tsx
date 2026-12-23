import {
  Children,
  isValidElement,
  type Key,
  type ReactElement,
  type ReactNode,
} from 'react';
import {
  File as FileIcon,
  FileCode2,
  FileText,
  FileTerminal,
  Folder,
  FolderOpen,
  Package,
} from 'lucide-react';
import { cn } from '@/lib/utils';

/**
 * FileTree renders a directory layout from structured JSX props instead of
 * an ASCII ```text block. Example:
 *
 * <FileTree title="demo-repo">
 *   <FileTree.File name="agore.yaml" note="workspace config" />
 *   <FileTree.Folder name="skills/demo-skill">
 *     <FileTree.File name="SKILL.md" note="entrypoint" />
 *   </FileTree.Folder>
 * </FileTree>
 *
 * - `title` is the tree root, rendered as a folder header.
 * - Folders nest arbitrarily; the depth is computed by walking the
 *   children, which keeps this a server component. That matters because
 *   MDX resolves the dotted tags `<FileTree.File>` / `<FileTree.Folder>`
 *   through property access on `FileTree` — impossible on a client
 *   reference proxy in RSC.
 * - `note` renders a small annotation badge — tokens, "entrypoint",
 *   "[ORPHAN]", etc.
 * - Deep trees scroll horizontally instead of wrapping the guide lines.
 */

function iconForName(name: string) {
  if (/\.ya?ml$/.test(name)) return Package;
  if (/\.md$/.test(name)) return FileText;
  if (/\.(sh|bash|zsh)$/.test(name)) return FileTerminal;
  if (/\.(go|ts|tsx|js|jsx|mjs|json|txt|lock)$/.test(name)) return FileCode2;
  return FileIcon;
}

function Note({ children }: { children: ReactNode }) {
  return (
    <span className="ms-1 inline-flex shrink-0 items-center rounded-md bg-fd-muted px-1.5 py-0.5 text-[11px] leading-none text-fd-muted-foreground">
      {children}
    </span>
  );
}

function NodeRow({ depth, children }: { depth: number; children: ReactNode }) {
  return (
    <div
      className="flex items-center gap-2 py-1 text-sm font-mono"
      style={{ paddingInlineStart: depth * 16 }}
    >
      {children}
    </div>
  );
}

function renderNode(node: ReactElement, depth: number, key: Key): ReactNode {
  const props = node.props as {
    name?: string;
    note?: ReactNode;
    children?: ReactNode;
  };

  if (node.type === FileTreeFile && typeof props.name === 'string') {
    const Icon = iconForName(props.name) ?? FileIcon;
    return (
      <li key={key}>
        <NodeRow depth={depth}>
          <Icon className="size-4 shrink-0 text-fd-muted-foreground" />
          <span className="min-w-0 truncate">{props.name}</span>
          {props.note !== undefined && <Note>{props.note}</Note>}
        </NodeRow>
      </li>
    );
  }

  if (node.type === FileTreeFolder) {
    return (
      <li key={key}>
        <NodeRow depth={depth}>
          <Folder className="size-4 shrink-0 text-fd-muted-foreground" />
          <span className="min-w-0 truncate">{props.name ?? ''}</span>
          {props.note !== undefined && <Note>{props.note}</Note>}
        </NodeRow>
        {props.children !== undefined && props.children !== null && (
          <ul className="ms-3 border-s border-fd-border/70 ps-1">
            {renderChildren(props.children, depth + 1)}
          </ul>
        )}
      </li>
    );
  }

  // Not one of the tree markers (e.g. arbitrary JSX inside FileTree):
  // render as a row so nothing is dropped.
  return <li key={key}>{renderChildren(node, depth)}</li>;
}

function renderChildren(children: ReactNode, depth: number): ReactNode {
  return Children.map(children, (child, index) => {
    if (isValidElement(child)) return renderNode(child, depth, index);
    if (child === null || child === undefined || typeof child === 'boolean') return null;
    return <li key={index}>{child}</li>;
  });
}

/**
 * Sub-component markers. They render nothing themselves — `FileTree`
 * inspects them while walking the JSX children — but they carry the
 * `name`/`note`/`children` props from MDX.
 */
export function FileTreeFolder(_props: { name: string; note?: ReactNode; children?: ReactNode }) {
  return null;
}

export function FileTreeFile(_props: { name: string; note?: ReactNode }) {
  return null;
}

export function FileTree({
  title,
  className,
  children,
}: {
  /** Name of the tree root, shown as the header. */
  title?: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <figure
      className={cn('not-prose my-6 overflow-hidden rounded-lg border bg-fd-card', className)}
      data-filetree=""
    >
      {title !== undefined && (
        <figcaption className="flex items-center gap-2 border-b bg-fd-muted/50 px-3 py-2 text-sm font-mono">
          <FolderOpen className="size-4 shrink-0 text-fd-muted-foreground" />
          <span className="truncate">{title}</span>
        </figcaption>
      )}
      <div
        className="agore-scroll-region overflow-x-auto px-3 py-2"
        tabIndex={0}
        role="group"
        aria-label={typeof title === 'string' && title.length > 0 ? title : 'File tree'}
      >
        <ul className="w-max min-w-full">{renderChildren(children, 0)}</ul>
      </div>
    </figure>
  );
}

// Attach the sub-components so MDX can use `FileTree.File` / `FileTree.Folder`.
Object.assign(FileTree, {
  File: FileTreeFile,
  Folder: FileTreeFolder,
});
