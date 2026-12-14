import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from 'react';
import { supportsHoverPointer } from '@/shared/lib';
import type { InfoSectionId } from '../config/sections';

const SHOW_DELAY_MS = 140;
const HIDE_DELAY_MS = 80;
const PANEL_GAP_PX = 14;
const VIEWPORT_MARGIN_PX = 16;
const MIN_AVAILABLE_LEFT_PX = 240;
const MAX_PREVIEW_WIDTH_PX = 480;

export interface HoverPreviewMetaPart {
  label: string;
  isHighlight?: boolean;
}

export interface HoverPreviewContent {
  id: string;
  sectionId: InfoSectionId;
  title: string;
  metaParts?: readonly HoverPreviewMetaPart[];
  summary?: string;
  cover?: string;
}

interface PreviewAnchor {
  content: HoverPreviewContent;
  anchorTop: number;
  rightOffset: number;
  maxWidth: number;
}

export interface HoverPreviewState {
  previewContent: HoverPreviewContent | null;
  previewRef: React.RefObject<HTMLDivElement>;
  previewStyle: React.CSSProperties | undefined;
  showPreview: (
    content: HoverPreviewContent,
    anchorElement: HTMLElement,
  ) => void;
  scheduleHide: () => void;
  clearPreview: () => void;
}

export function useHoverPreview(
  panelRef: React.RefObject<HTMLElement>,
  isDrawerOpen: boolean,
  layoutKey?: string | number | boolean | null,
): HoverPreviewState {
  const [anchor, setAnchor] = useState<PreviewAnchor | null>(null);
  const [clampedTop, setClampedTop] = useState<number | null>(null);

  const previewRef = useRef<HTMLDivElement>(null);
  const showTimerRef = useRef<number | null>(null);
  const hideTimerRef = useRef<number | null>(null);
  const isVisibleRef = useRef(false);

  const clearTimers = useCallback(() => {
    if (showTimerRef.current !== null) {
      window.clearTimeout(showTimerRef.current);
      showTimerRef.current = null;
    }
    if (hideTimerRef.current !== null) {
      window.clearTimeout(hideTimerRef.current);
      hideTimerRef.current = null;
    }
  }, []);

  const clearPreview = useCallback(() => {
    clearTimers();
    isVisibleRef.current = false;
    setAnchor(null);
    setClampedTop(null);
  }, [clearTimers]);

  useEffect(() => {
    if (!isDrawerOpen) {
      clearPreview();
      return;
    }

    const handleResize = () => {
      clearPreview();
    };

    window.addEventListener('resize', handleResize);
    return () => {
      window.removeEventListener('resize', handleResize);
      clearTimers();
    };
  }, [clearPreview, clearTimers, isDrawerOpen]);

  const showPreview = useCallback(
    (content: HoverPreviewContent, anchorElement: HTMLElement) => {
      if (!supportsHoverPointer()) {
        return;
      }

      const panelElement = panelRef.current;
      if (!panelElement) {
        return;
      }

      const panelRect = panelElement.getBoundingClientRect();
      const availableLeft =
        panelRect.left - PANEL_GAP_PX - VIEWPORT_MARGIN_PX;
      if (availableLeft < MIN_AVAILABLE_LEFT_PX) {
        clearPreview();
        return;
      }

      const rowRect = anchorElement.getBoundingClientRect();
      const nextAnchor: PreviewAnchor = {
        content,
        anchorTop: rowRect.top,
        rightOffset: window.innerWidth - panelRect.left + PANEL_GAP_PX,
        maxWidth: Math.min(MAX_PREVIEW_WIDTH_PX, Math.floor(availableLeft)),
      };

      clearTimers();

      if (isVisibleRef.current) {
        setAnchor(nextAnchor);
        return;
      }

      showTimerRef.current = window.setTimeout(() => {
        showTimerRef.current = null;
        isVisibleRef.current = true;
        setAnchor(nextAnchor);
      }, SHOW_DELAY_MS);
    },
    [clearPreview, clearTimers, panelRef],
  );

  const scheduleHide = useCallback(() => {
    if (showTimerRef.current !== null) {
      window.clearTimeout(showTimerRef.current);
      showTimerRef.current = null;
    }

    if (!isVisibleRef.current) {
      return;
    }

    if (hideTimerRef.current !== null) {
      window.clearTimeout(hideTimerRef.current);
    }

    hideTimerRef.current = window.setTimeout(() => {
      hideTimerRef.current = null;
      isVisibleRef.current = false;
      setAnchor(null);
      setClampedTop(null);
    }, HIDE_DELAY_MS);
  }, []);

  // 根据浮卡实际高度夹逼 top，防止靠近底部条目或封面回退隐藏时溢出视口
  useLayoutEffect(() => {
    if (!anchor) {
      return;
    }

    const cardHeight = previewRef.current?.offsetHeight ?? 180;
    const maxTop = Math.max(
      VIEWPORT_MARGIN_PX,
      window.innerHeight - cardHeight - VIEWPORT_MARGIN_PX,
    );
    const nextTop = Math.min(
      Math.max(anchor.anchorTop, VIEWPORT_MARGIN_PX),
      maxTop,
    );
    setClampedTop(nextTop);
  }, [anchor, layoutKey]);

  const previewStyle: React.CSSProperties | undefined = anchor
    ? {
        top: `${clampedTop ?? anchor.anchorTop}px`,
        right: `${anchor.rightOffset}px`,
        maxWidth: `${anchor.maxWidth}px`,
      }
    : undefined;

  return {
    previewContent: anchor?.content ?? null,
    previewRef,
    previewStyle,
    showPreview,
    scheduleHide,
    clearPreview,
  };
}
