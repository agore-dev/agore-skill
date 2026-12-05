import defaultMdxComponents from 'fumadocs-ui/mdx';
import { Steps, Step } from 'fumadocs-ui/components/steps';
import { Tabs, Tab } from 'fumadocs-ui/components/tabs';
import { TypeTable } from 'fumadocs-ui/components/type-table';
import type { MDXComponents } from 'mdx/types';
import { CommandTabs } from '@/components/command-tabs';
import { FileTree, FileTreeFile, FileTreeFolder } from '@/components/file-tree';
import { Mermaid } from '@/components/mermaid';
import { Terminal, TerminalLine } from '@/components/terminal';
import { VhsDemo } from '@/components/vhs-demo';

export function getMDXComponents(components?: MDXComponents) {
  return {
    ...defaultMdxComponents,
    // Content components — usable from any page without imports.
    Mermaid,
    FileTree,
    // MDX resolves dotted tags (`<FileTree.File>`) through separate map keys.
    'FileTree.File': FileTreeFile,
    'FileTree.Folder': FileTreeFolder,
    Terminal,
    TerminalLine,
    CommandTabs,
    VhsDemo,
    // Fumadocs built-ins re-exported so pages never import from the package.
    Steps,
    Step,
    Tabs,
    Tab,
    TypeTable,
    ...components,
  } satisfies MDXComponents;
}

export const useMDXComponents = getMDXComponents;

declare global {
  type MDXProvidedComponents = ReturnType<typeof getMDXComponents>;
}
