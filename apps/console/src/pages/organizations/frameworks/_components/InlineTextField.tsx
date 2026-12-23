// Copyright (c) 2026 Probo Inc <hello@probo.com>.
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

import { useEffect, useRef, useState } from "react";

const SAVE_DELAY_MS = 1000;

interface InlineTextFieldProps {
  value: string;
  ariaLabel: string;
  placeholder?: string;
  className?: string;
  required?: boolean;
  maxLength?: number;
  multiline?: boolean;
  rows?: number;
  onSave: (value: string) => Promise<unknown>;
}

export function InlineTextField({
  value,
  ariaLabel,
  placeholder,
  className,
  required = false,
  maxLength,
  multiline = false,
  rows = 2,
  onSave,
}: InlineTextFieldProps) {
  const [draft, setDraft] = useState(value);
  const draftRef = useRef(value);
  const savedRef = useRef(value);
  const onSaveRef = useRef(onSave);
  const requiredRef = useRef(required);
  const timeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const saveQueueRef = useRef<Promise<void>>(Promise.resolve());

  useEffect(() => {
    onSaveRef.current = onSave;
    requiredRef.current = required;
  }, [onSave, required]);

  useEffect(() => {
    if (value !== savedRef.current && draftRef.current === savedRef.current) {
      draftRef.current = value;
      setDraft(value);
    }
    savedRef.current = value;
  }, [value]);

  function persist(raw: string) {
    const next = raw.trim();
    if ((requiredRef.current && !next) || next === savedRef.current) {
      if (draftRef.current === raw) {
        draftRef.current = savedRef.current;
        setDraft(savedRef.current);
      }
      return;
    }

    const previousSaved = savedRef.current;
    saveQueueRef.current = saveQueueRef.current.then(async () => {
      try {
        await onSaveRef.current(next);
        savedRef.current = next;
        if (draftRef.current.trim() === next) {
          draftRef.current = next;
          setDraft(next);
        }
      } catch {
        if (draftRef.current === raw) {
          draftRef.current = previousSaved;
          setDraft(previousSaved);
        }
      }
    });
  }

  useEffect(() => {
    return () => {
      if (timeoutRef.current != null) {
        clearTimeout(timeoutRef.current);
        timeoutRef.current = null;
        persist(draftRef.current);
      }
    };
  }, []);

  function schedule(next: string) {
    if (timeoutRef.current != null) {
      clearTimeout(timeoutRef.current);
    }
    timeoutRef.current = setTimeout(() => {
      timeoutRef.current = null;
      persist(next);
    }, SAVE_DELAY_MS);
  }

  function flush() {
    if (timeoutRef.current != null) {
      clearTimeout(timeoutRef.current);
      timeoutRef.current = null;
    }
    persist(draftRef.current);
  }

  if (multiline) {
    return (
      <textarea
        className={className}
        value={draft}
        rows={rows}
        maxLength={maxLength}
        aria-label={ariaLabel}
        placeholder={placeholder}
        onChange={(event) => {
          const next = event.currentTarget.value;
          draftRef.current = next;
          setDraft(next);
          schedule(next);
        }}
        onBlur={flush}
      />
    );
  }

  return (
    <input
      className={className}
      value={draft}
      required={required}
      maxLength={maxLength}
      aria-label={ariaLabel}
      placeholder={placeholder}
      onChange={(event) => {
        const next = event.currentTarget.value;
        draftRef.current = next;
        setDraft(next);
        schedule(next);
      }}
      onBlur={flush}
      onKeyDown={(event) => {
        if (event.key === "Enter") {
          event.preventDefault();
          event.currentTarget.blur();
        }
      }}
    />
  );
}
