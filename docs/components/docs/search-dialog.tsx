'use client';

import { use, useMemo, useState } from 'react';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import {
  SearchDialog,
  SearchDialogClose,
  SearchDialogContent,
  SearchDialogFooter,
  SearchDialogHeader,
  SearchDialogIcon,
  SearchDialogInput,
  SearchDialogList,
  SearchDialogOverlay,
  TagsList,
  TagsListItem,
} from 'fumadocs-ui/components/dialog/search';
import type { DefaultSearchDialogProps } from 'fumadocs-ui/components/dialog/search-default';
import { useOnChange } from 'fumadocs-core/utils/use-on-change';
import { useDocsSearch } from 'fumadocs-core/search/client';
import { fetchClient } from 'fumadocs-core/search/client/fetch';
import { useModalDialog } from '@/components/a11y/use-modal-dialog';

let STATIC: Promise<typeof import('fumadocs-core/search/client/orama-static')> | undefined;

/** Fumadocs search dialog with a named modal shell and contained focus. */
export function AgoreSearchDialog({
  type,
  defaultTag,
  tags = [],
  api,
  delayMs,
  allowClear = false,
  links = [],
  footer,
  ...props
}: DefaultSearchDialogProps) {
  const { locale } = useI18n();
  const [tag, setTag] = useState(defaultTag);
  let client;
  if (type === 'static') {
    client = use(STATIC ??= import('fumadocs-core/search/client/orama-static')).staticClient({
      from: api,
      locale,
      tag,
    });
  } else {
    client = fetchClient({ api, locale, tag });
  }
  const search = useDocsSearch({ client, delayMs });
  const defaultItems = useMemo(() => {
    if (links.length === 0) return null;
    return links.map(([name, link]) => ({
      type: 'page' as const,
      id: name,
      content: name,
      url: link,
    }));
  }, [links]);
  useOnChange(defaultTag, (value) => setTag(value));

  useModalDialog({
    open: props.open,
    mode: 'portal',
    getDialog: () => document.getElementById('fd-search-dialog-content'),
    onDismiss: () => props.onOpenChange(false),
  });

  return (
    <SearchDialog {...search} {...props}>
      <SearchDialogOverlay />
      <SearchDialogContent
        aria-modal="true"
        className="agore-popover"
      >
        <SearchDialogHeader>
          <SearchDialogIcon aria-hidden="true" />
          <SearchDialogInput />
          <SearchDialogClose className="rounded-none" />
        </SearchDialogHeader>
        <SearchDialogList defaultItems={defaultItems} />
        <SearchDialogFooter>
          {tags.length > 0 && (
            <TagsList tag={tag} onTagChange={setTag} allowClear={allowClear}>
              {tags.map((item) => (
                <TagsListItem key={item.value} value={item.value}>
                  {item.name}
                </TagsListItem>
              ))}
            </TagsList>
          )}
          {footer}
        </SearchDialogFooter>
      </SearchDialogContent>
    </SearchDialog>
  );
}
