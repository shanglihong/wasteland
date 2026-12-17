import React, { useId, useRef } from 'react';
import { useSelector } from 'react-redux';
import { Link, useOutletContext, useSearchParams } from 'react-router-dom';
import { getNextTabIndex } from '@/shared/lib';
import {
  selectCurrentUser,
  selectHasCustomQuickLinks,
  selectHasCustomSearchEngines,
  selectIsWeReadBound,
} from '@/entities/user';
import {
  QuickLinksSettingsPanel,
  SearchEnginesSettingsPanel,
} from '@/features/preferences';
import { WeReadBindingPanel } from '@/features/weread-binding';
import {
  DEFAULT_SETTINGS_SECTION,
  SETTINGS_NAV_GROUPS,
  SETTINGS_SECTIONS,
  isSettingsSectionId,
  type SettingsSectionId,
} from '../config/sections';
import { AccountSettingsPanel } from './AccountSettingsPanel';
import './SettingsPage.css';

interface SettingsOutletContext {
  isSessionReady?: boolean;
}

const BackToHomeLink: React.FC = () => (
  <Link to="/" className="settings-back-link">
    <svg
      className="settings-back-icon"
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <path
        d="M15 6L9 12L15 18"
        stroke="currentColor"
        strokeWidth="1.7"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
    <span>返回首页</span>
  </Link>
);

const SectionNavIcon: React.FC<{ sectionId: SettingsSectionId }> = ({
  sectionId,
}) => {
  if (sectionId === 'account') {
    return (
      <svg
        className="settings-nav-icon"
        width="16"
        height="16"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <circle
          cx="12"
          cy="8.5"
          r="3.4"
          stroke="currentColor"
          strokeWidth="1.6"
        />
        <path
          d="M5.5 19.2C6.45 16.2 8.95 14.6 12 14.6C15.05 14.6 17.55 16.2 18.5 19.2"
          stroke="currentColor"
          strokeWidth="1.6"
          strokeLinecap="round"
        />
      </svg>
    );
  }

  if (sectionId === 'weread') {
    return (
      <svg
        className="settings-nav-icon"
        width="16"
        height="16"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <path
          d="M4.5 6.2C6.8 6.2 9.4 6.85 12 8.2C14.6 6.85 17.2 6.2 19.5 6.2V17.4C17.2 17.4 14.6 18.02 12 19.3C9.4 18.02 6.8 17.4 4.5 17.4V6.2Z"
          stroke="currentColor"
          strokeWidth="1.6"
          strokeLinejoin="round"
        />
        <path
          d="M12 8.2V19.2"
          stroke="currentColor"
          strokeWidth="1.5"
          strokeLinecap="round"
        />
      </svg>
    );
  }

  if (sectionId === 'search-engines') {
    return (
      <svg
        className="settings-nav-icon"
        width="16"
        height="16"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <circle
          cx="11"
          cy="11"
          r="6.5"
          stroke="currentColor"
          strokeWidth="1.6"
        />
        <path
          d="M16 16L20 20"
          stroke="currentColor"
          strokeWidth="1.6"
          strokeLinecap="round"
        />
      </svg>
    );
  }

  return (
    <svg
      className="settings-nav-icon"
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <rect
        x="3.5"
        y="3.5"
        width="7"
        height="7"
        rx="1.8"
        stroke="currentColor"
        strokeWidth="1.6"
      />
      <rect
        x="13.5"
        y="3.5"
        width="7"
        height="7"
        rx="1.8"
        stroke="currentColor"
        strokeWidth="1.6"
      />
      <rect
        x="3.5"
        y="13.5"
        width="7"
        height="7"
        rx="1.8"
        stroke="currentColor"
        strokeWidth="1.6"
      />
      <path
        d="M17 13.75V20.25M13.75 17H20.25"
        stroke="currentColor"
        strokeWidth="1.6"
        strokeLinecap="round"
      />
    </svg>
  );
};

export const SettingsPage: React.FC = () => {
  const outletContext = useOutletContext<SettingsOutletContext | null>();
  const isSessionReady = outletContext?.isSessionReady ?? true;

  const currentUser = useSelector(selectCurrentUser);
  const isWeReadBound = useSelector(selectIsWeReadBound);
  const hasCustomSearchEngines = useSelector(selectHasCustomSearchEngines);
  const hasCustomQuickLinks = useSelector(selectHasCustomQuickLinks);

  const [searchParams, setSearchParams] = useSearchParams();
  const tabParam = searchParams.get('tab');
  const activeSection: SettingsSectionId = isSettingsSectionId(tabParam)
    ? tabParam
    : DEFAULT_SETTINGS_SECTION;

  const tabIdPrefix = useId();
  const tabRefs = useRef<Array<HTMLButtonElement | null>>([]);

  const handleSelectSection = (sectionId: SettingsSectionId) => {
    if (sectionId === DEFAULT_SETTINGS_SECTION) {
      setSearchParams({}, { replace: true });
      return;
    }
    setSearchParams({ tab: sectionId }, { replace: true });
  };

  const handleTabKeyDown = (
    event: React.KeyboardEvent<HTMLButtonElement>,
    index: number,
  ) => {
    const nextIndex = getNextTabIndex(
      event.key,
      index,
      SETTINGS_SECTIONS.length,
      'both',
    );
    if (nextIndex === null) {
      return;
    }

    event.preventDefault();
    const nextSection = SETTINGS_SECTIONS[nextIndex];
    if (nextSection) {
      handleSelectSection(nextSection.id);
      tabRefs.current[nextIndex]?.focus();
    }
  };

  const currentSectionMeta =
    SETTINGS_SECTIONS.find((section) => section.id === activeSection) ??
    SETTINGS_SECTIONS[0];

  return (
    <main className="settings-page">
      <div className="settings-container">
        <header className="settings-header">
          <BackToHomeLink />
          <h1 className="settings-title">设置</h1>
        </header>

        {!currentUser ? (
          <section
            className="settings-surface-card settings-empty-card"
            aria-live="polite"
          >
            {!isSessionReady ? (
              <p className="settings-empty-desc">正在加载账号信息...</p>
            ) : (
              <>
                <p className="settings-empty-desc">
                  请先登录账号，即可查看账号资料并管理微信读书密钥、搜索引擎与快捷入口配置。
                </p>
                <Link to="/" className="settings-empty-action">
                  返回首页登录
                </Link>
              </>
            )}
          </section>
        ) : (
          <div className="settings-body">
            <aside className="settings-sidebar" aria-label="设置导航">
              <div
                className="settings-nav"
                role="tablist"
                aria-orientation="vertical"
                aria-label="设置分类"
              >
                {SETTINGS_NAV_GROUPS.map((group) => (
                  <div
                    key={group.id}
                    className="settings-nav-group"
                    role="presentation"
                  >
                    <div
                      className="settings-nav-group-label"
                      aria-hidden="true"
                    >
                      {group.label}
                    </div>
                    <div
                      className="settings-nav-group-items"
                      role="presentation"
                    >
                      {group.sections.map((section) => {
                        const selected = section.id === activeSection;
                        const tabId = `${tabIdPrefix}-tab-${section.id}`;
                        const panelId = `${tabIdPrefix}-panel-${section.id}`;
                        return (
                          <button
                            key={section.id}
                            ref={(node) => {
                              tabRefs.current[section.index] = node;
                            }}
                            id={tabId}
                            type="button"
                            role="tab"
                            aria-selected={selected}
                            aria-controls={panelId}
                            tabIndex={selected ? 0 : -1}
                            className={`settings-nav-item${selected ? ' is-active' : ''}`}
                            onClick={() => handleSelectSection(section.id)}
                            onKeyDown={(event) =>
                              handleTabKeyDown(event, section.index)
                            }
                          >
                            <SectionNavIcon sectionId={section.id} />
                            <span className="settings-nav-label">
                              {section.label}
                            </span>
                            {section.id === 'weread' && isWeReadBound && (
                              <span
                                className="settings-nav-dot"
                                aria-label="已绑定"
                                title="已绑定"
                              />
                            )}
                          </button>
                        );
                      })}
                    </div>
                  </div>
                ))}
              </div>
            </aside>

            <section
              id={`${tabIdPrefix}-panel-${activeSection}`}
              role="tabpanel"
              aria-labelledby={`${tabIdPrefix}-tab-${activeSection}`}
              className="settings-main"
            >
              <header className="settings-main-head">
                <div className="settings-main-title-row">
                  <h2 className="settings-main-title">
                    {currentSectionMeta.label}
                  </h2>
                  {activeSection === 'weread' && (
                    <span
                      className={`settings-status-pill${isWeReadBound ? ' is-bound' : ''}`}
                    >
                      {isWeReadBound && (
                        <span
                          className="settings-status-dot"
                          aria-hidden="true"
                        />
                      )}
                      {isWeReadBound ? '已绑定' : '未绑定'}
                    </span>
                  )}
                  {activeSection === 'search-engines' &&
                    hasCustomSearchEngines && (
                      <span className="settings-status-pill">已自定义</span>
                    )}
                  {activeSection === 'quick-links' && hasCustomQuickLinks && (
                    <span className="settings-status-pill">已自定义</span>
                  )}
                </div>
                <p className="settings-main-desc">
                  {currentSectionMeta.description}
                </p>
              </header>

              <div className="settings-main-body">
                {activeSection === 'account' && (
                  <AccountSettingsPanel user={currentUser} />
                )}

                {activeSection === 'weread' && (
                  <div className="settings-surface-card">
                    <WeReadBindingPanel />
                  </div>
                )}

                {activeSection === 'search-engines' && (
                  <div className="settings-surface-card">
                    <SearchEnginesSettingsPanel />
                  </div>
                )}

                {activeSection === 'quick-links' && (
                  <div className="settings-surface-card">
                    <QuickLinksSettingsPanel />
                  </div>
                )}
              </div>
            </section>
          </div>
        )}
      </div>
    </main>
  );
};
