"use client";

import { useCallback, useRef, useState } from "react";

interface ResizableWidthOptions {
  /** Where the chosen width is remembered between sessions. */
  storageKey: string;
  /** Width used the first time, and whenever the stored one is unusable. */
  initialWidth: number;
  /** Never narrower than this: below it the panel's own controls stop fitting. */
  minWidth: number;
  /** Fraction of the viewport the panel may take at most. */
  maxViewportFraction?: number;
}

/**
 * A width the user can drag, for a panel anchored to the right edge of the screen.
 *
 * The drag is driven by pointer events with capture, so the gesture keeps working when the pointer
 * leaves the thin strip it started on — the usual reason a resize handle "loses" the cursor.
 */
export function useResizableWidth({
  storageKey,
  initialWidth,
  minWidth,
  maxViewportFraction = 0.9,
}: ResizableWidthOptions) {
  const [width, setWidth] = useState(() => clamp(readStoredWidth(storageKey, initialWidth), minWidth, viewportMax(maxViewportFraction)));
  const [isResizing, setIsResizing] = useState(false);

  // The gesture is measured from where it started, not from the previous frame: accumulating deltas
  // drifts when the pointer moves faster than the state updates.
  const startRef = useRef({ pointerX: 0, width: initialWidth });

  const onPointerDown = useCallback(
    (event: React.PointerEvent<HTMLElement>) => {
      event.preventDefault();
      event.currentTarget.setPointerCapture(event.pointerId);
      startRef.current = { pointerX: event.clientX, width };
      setIsResizing(true);
    },
    [width],
  );

  const onPointerMove = useCallback(
    (event: React.PointerEvent<HTMLElement>) => {
      if (!isResizing) return;
      // The panel hangs off the right edge, so dragging left makes it wider.
      const delta = startRef.current.pointerX - event.clientX;
      setWidth(clamp(startRef.current.width + delta, minWidth, viewportMax(maxViewportFraction)));
    },
    [isResizing, minWidth, maxViewportFraction],
  );

  const endResize = useCallback(
    (event: React.PointerEvent<HTMLElement>) => {
      if (!isResizing) return;
      setIsResizing(false);
      if (event.currentTarget.hasPointerCapture(event.pointerId)) {
        event.currentTarget.releasePointerCapture(event.pointerId);
      }
      writeStoredWidth(storageKey, width);
    },
    [isResizing, storageKey, width],
  );

  // A resize handle that only answers to a mouse is a handle half the users cannot reach.
  const onKeyDown = useCallback(
    (event: React.KeyboardEvent<HTMLElement>) => {
      const step = event.shiftKey ? KEYBOARD_STEP * 4 : KEYBOARD_STEP;
      // The panel hangs off the right edge: left widens it, right narrows it.
      if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;

      event.preventDefault();
      setWidth((current) => {
        const next = clamp(
          current + (event.key === "ArrowLeft" ? step : -step),
          minWidth,
          viewportMax(maxViewportFraction),
        );
        writeStoredWidth(storageKey, next);
        return next;
      });
    },
    [minWidth, maxViewportFraction, storageKey],
  );

  return {
    width,
    isResizing,
    handleProps: {
      onPointerDown,
      onPointerMove,
      onPointerUp: endResize,
      onPointerCancel: endResize,
      onKeyDown,
    },
  };
}

/** How much one arrow key press moves the edge. */
const KEYBOARD_STEP = 24;

function clamp(value: number, min: number, max: number): number {
  if (max < min) return min;
  return Math.min(Math.max(value, min), max);
}

function viewportMax(fraction: number): number {
  if (typeof window === "undefined") return Number.MAX_SAFE_INTEGER;
  return Math.round(window.innerWidth * fraction);
}

function readStoredWidth(storageKey: string, fallback: number): number {
  if (typeof window === "undefined") return fallback;
  try {
    const stored = Number(window.localStorage.getItem(storageKey));
    return Number.isFinite(stored) && stored > 0 ? stored : fallback;
  } catch {
    // A storage that is unavailable or blocked is not a reason to fail to render.
    return fallback;
  }
}

function writeStoredWidth(storageKey: string, width: number) {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(storageKey, String(Math.round(width)));
  } catch {
    // Ignored: the width is a convenience, not state worth failing over.
  }
}
