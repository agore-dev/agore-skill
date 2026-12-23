'use client';

import type { SidebarProviderProps } from 'fumadocs-ui/layouts/docs/slots/sidebar';
import { Sidebar, SidebarProvider, SidebarTrigger, useSidebar } from 'fumadocs-ui/layouts/docs/slots/sidebar';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { getTabbableElements, useModalDialog } from '@/components/a11y/use-modal-dialog';

function SidebarModalController() {
  const { open, setOpen, mode } = useSidebar();
  const { locale } = useI18n();
  const dialogOpen = open && mode === 'drawer';

  useModalDialog({
    open: dialogOpen,
    mode: 'inline',
    getDialog: () => document.getElementById('nd-sidebar-mobile'),
    onDismiss: () => setOpen(false),
    dialogLabel: locale === 'zh' ? '文档导航' : 'Documentation navigation',
    initialFocus: () => {
      const dialog = document.getElementById('nd-sidebar-mobile');
      if (!dialog) return null;
      return (
        dialog.querySelector<HTMLElement>('button[aria-controls="nd-sidebar-mobile"]') ??
        getTabbableElements(dialog)[0] ??
        dialog
      );
    },
    preserve: (element, dialog) =>
      element === dialog.previousElementSibling && element.getAttribute('data-state') !== null,
    lockScroll: true,
  });

  return null;
}

export function AgoreSidebarProvider({ children, ...props }: SidebarProviderProps) {
  return (
    <SidebarProvider {...props}>
      <SidebarModalController />
      {children}
    </SidebarProvider>
  );
}

export const agoreSidebarSlot = {
  provider: AgoreSidebarProvider,
  root: Sidebar,
  trigger: SidebarTrigger,
  useSidebar,
};
