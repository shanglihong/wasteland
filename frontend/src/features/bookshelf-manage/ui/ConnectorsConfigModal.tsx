import React, { useEffect, useId, useRef, useState } from 'react';
import { useSelector } from 'react-redux';
import { getNextTabIndex } from '@/shared/lib';
import {
  ExportIcon,
  ExternalLinkIcon,
  ImportIcon,
  Modal,
  toast,
} from '@/shared/ui';
import {
  DEFAULT_WEREAD_FALLBACK_FOLDER,
  NOTE_TYPE_LABELS,
  saveWeReadImportConfig,
  useReadingConnectors,
} from '@/entities/bookshelf';
import { selectIsWeReadBound } from '@/entities/user';
import './ConnectorsConfigModal.css';

export interface ConnectorsConfigModalProps {
  isOpen: boolean;
  onClose: () => void;
  onOpenWeReadSettings: () => void;
}

type ConnectorTabId = 'import' | 'export';

interface TabMeta {
  id: ConnectorTabId;
  label: string;
  badge?: string;
}

const CONNECTOR_TABS: readonly TabMeta[] = [
  { id: 'import', label: '从微信读书导入' },
  { id: 'export', label: '导出到飞书', badge: '规划中' },
];

export const ConnectorsConfigModal: React.FC<ConnectorsConfigModalProps> = ({
  isOpen,
  onClose,
  onOpenWeReadSettings,
}) => {
  const connectors = useReadingConnectors();
  const isWeReadBound = useSelector(selectIsWeReadBound);

  const idPrefix = useId();
  const switchLabelId = `${idPrefix}-import-switch-label`;
  const switchDescId = `${idPrefix}-import-switch-desc`;
  const tabRefs = useRef<Array<HTMLButtonElement | null>>([]);

  const [activeTab, setActiveTab] = useState<ConnectorTabId>('import');
  const [importEnabled, setImportEnabled] = useState(
    connectors.wereadImport.enabled,
  );

  useEffect(() => {
    if (isOpen) {
      setActiveTab('import');
    }
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) {
      return;
    }
    setImportEnabled(connectors.wereadImport.enabled);
  }, [isOpen, connectors.wereadImport.enabled]);

  const handleTabKeyDown = (
    event: React.KeyboardEvent<HTMLButtonElement>,
    index: number,
  ) => {
    const nextIndex = getNextTabIndex(
      event.key,
      index,
      CONNECTOR_TABS.length,
      'horizontal',
    );
    if (nextIndex === null) {
      return;
    }
    event.preventDefault();
    const nextTab = CONNECTOR_TABS[nextIndex];
    if (nextTab) {
      setActiveTab(nextTab.id);
      tabRefs.current[nextIndex]?.focus();
    }
  };

  const effectiveImportEnabled = isWeReadBound && importEnabled;
  const hasChanges =
    isWeReadBound && importEnabled !== connectors.wereadImport.enabled;

  const handleSave = () => {
    saveWeReadImportConfig({ enabled: importEnabled });
    toast.success(
      importEnabled ? '已开启微信读书笔记导入' : '已关闭微信读书笔记导入',
    );
    onClose();
  };

  const handleOpenWeRead = () => {
    onClose();
    onOpenWeReadSettings();
  };

  const highlightLabel =
    NOTE_TYPE_LABELS[connectors.wereadImport.highlightDefaultType] ?? '金句收藏';
  const thoughtLabel =
    NOTE_TYPE_LABELS[connectors.wereadImport.thoughtDefaultType] ?? '洞见时刻';

  return (
    <Modal
      isOpen={isOpen}
      size="lg"
      title="连接器"
      subtitle="管理阅读笔记的导入与导出"
      closeLabel="关闭连接器配置弹窗"
      onClose={onClose}
      footer={
        activeTab === 'import' ? (
          <>
            <span className="connectors-modal-footer-note">
              仅对书架中的在读书籍生效
            </span>

            <div className="ui-modal-footer-actions">
              <button
                type="button"
                className="ui-modal-btn ui-modal-btn--ghost"
                onClick={onClose}
              >
                取消
              </button>
              <button
                type="button"
                className="ui-modal-btn ui-modal-btn--primary"
                disabled={!hasChanges}
                onClick={handleSave}
              >
                保存
              </button>
            </div>
          </>
        ) : (
          <>
            <span className="connectors-modal-footer-note">
              飞书导出功能规划中
            </span>
            <div className="ui-modal-footer-actions">
              <button
                type="button"
                className="ui-modal-btn ui-modal-btn--primary"
                onClick={onClose}
              >
                知道了
              </button>
            </div>
          </>
        )
      }
    >
      <div className="connectors-modal">
        <div
          className="connectors-tabs"
          role="tablist"
          aria-label="连接器类型"
        >
          {CONNECTOR_TABS.map((tab, index) => {
            const selected = activeTab === tab.id;
            return (
              <button
                key={tab.id}
                ref={(node) => {
                  tabRefs.current[index] = node;
                }}
                type="button"
                role="tab"
                aria-selected={selected}
                tabIndex={selected ? 0 : -1}
                className={`connectors-tab${selected ? ' is-active' : ''}`}
                onClick={() => setActiveTab(tab.id)}
                onKeyDown={(event) => handleTabKeyDown(event, index)}
              >
                {tab.id === 'import' ? (
                  <ImportIcon className="connectors-tab-icon" />
                ) : (
                  <ExportIcon className="connectors-tab-icon" />
                )}
                <span>{tab.label}</span>
                {tab.badge && (
                  <span className="connectors-tab-badge">{tab.badge}</span>
                )}
              </button>
            );
          })}
        </div>

        {activeTab === 'import' ? (
          <div
            className="connectors-panel"
            role="tabpanel"
            aria-label="微信读书导入规则"
          >
            {!isWeReadBound && (
              <section
                className="connectors-status-card"
                aria-label="微信读书未绑定提示"
              >
                <div className="connectors-status-main">
                  <div className="connectors-status-head">
                    <span className="connectors-status-dot" aria-hidden="true" />
                    <span className="connectors-status-title">未绑定微信读书</span>
                  </div>
                  <p className="connectors-status-desc">
                    绑定密钥后即可自动同步在读书籍的划线与想法。
                  </p>
                </div>

                <button
                  type="button"
                  className="connectors-link-btn"
                  onClick={handleOpenWeRead}
                >
                  <span>去绑定</span>
                  <ExternalLinkIcon className="connectors-link-icon" />
                </button>
              </section>
            )}

            <section
              className="connectors-switch-card"
              aria-label="微信读书导入开关"
            >
              <div className="connectors-switch-leading">
                <span className="connectors-switch-icon-box" aria-hidden="true">
                  <ImportIcon className="connectors-switch-icon" />
                </span>
                <div className="connectors-switch-info">
                  <span id={switchLabelId} className="connectors-switch-title">
                    自动同步微信读书笔记
                  </span>
                  <p id={switchDescId} className="connectors-switch-desc">
                    {isWeReadBound
                      ? '自动把书架里「在读」书籍的划线和想法，同步到本书碎片目录。'
                      : '绑定微信读书密钥后可开启。'}
                  </p>
                </div>
              </div>

              <button
                type="button"
                role="switch"
                aria-checked={effectiveImportEnabled}
                aria-labelledby={switchLabelId}
                aria-describedby={switchDescId}
                disabled={!isWeReadBound}
                className={`connectors-switch${effectiveImportEnabled ? ' is-checked' : ''}`}
                onClick={() => setImportEnabled((prev) => !prev)}
              >
                <span className="connectors-switch-thumb" aria-hidden="true" />
              </button>
            </section>

            <section
              className="connectors-rules-card"
              aria-label="导入规则说明"
            >
              <h3 className="connectors-rules-title">导入规则</h3>
              <dl className="connectors-rules-list">
                <div className="connectors-rule-item">
                  <dt className="connectors-rule-label">只同步在读</dt>
                  <dd className="connectors-rule-value">
                    只拉取「在读」状态的书，读完的书不再变动
                  </dd>
                </div>
                <div className="connectors-rule-item">
                  <dt className="connectors-rule-label">按章节归类</dt>
                  <dd className="connectors-rule-value">
                    按原书章节自动建目录，没有章节的放到「{DEFAULT_WEREAD_FALLBACK_FOLDER}」
                  </dd>
                </div>
                <div className="connectors-rule-item">
                  <dt className="connectors-rule-label">自动分类</dt>
                  <dd className="connectors-rule-value">
                    纯划线记为「{highlightLabel}」，写过想法的记为「{thoughtLabel}」（不重复记划线）
                  </dd>
                </div>
                <div className="connectors-rule-item">
                  <dt className="connectors-rule-label">不乱改笔记</dt>
                  <dd className="connectors-rule-value">
                    只新增不重复，删掉的不会再回来，你改过的内容不会被覆盖
                  </dd>
                </div>
              </dl>
            </section>
          </div>
        ) : (
          <div
            className="connectors-panel"
            role="tabpanel"
            aria-label="飞书文档导出规划"
          >
            <section className="connectors-placeholder-card">
              <span
                className="connectors-placeholder-icon-box"
                aria-hidden="true"
              >
                <ExportIcon className="connectors-placeholder-icon" />
              </span>
              <div className="connectors-placeholder-body">
                <div className="connectors-placeholder-head">
                  <h3 className="connectors-placeholder-title">
                    导出笔记到飞书文档
                  </h3>
                  <span className="connectors-placeholder-tag">规划中</span>
                </div>
                <p className="connectors-placeholder-desc">
                  后续可一键把阅读目标、核心概念、思维导图和碎片笔记，自动整理并追加到飞书文档。
                </p>
              </div>
            </section>
          </div>
        )}
      </div>
    </Modal>
  );
};
