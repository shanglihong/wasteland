import React, { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { CheckIcon } from './Icons';
import './Select.css';

export type SelectSize = 'md' | 'sm';

export interface SelectOption {
  value: string;
  label: string;
  icon?: React.ReactNode;
}

export interface SelectProps {
  value: string;
  options: readonly SelectOption[];
  onChange: (value: string) => void;
  size?: SelectSize;
  placeholder?: string;
  ariaLabel?: string;
  title?: string;
  className?: string;
}

interface MenuCoords {
  top?: number;
  bottom?: number;
  left: number;
  width: number;
  maxHeight: number;
}

const MENU_GAP_PX = 6;
const VIEWPORT_PADDING_PX = 12;
const PREFERRED_MAX_HEIGHT_PX = 240;

export const Select: React.FC<SelectProps> = ({
  value,
  options,
  onChange,
  size = 'md',
  placeholder = '请选择',
  ariaLabel,
  title,
  className = '',
}) => {
  const [isOpen, setIsOpen] = useState(false);
  const [coords, setCoords] = useState<MenuCoords | null>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const listboxId = useId();

  const selectedOption = options.find((opt) => opt.value === value);

  const updateMenuPosition = () => {
    const trigger = triggerRef.current;
    if (!trigger) {
      return;
    }
    const rect = trigger.getBoundingClientRect();
    const spaceBelow =
      window.innerHeight - rect.bottom - VIEWPORT_PADDING_PX - MENU_GAP_PX;
    const spaceAbove = rect.top - VIEWPORT_PADDING_PX - MENU_GAP_PX;
    const openUpward = spaceBelow < 160 && spaceAbove > spaceBelow;

    if (openUpward) {
      setCoords({
        bottom: window.innerHeight - rect.top + MENU_GAP_PX,
        left: rect.left,
        width: rect.width,
        maxHeight: Math.min(PREFERRED_MAX_HEIGHT_PX, Math.max(120, spaceAbove)),
      });
    } else {
      setCoords({
        top: rect.bottom + MENU_GAP_PX,
        left: rect.left,
        width: rect.width,
        maxHeight: Math.min(PREFERRED_MAX_HEIGHT_PX, Math.max(120, spaceBelow)),
      });
    }
  };

  useLayoutEffect(() => {
    if (!isOpen) {
      return;
    }
    updateMenuPosition();
  }, [isOpen, options.length]);

  useEffect(() => {
    if (!isOpen) {
      return;
    }
    const handlePointerDown = (event: MouseEvent) => {
      const target = event.target as Node;
      if (
        triggerRef.current?.contains(target) ||
        menuRef.current?.contains(target)
      ) {
        return;
      }
      setIsOpen(false);
    };

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.stopPropagation();
        event.preventDefault();
        setIsOpen(false);
        triggerRef.current?.focus();
      }
    };

    const handleViewportChange = () => {
      updateMenuPosition();
    };

    document.addEventListener('mousedown', handlePointerDown);
    window.addEventListener('keydown', handleKeyDown, true);
    window.addEventListener('resize', handleViewportChange);
    window.addEventListener('scroll', handleViewportChange, true);
    return () => {
      document.removeEventListener('mousedown', handlePointerDown);
      window.removeEventListener('keydown', handleKeyDown, true);
      window.removeEventListener('resize', handleViewportChange);
      window.removeEventListener('scroll', handleViewportChange, true);
    };
  }, [isOpen]);

  const handleSelect = (nextValue: string) => {
    onChange(nextValue);
    setIsOpen(false);
    triggerRef.current?.focus();
  };

  const isSmall = size === 'sm';

  return (
    <div
      className={`ui-select${isSmall ? ' ui-select--sm' : ''}${className ? ` ${className}` : ''}`}
    >
      <button
        ref={triggerRef}
        type="button"
        className={`ui-select-trigger${isOpen ? ' is-open' : ''}`}
        onClick={() => setIsOpen((prev) => !prev)}
        aria-haspopup="listbox"
        aria-expanded={isOpen}
        aria-controls={isOpen ? listboxId : undefined}
        aria-label={ariaLabel}
        title={title}
      >
        <span
          className={`ui-select-value${selectedOption ? '' : ' is-placeholder'}`}
        >
          {selectedOption?.icon && (
            <span className="ui-select-icon">{selectedOption.icon}</span>
          )}
          <span className="ui-select-label-text">
            {selectedOption ? selectedOption.label : placeholder}
          </span>
        </span>
        <svg
          className="ui-select-chevron"
          viewBox="0 0 24 24"
          fill="none"
          aria-hidden="true"
        >
          <path
            d="M6.5 9.5L12 15L17.5 9.5"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      </button>

      {isOpen &&
        coords &&
        typeof document !== 'undefined' &&
        createPortal(
          <div
            ref={menuRef}
            id={listboxId}
            role="listbox"
            className={`ui-select-menu${isSmall ? ' ui-select-menu--sm' : ''}`}
            style={{
              top: coords.top !== undefined ? `${coords.top}px` : undefined,
              bottom:
                coords.bottom !== undefined ? `${coords.bottom}px` : undefined,
              left: `${coords.left}px`,
              width: `${coords.width}px`,
              maxHeight: `${coords.maxHeight}px`,
            }}
          >
            {options.map((option) => {
              const isSelected = option.value === value;
              return (
                <button
                  key={option.value || '__empty__'}
                  type="button"
                  role="option"
                  aria-selected={isSelected}
                  className={`ui-select-option${isSelected ? ' is-selected' : ''}`}
                  onMouseDown={(event) => event.preventDefault()}
                  onClick={() => handleSelect(option.value)}
                >
                  <span className="ui-select-option-label">
                    {option.icon && (
                      <span className="ui-select-icon">{option.icon}</span>
                    )}
                    <span className="ui-select-label-text">{option.label}</span>
                  </span>
                  {isSelected && <CheckIcon className="ui-select-option-check" />}
                </button>
              );
            })}
          </div>,
          document.body,
        )}
    </div>
  );
};
