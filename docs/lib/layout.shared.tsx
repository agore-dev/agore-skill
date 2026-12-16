import type { BaseLayoutProps } from 'fumadocs-ui/layouts/shared';
import { uiTranslations } from 'fumadocs-ui/i18n';
import { AgoreIcon } from '@/components/agore/agore-mark';
import { gitConfig } from './shared';
import { i18n } from './i18n';

/**
 * Global UI translations. English is the default; Chinese strings translate
 * the search dialog, table of contents, page actions, pagination, theme and
 * language switchers.
 */
export const translations = i18n
  .translations()
  .extend(uiTranslations())
  .add({
    zh: {
      displayName: '中文',
      'Search(search trigger)': '搜索文档',
      'Search(search dialog)': '搜索',
      'Open Search(search trigger)(aria-label)': '打开搜索',
      'Close Search(search dialog)(aria-label)': '关闭搜索',
      'No results found(search dialog)': '未找到结果',
      'Search failed(search dialog)': '搜索失败',
      'Search failed, showing results for {query}(search dialog)': '搜索失败，显示 “{query}” 的结果',
      'On this page(table of contents)': '本页目录',
      'No Headings(table of contents)': '无标题',
      'Previous Page(pagination)': '上一页',
      'Next Page(pagination)': '下一页',
      'Edit on GitHub(edit page)': '在 GitHub 上编辑',
      'Last updated on(page footer)': '最后更新于',
      'Theme(site menu)': '主题',
      'Toggle Theme(theme switcher)(aria-label)': '切换主题',
      'Light(theme switcher)(aria-label)': '浅色',
      'Dark(theme switcher)(aria-label)': '深色',
      'System(theme switcher)(aria-label)': '跟随系统',
      'Language(language switcher)': '语言',
      'Choose a language(language switcher)': '选择语言',
      'Toggle Menu(home layout header)(aria-label)': '打开菜单',
      'Skip to Content(skip link)': '跳到正文',
      'Page Not Found(404 not found page)': '页面不存在',
      'Back to Home(404 not found page)': '返回首页',
      'The page you are looking for might have been removed, had its name changed, or is temporarily unavailable.(404 not found page)':
        '你访问的页面可能已被移除、更名或暂时不可用。',
      'Copy Markdown(page actions)': '复制 Markdown',
      'Copied Markdown(page actions)': '已复制 Markdown',
      'View as Markdown(page actions)': '以 Markdown 查看',
      'Open in GitHub(page actions)': '在 GitHub 中打开',
      'Open(page actions)': '打开',
      'Open in ChatGPT(page actions)': '在 ChatGPT 中打开',
      'Open in Claude(page actions)': '在 Claude 中打开',
      'Open in Cursor(page actions)': '在 Cursor 中打开',
      'Open in Scira AI(page actions)': '在 Scira AI 中打开',
      'Read {url}, I want to ask questions about it.(page actions)': '阅读 {url}，我想就此提问。',
      'Copy Text(code block)(aria-label)': '复制代码',
      'Copied Text(code block)(aria-label)': '已复制代码',
      'Collapse Sidebar(sidebar)(aria-label)': '收起侧边栏',
      'Open Sidebar(sidebar)(aria-label)': '展开侧边栏',
      'Hide Sidebar(sidebar)': '隐藏侧边栏',
      'Show Sidebar(sidebar)': '显示侧边栏',
      'Close Sidebar(aria-label)': '关闭侧边栏',
      'Layout Tab(layout tab trigger)': '布局标签',
      'Default(type table)': '默认',
      'Prop(type table)': '属性',
      'Type(type table)': '类型',
      'Parameters(type table)': '参数',
      'Returns(type table)': '返回值',
      'Table of Contents(inline table of contents)': '目录',
      'Ask AI(AI chat button)': '向 AI 提问',
      'Close Banner(banner)(aria-label)': '关闭横幅',
      'Close Sidebar(sidebar)(aria-label)': '关闭侧边栏',
      'Open Sidebar(aria-label)': '打开侧边栏',
      'Options(aria-label)': '选项',
      'Copy Link(accordion)(aria-label)': '复制链接',
      'Copied Link(accordion)(aria-label)': '已复制链接',
      'Copy Anchor Link(heading anchor)(aria-label)': '复制锚点链接',
      'Copied Anchor Link(heading anchor)(aria-label)': '已复制锚点链接',
      'Image Viewer(image zoom)(aria-label)': '图片查看器',
      'Close(image zoom)(aria-label)': '关闭',
      'Next Image(image zoom)(aria-label)': '下一张图片',
      'Previous Image(image zoom)(aria-label)': '上一张图片',
    },
  });

/**
 * Ecosystem menu shared by nav and footer. Every entry uses the standard
 * Agore mark; projects are told apart by name and description, with each
 * site's accent living in its own theme, not in the symbol.
 */
function ecosystemItems(locale: string) {
  const zh = locale === 'zh';
  const projects = [
    {
      text: 'agore.dev',
      url: 'https://agore.dev',
      description: zh ? 'Agore 官网与博客' : 'Agore home and blog',
    },
    {
      text: 'agore-skill',
      url: 'https://skill.agore.dev',
      description: zh ? 'Agent Skill 命令行工具' : 'Agent Skill lifecycle CLI',
    },
    {
      text: 'agore-eval',
      url: 'https://eval.agore.dev',
      description: zh ? '无侵入 Agent 评测框架' : 'Non-intrusive agent evaluation',
    },
  ];
  return projects.map((p) => ({
    icon: <AgoreIcon className="size-5" />,
    text: p.text,
    description: p.description,
    url: p.url,
    external: true,
  }));
}

export function baseOptions(locale: string): BaseLayoutProps {
  return {
    nav: {
      title: (
        <span className="inline-flex items-center gap-2">
          <AgoreIcon className="size-5 translate-y-px" />
          <span className="inline-flex items-baseline gap-2">
            <span className="text-[15px] leading-none font-semibold tracking-tight">agore</span>
            <span aria-hidden className="h-3 w-px self-center translate-y-px bg-foreground/25" />
            <span className="text-[11px] leading-none font-bold tracking-[0.22em] text-primary">
              SKILL
            </span>
          </span>
        </span>
      ),
      url: `/${locale}`,
    },
    githubUrl: `https://github.com/${gitConfig.user}/${gitConfig.repo}`,
    links: [
      {
        text: locale === 'zh' ? '快速开始' : 'Quickstart',
        url: `/${locale}/docs/quickstart`,
        active: 'nested-url',
      },
      {
        text: locale === 'zh' ? '文档' : 'Docs',
        url: `/${locale}/docs`,
        active: 'url',
      },
      {
        text: locale === 'zh' ? 'CLI 参考' : 'CLI Reference',
        url: `/${locale}/docs/reference/cli`,
        active: 'nested-url',
      },
      {
        type: 'menu',
        text: locale === 'zh' ? '生态' : 'Ecosystem',
        items: ecosystemItems(locale),
      },
    ],
  };
}
