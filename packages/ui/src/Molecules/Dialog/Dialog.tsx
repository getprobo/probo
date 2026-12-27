// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import {
  Close,
  Content,
  Overlay,
  Portal,
  Root,
  Title,
  Trigger,
} from "@radix-ui/react-dialog";
import { clsx } from "clsx";
import {
  Children,
  cloneElement,
  type ComponentProps,
  type CSSProperties,
  type HTMLAttributes,
  isValidElement,
  type ReactNode,
  type RefObject,
  useEffect,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { tv } from "tailwind-variants";

import { Button } from "../../Atoms/Button/Button";
import { IconCrossLargeX } from "../../Atoms/Icons";
import { OverlayPortalRootContext } from "../../lib/overlayPortalRoot";

export const dialog = tv({
  slots: {
    overlay:
            "fixed inset-0 z-50 bg-dialog/40 duration-200 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0",
    content:
            "text-txt-secondary text-sm fixed inset-0 m-auto z-50 w-full h-max bg-level-2 rounded-2xl max-w-5xl w-[95%] duration-200 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:zoom-out-95 data-[state=open]:zoom-in-95 data-[state=closed]:slide-out-to-top-5 data-[state=open]:slide-in-from-top-5",
    header: "flex justify-between items-center p-3 border-b border-b-border-low",
    title: "text-sm font-medium text-txt-primary",
    footer: "flex justify-end items-center p-3 border-t border-t-border-low gap-2",
    // Holds v2 popups opened from this dialog. In the body they would sit
    // below the overlay, and Radix disables pointer events there.
    overlayRoot: "pointer-events-none fixed inset-0 z-10 [&>*]:pointer-events-auto",
  },
});

export type DialogRef = RefObject<{
  open: () => void;
  close: () => void;
} | null>;

type Props = {
  trigger?: ReactNode;
  title?: ReactNode;
  children?: ReactNode;
  defaultOpen?: boolean;
  className?: string;
  ref?: DialogRef;
  onClose?: () => void;
  onOpenChange?: (open: boolean) => void;
  closable?: boolean;
};

type DialogContentPrimitiveProps = ComponentProps<typeof Content>;

export const useDialogRef = (): DialogRef => {
  return useRef(null);
};

export function Dialog({
  trigger,
  title,
  children,
  className,
  ref,
  defaultOpen,
  onClose,
  onOpenChange: onOpenChangeProp,
  closable = true,
}: Props) {
  const { overlay, content, header, title: titleClassname, overlayRoot: overlayRootClassname } = dialog();
  const [open, setOpen] = useState(!!defaultOpen);
  const contentRef = useRef<HTMLDivElement>(null);
  const [overlayRoot, setOverlayRoot] = useState<HTMLElement | null>(null);

  useEffect(() => {
    if (ref) {
      ref.current = {
        open() {
          setOpen(true);
          onOpenChangeProp?.(true);
        },
        close() {
          setOpen(false);
          onOpenChangeProp?.(false);
        },
      };
    }
  });

  const onOpenChange = (open: boolean) => {
    if (!open && !closable) {
      return;
    }
    setOpen(open);
    onOpenChangeProp?.(open);
    if (!open) {
      onClose?.();
    }
  };

  const preventDismissWhenPointerIsInsideContent: DialogContentPrimitiveProps["onPointerDownOutside"] = (event) => {
    const originalEvent = event.detail.originalEvent;
    const target = originalEvent.target;
    if (target instanceof Element && target.closest("[data-rich-editor-floating]") != null) {
      event.preventDefault();
      return;
    }

    const rect = contentRef.current?.getBoundingClientRect();
    if (
      rect
      && originalEvent.clientX >= rect.left
      && originalEvent.clientX <= rect.right
      && originalEvent.clientY >= rect.top
      && originalEvent.clientY <= rect.bottom
    ) {
      event.preventDefault();
    }
  };

  // Radix sees Escape before the popup does. Let the first press close the
  // popup and keep the dialog.
  const keepOpenWhenPopupIsOpen = (event: KeyboardEvent) => {
    if (overlayRoot?.querySelector("[data-open]") != null) {
      event.preventDefault();
    }
  };

  const contentProps = closable
    ? {
        onEscapeKeyDown: keepOpenWhenPopupIsOpen,
        onPointerDownOutside: preventDismissWhenPointerIsInsideContent,
        onInteractOutside: (event: Event) => {
          const target = event.target;
          if (target instanceof Element && target.closest("[data-rich-editor-floating]") != null) {
            event.preventDefault();
          }
        },
      }
    : {
        onEscapeKeyDown: (e: Event) => e.preventDefault(),
        onPointerDownOutside: (e: Event) => e.preventDefault(),
        onInteractOutside: (e: Event) => e.preventDefault(),
      };

  return (
    <Root open={open} onOpenChange={closable ? onOpenChange : undefined}>
      {trigger && <Trigger asChild>{trigger}</Trigger>}
      <Portal>
        <Overlay className={overlay()} />
        <Content
          ref={contentRef}
          aria-describedby={undefined}
          className={content({ className })}
          style={{ pointerEvents: "auto" }}
          {...contentProps}
        >
          {title
            ? (
                <div className={header()}>
                  <Title className={titleClassname()}>
                    {" "}
                    {title}
                  </Title>
                  {closable && (
                    <Close asChild>
                      <Button
                        tabIndex={-1}
                        variant="tertiary"
                        icon={IconCrossLargeX}
                      />
                    </Close>
                  )}
                </div>
              )
            : (
                closable && (
                  <Close asChild>
                    <Button
                      tabIndex={-1}
                      variant="tertiary"
                      className="absolute top-4 right-4"
                      icon={IconCrossLargeX}
                    />
                  </Close>
                )
              )}
          <OverlayPortalRootContext.Provider value={overlayRoot}>
            {children}
          </OverlayPortalRootContext.Provider>
          <div ref={setOverlayRoot} className={overlayRootClassname()} data-dialog-overlay-root="" />
        </Content>
      </Portal>
    </Root>
  );
}

export function DialogFooter({
  children,
  exitLabel,
  className,
  start,
}: {
  children?: ReactNode;
  exitLabel?: string;
  className?: string;
  // Optional content aligned to the footer's left edge (e.g. a documentation
  // link), on the same line as the Cancel/confirm buttons. When set, the footer
  // switches to justify-between; otherwise it keeps the default right alignment.
  start?: ReactNode;
}) {
  const { t } = useTranslation();
  const { footer } = dialog();
  return (
    <footer className={footer({ className: clsx(start != null && "justify-between", className) })}>
      {start != null && <div className="flex items-center gap-2">{start}</div>}
      <div className="flex items-center gap-2">
        <Close asChild>
          <Button variant="secondary">{exitLabel ?? t("ui.actions.cancel")}</Button>
        </Close>
        {children}
      </div>
    </footer>
  );
}

export function DialogContent({
  padded,
  scrollableChildren,
  ...props
}: HTMLAttributes<HTMLDivElement> & {
  padded?: boolean;
  scrollableChildren?: boolean;
}) {
  let children = props.children;
  if (scrollableChildren) {
    children = Children.map(props.children, (c) => {
      if (
        isValidElement<{
          className?: string;
          style?: CSSProperties;
        }>(c)
      ) {
        return cloneElement(c, {
          ...c.props,
          className: clsx(c.props.className, "overflow-y-auto"),
          style: {
            maxHeight: "var(--maxHeight)",
            ...c.props.style,
          },
        });
      }
      return c;
    });
  }
  return (
    <div
      {...props}
      className={clsx(
        "overflow-y-auto",
        props.className,
        padded && "p-6",
      )}
      style={
        {
          "--maxHeight": "min(640px, calc(100vh - 140px))",
          "maxHeight": "var(--maxHeight)",
        } as CSSProperties
      }
    >
      {children}
    </div>
  );
}

export function DialogTitle(props: ComponentProps<typeof Title>) {
  return <Title {...props} />;
}
