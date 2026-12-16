export function isEditableElement(element: Element | null): boolean {
  if (!(element instanceof HTMLElement)) {
    return false;
  }
  const tagName = element.tagName;
  return (
    tagName === 'INPUT' ||
    tagName === 'TEXTAREA' ||
    tagName === 'SELECT' ||
    element.isContentEditable
  );
}

export function supportsHoverPointer(): boolean {
  if (typeof window === 'undefined' || !window.matchMedia) {
    return true;
  }
  return window.matchMedia('(hover: hover)').matches;
}

export type TabListOrientation = 'horizontal' | 'vertical' | 'both';

export function getNextTabIndex(
  key: string,
  currentIndex: number,
  total: number,
  orientation: TabListOrientation = 'horizontal',
): number | null {
  if (total <= 1) {
    return null;
  }
  const allowHorizontal =
    orientation === 'horizontal' || orientation === 'both';
  const allowVertical = orientation === 'vertical' || orientation === 'both';

  if (
    (allowHorizontal && key === 'ArrowRight') ||
    (allowVertical && key === 'ArrowDown')
  ) {
    return (currentIndex + 1) % total;
  }
  if (
    (allowHorizontal && key === 'ArrowLeft') ||
    (allowVertical && key === 'ArrowUp')
  ) {
    return (currentIndex - 1 + total) % total;
  }
  if (key === 'Home') {
    return 0;
  }
  if (key === 'End') {
    return total - 1;
  }
  return null;
}
