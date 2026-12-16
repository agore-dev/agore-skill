import defaultMdxComponents from 'fumadocs-ui/mdx';
import { Steps, Step } from 'fumadocs-ui/components/steps';
import { Tabs, Tab } from 'fumadocs-ui/components/tabs';
import { TypeTable } from 'fumadocs-ui/components/type-table';
import type { MDXComponents } from 'mdx/types';
import { AgoreMermaid } from '@/components/agore/agore-mermaid';
import { CommandTabs } from '@/components/command-tabs';
import { FileTree, FileTreeFile, FileTreeFolder } from '@/components/file-tree';
import { Terminal, TerminalLine } from '@/components/terminal';
import { VhsDemo } from '@/components/vhs-demo';

export function getMDXComponents(components?: MDXComponents) {
  return {
    ...defaultMdxComponents,
    Mermaid: AgoreMermaid,
    FileTree,
    'FileTree.File': FileTreeFile,
    'FileTree.Folder': FileTreeFolder,
    Terminal,
    TerminalLine,
    CommandTabs,
    VhsDemo,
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
