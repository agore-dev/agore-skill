'use client';

import { useEffect, useRef } from 'react';

const FOCUSABLE_SELECTOR = [
  'a[href]',
  'area[href]',
  'button:not([disabled])',
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  'iframe',
  'summary',
  '[contenteditable="true"]',
  '[tabindex]:not([tabindex="-1"])',
].join(',');

export function getTabbableElements(container: HTMLElement): HTMLElement[] {
  return Array.from(container.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)).filter((element) => {
    if (element.hasAttribute('disabled')) return false;
    if (element.getAttribute('aria-hidden') === 'true') return false;
    if (element.closest('[inert]')) return false;
    if (element.hasAttribute('data-base-ui-focus-guard')) return false;
    const style = getComputedStyle(element);
    if (style.display === 'none' || style.visibility === 'hidden') return false;
    return element.getClientRects().length > 0;
  });
}

function inertBackground(
  dialog: HTMLElement,
  mode: 'portal' | 'inline',
  preserve?: (element: Element, dialog: HTMLElement) => boolean,
): () => void {
  const marked: Element[] = [];
  const mark = (element: Element) => {
    if (element === dialog || element.contains(dialog)) return;
    if (['SCRIPT', 'STYLE', 'LINK', 'NEXT-ROUTE-ANNOUNCER'].includes(element.tagName)) return;
    if (element.hasAttribute('aria-live')) return;
    if (preserve?.(element, dialog)) return;
    if (element.hasAttribute('inert')) return;
    element.setAttribute('inert', '');
    marked.push(element);
  };

  if (mode === 'portal') {
    let host: Element | null = dialog;
    while (host.parentElement && host.parentElement !== document.body) host = host.parentElement;
    if (host.parentElement === document.body) {
      for (const child of Array.from(document.body.children)) {
        if (child !== host) mark(child);
      }
      return () => marked.forEach((element) => element.removeAttribute('inert'));
    }
  }

  let node: Element | null = dialog;
  while (node && node.parentElement && node !== document.body) {
    const parent: Element = node.parentElement;
    for (const sibling of Array.from(parent.children)) {
      if (sibling === node) continue;
      mark(sibling);
    }
    node = parent;
  }
  return () => marked.forEach((element) => element.removeAttribute('inert'));
}

export interface ModalDialogOptions {
  open: boolean;
  mode: 'portal' | 'inline';
  getDialog: () => HTMLElement | null;
  onDismiss: () => void;
  initialFocus?: () => HTMLElement | null | undefined;
  dialogLabel?: string;
  lockScroll?: boolean;
  restoreFocus?: boolean;
  preserve?: (element: Element, dialog: HTMLElement) => boolean;
}

/**
 * Adds modal dialog semantics, background inertness, optional scroll lock,
 * Escape-to-close, focus containment, and focus return around a dialog
 * rendered by Fumadocs or by our own portal.
 */
export function useModalDialog(options: ModalDialogOptions) {
  const optionsRef = useRef(options);
  optionsRef.current = options;
  const lastFocusRef = useRef<HTMLElement | null>(null);

  useEffect(() => {
    const trackFocus = (event: FocusEvent) => {
      const target = event.target;
      if (!(target instanceof HTMLElement)) return;
      const dialog = optionsRef.current.getDialog();
      if (dialog?.contains(target)) return;
      lastFocusRef.current = target;
    };
    document.addEventListener('focusin', trackFocus, true);
    return () => document.removeEventListener('focusin', trackFocus, true);
  }, []);

  useEffect(() => {
    if (!options.open) return;
    let disposed = false;
    let observer: MutationObserver | undefined;
    let cleanup: (() => void) | undefined;

    const attach = () => {
      const dialog = optionsRef.current.getDialog();
      if (!dialog || disposed) return false;
      const opts = optionsRef.current;
      if (!dialog.getAttribute('role')) dialog.setAttribute('role', 'dialog');
      dialog.setAttribute('aria-modal', 'true');
      if (opts.dialogLabel) dialog.setAttribute('aria-label', opts.dialogLabel);

      const previousFocus = lastFocusRef.current;
      const restoreInert = inertBackground(dialog, opts.mode, opts.preserve);

      let restoreScroll: (() => void) | undefined;
      if (opts.lockScroll) {
        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        restoreScroll = () => {
          document.body.style.overflow = previousOverflow;
        };
      }

      const onKeyDown = (event: KeyboardEvent) => {
        if (event.key === 'Escape') {
          event.preventDefault();
          opts.onDismiss();
          return;
        }
        if (event.key !== 'Tab') return;
        const currentDialog = opts.getDialog() ?? dialog;
        const focusables = getTabbableElements(currentDialog);
        if (focusables.length === 0) {
          event.preventDefault();
          if (!currentDialog.hasAttribute('tabindex')) currentDialog.setAttribute('tabindex', '-1');
          currentDialog.focus();
          return;
        }
        const active = document.activeElement instanceof HTMLElement ? document.activeElement : null;
        const index = active ? focusables.indexOf(active) : -1;
        if (index === -1) {
          event.preventDefault();
          focusables[0].focus();
          return;
        }
        if (event.shiftKey && index === 0) {
          event.preventDefault();
          focusables[focusables.length - 1].focus();
        } else if (!event.shiftKey && index === focusables.length - 1) {
          event.preventDefault();
          focusables[0].focus();
        }
      };

      document.addEventListener('keydown', onKeyDown, true);

      const initial = opts.initialFocus?.();
      if (initial && !dialog.contains(document.activeElement)) initial.focus();

      cleanup = () => {
        document.removeEventListener('keydown', onKeyDown, true);
        restoreInert();
        restoreScroll?.();
        dialog.removeAttribute('aria-modal');
        if (opts.dialogLabel) dialog.removeAttribute('aria-label');
        if (previousFocus?.isConnected && opts.restoreFocus !== false) {
          const target = previousFocus;
          window.setTimeout(() => {
            if (!target.isConnected) return;
            const active = document.activeElement;
            const currentDialog = opts.getDialog();
            if (!active || active === document.body || (currentDialog && currentDialog.contains(active))) {
              target.focus({ preventScroll: true });
            }
          }, 0);
        }
      };
      return true;
    };

    if (!attach()) {
      observer = new MutationObserver(() => {
        if (attach()) observer?.disconnect();
      });
      observer.observe(document.body, { childList: true, subtree: true });
    }

    return () => {
      disposed = true;
      observer?.disconnect();
      cleanup?.();
    };
  }, [options.open]);
}
