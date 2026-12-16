import React, { useEffect, useId, useRef, useState } from 'react';
import { WEREAD_SKILL_KEY_URL } from '@/shared/config';
import { formatSnapshotUpdatedAt } from '@/shared/lib';
import { WEREAD_KEY_PREFIX } from '../lib/keyFormat';
import { useWeReadBinding } from '../model/useWeReadBinding';
import './WeReadBindingPanel.css';

interface InlineNotice {
  tone: 'success' | 'info' | 'error';
  message: string;
}

const NOTICE_DURATION_MS = 3200;

const ExternalLinkIcon: React.FC = () => (
  <svg
    width="13"
    height="13"
    viewBox="0 0 16 16"
    fill="none"
    aria-hidden="true"
  >
    <path
      d="M5.5 10.5L11 5M11 5H6.5M11 5V9.5"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
  </svg>
);

export const WeReadBindingPanel: React.FC = () => {
  const { binding, isSubmitting, bindKey, unbindKey } = useWeReadBinding();

  const [keyInput, setKeyInput] = useState('');
  const [showKey, setShowKey] = useState(false);
  const [isEditing, setIsEditing] = useState(false);
  const [confirmUnbind, setConfirmUnbind] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [notice, setNotice] = useState<InlineNotice | null>(null);

  const inputId = useId();
  const errorId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const isMountedRef = useRef(true);

  const showForm = !binding.bound || isEditing;

  useEffect(() => {
    isMountedRef.current = true;
    return () => {
      isMountedRef.current = false;
    };
  }, []);

  useEffect(() => {
    if (!notice) {
      return;
    }
    const timerId = window.setTimeout(() => {
      setNotice(null);
    }, NOTICE_DURATION_MS);
    return () => {
      window.clearTimeout(timerId);
    };
  }, [notice]);

  useEffect(() => {
    if (!binding.bound) {
      setIsEditing(false);
      setConfirmUnbind(false);
    }
  }, [binding.bound]);

  useEffect(() => {
    if (isEditing) {
      inputRef.current?.focus();
    }
  }, [isEditing]);

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (isSubmitting) {
      return;
    }

    const result = await bindKey(keyInput);
    if (!isMountedRef.current) {
      return;
    }
    if (!result.ok) {
      setErrorMessage(result.message);
      inputRef.current?.focus();
      return;
    }

    setKeyInput('');
    setShowKey(false);
    setIsEditing(false);
    setConfirmUnbind(false);
    setErrorMessage(null);
    setNotice({
      tone: 'success',
      message: result.updated
        ? '微信读书密钥已更新，阅读进度每小时定时同步一次，稍后将自动更新'
        : '绑定成功，左上角已开启阅读进度入口，进度每小时定时同步一次',
    });
  };

  const handleStartEdit = () => {
    setIsEditing(true);
    setConfirmUnbind(false);
    setErrorMessage(null);
    setNotice(null);
    setKeyInput('');
    setShowKey(false);
  };

  const handleCancelEdit = () => {
    setIsEditing(false);
    setKeyInput('');
    setShowKey(false);
    setErrorMessage(null);
  };

  const handleConfirmUnbind = async () => {
    if (isSubmitting) {
      return;
    }

    const result = await unbindKey();
    if (!isMountedRef.current) {
      return;
    }
    if (!result.ok) {
      setConfirmUnbind(false);
      setNotice({
        tone: 'error',
        message: result.message,
      });
      return;
    }

    setConfirmUnbind(false);
    setIsEditing(false);
    setKeyInput('');
    setShowKey(false);
    setErrorMessage(null);
    setNotice({
      tone: 'info',
      message: '已解除微信读书绑定，阅读进度入口已隐藏',
    });
  };

  const updatedLabel = binding.updatedAt
    ? formatSnapshotUpdatedAt(binding.updatedAt)
    : undefined;

  return (
    <div className="weread-binding-panel">
      {binding.bound && !isEditing && (
        <div className="weread-binding-section">
          <div className="weread-binding-label-row">
            <span className="weread-binding-label">当前密钥</span>
            {updatedLabel && (
              <span className="weread-binding-meta">{updatedLabel}</span>
            )}
          </div>
          <div className="weread-binding-key-mask" title="已脱敏展示">
            {binding.keyMask || `${WEREAD_KEY_PREFIX}••••••••`}
          </div>

          <div className="weread-binding-actions">
            {confirmUnbind ? (
              <>
                <span className="weread-binding-confirm-text">
                  解绑后将隐藏阅读进度，确认继续？
                </span>
                <div className="weread-binding-action-group">
                  <button
                    type="button"
                    className="weread-binding-btn weread-binding-btn--ghost"
                    onClick={() => setConfirmUnbind(false)}
                    disabled={isSubmitting}
                  >
                    取消
                  </button>
                  <button
                    type="button"
                    className="weread-binding-btn weread-binding-btn--danger"
                    onClick={handleConfirmUnbind}
                    disabled={isSubmitting}
                  >
                    {isSubmitting ? '解绑中...' : '确认解绑'}
                  </button>
                </div>
              </>
            ) : (
              <>
                <div className="weread-binding-action-group">
                  <button
                    type="button"
                    className="weread-binding-btn weread-binding-btn--secondary"
                    onClick={handleStartEdit}
                    disabled={isSubmitting}
                  >
                    更换密钥
                  </button>
                  <button
                    type="button"
                    className="weread-binding-btn weread-binding-btn--danger-ghost"
                    onClick={() => {
                      setConfirmUnbind(true);
                      setNotice(null);
                    }}
                    disabled={isSubmitting}
                  >
                    解除绑定
                  </button>
                </div>
                <a
                  href={WEREAD_SKILL_KEY_URL}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="weread-binding-link"
                >
                  <span>获取密钥</span>
                  <ExternalLinkIcon />
                </a>
              </>
            )}
          </div>
        </div>
      )}

      {showForm && (
        <form
          className="weread-binding-section"
          onSubmit={handleSubmit}
          noValidate
        >
          <div className="weread-binding-label-row">
            <label htmlFor={inputId} className="weread-binding-label">
              {binding.bound ? '新微信读书密钥' : '微信读书密钥'}
            </label>
            <a
              href={WEREAD_SKILL_KEY_URL}
              target="_blank"
              rel="noopener noreferrer"
              className="weread-binding-link"
            >
              <span>前往获取密钥</span>
              <ExternalLinkIcon />
            </a>
          </div>

          <div
            className={`weread-binding-input-wrap${errorMessage ? ' is-invalid' : ''}`}
          >
            <input
              ref={inputRef}
              id={inputId}
              type={showKey ? 'text' : 'password'}
              value={keyInput}
              onChange={(event) => {
                setKeyInput(event.target.value);
                if (errorMessage) {
                  setErrorMessage(null);
                }
              }}
              placeholder={`粘贴 ${WEREAD_KEY_PREFIX} 开头的密钥`}
              autoComplete="off"
              spellCheck={false}
              disabled={isSubmitting}
              aria-invalid={Boolean(errorMessage)}
              aria-describedby={errorMessage ? errorId : undefined}
              className="weread-binding-input"
            />
            <button
              type="button"
              className="weread-binding-eye-btn"
              onClick={() => setShowKey((prev) => !prev)}
              disabled={isSubmitting}
              aria-label={showKey ? '隐藏密钥' : '显示密钥'}
              title={showKey ? '隐藏密钥' : '显示密钥'}
            >
              {showKey ? (
                <svg
                  width="16"
                  height="16"
                  viewBox="0 0 24 24"
                  fill="none"
                  aria-hidden="true"
                >
                  <path
                    d="M3 3L21 21M10.58 10.58A2 2 0 0013.42 13.42M9.88 5.09A9.77 9.77 0 0112 4.86C16.5 4.86 20.27 7.61 21.5 12C21.05 13.59 20.17 15 18.96 16.12M6.53 6.53C4.63 7.82 3.23 9.73 2.5 12C3.73 16.39 7.5 19.14 12 19.14C13.76 19.14 15.42 18.67 16.86 17.85"
                    stroke="currentColor"
                    strokeWidth="1.6"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
              ) : (
                <svg
                  width="16"
                  height="16"
                  viewBox="0 0 24 24"
                  fill="none"
                  aria-hidden="true"
                >
                  <path
                    d="M2.5 12C3.73 7.61 7.5 4.86 12 4.86C16.5 4.86 20.27 7.61 21.5 12C20.27 16.39 16.5 19.14 12 19.14C7.5 19.14 3.73 16.39 2.5 12Z"
                    stroke="currentColor"
                    strokeWidth="1.6"
                    strokeLinejoin="round"
                  />
                  <circle
                    cx="12"
                    cy="12"
                    r="2.75"
                    stroke="currentColor"
                    strokeWidth="1.6"
                  />
                </svg>
              )}
            </button>
          </div>

          {errorMessage && (
            <p id={errorId} role="alert" className="weread-binding-error">
              {errorMessage}
            </p>
          )}

          <div className="weread-binding-actions">
            <div className="weread-binding-action-group">
              <button
                type="submit"
                className="weread-binding-btn weread-binding-btn--primary"
                disabled={isSubmitting}
              >
                {isSubmitting
                  ? binding.bound
                    ? '保存中...'
                    : '绑定中...'
                  : binding.bound
                    ? '保存新密钥'
                    : '保存并绑定'}
              </button>
              {binding.bound && (
                <button
                  type="button"
                  className="weread-binding-btn weread-binding-btn--ghost"
                  onClick={handleCancelEdit}
                  disabled={isSubmitting}
                >
                  取消
                </button>
              )}
            </div>
          </div>
        </form>
      )}

      {notice && (
        <div
          role={notice.tone === 'error' ? 'alert' : 'status'}
          aria-live={notice.tone === 'error' ? 'assertive' : 'polite'}
          className={`weread-binding-notice weread-binding-notice--${notice.tone}`}
        >
          {notice.message}
        </div>
      )}
    </div>
  );
};
