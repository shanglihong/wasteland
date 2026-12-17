import { isSafeHttpUrl } from '@/shared/api';
import { replaceSearchQueryPlaceholder } from '@/shared/config';
import {
  QUICK_LINK_NAME_MAX_LENGTH,
  QUICK_LINK_URL_MAX_LENGTH,
} from '@/entities/quick-link';
import {
  SEARCH_ENGINE_NAME_MAX_LENGTH,
  SEARCH_ENGINE_PLACEHOLDER_MAX_LENGTH,
  SEARCH_ENGINE_URL_MAX_LENGTH,
  SEARCH_QUERY_PLACEHOLDER,
} from '@/entities/search-engine';

const CONTROL_CHAR_PATTERN = /[\u0000-\u001F\u007F-\u009F]/;
const WHITESPACE_PATTERN = /\s/;
const utf8Encoder = new TextEncoder();

function countChars(value: string): number {
  return Array.from(value).length;
}

function countUtf8Bytes(value: string): number {
  return utf8Encoder.encode(value).length;
}

function exceedsTextLimit(
  value: string,
  maxChars: number,
  maxBytes: number = maxChars * 4,
): boolean {
  return countChars(value) > maxChars || countUtf8Bytes(value) > maxBytes;
}

function hasControlChar(value: string): boolean {
  return CONTROL_CHAR_PATTERN.test(value);
}

function hasWhitespaceOrControl(value: string): boolean {
  return WHITESPACE_PATTERN.test(value) || CONTROL_CHAR_PATTERN.test(value);
}

export function normalizeHttpUrlInput(raw: string): string {
  const trimmed = raw.trim();
  if (!trimmed) {
    return '';
  }
  if (/^[a-zA-Z][a-zA-Z\d+\-.]*:\/\//.test(trimmed)) {
    return trimmed;
  }
  if (!/\s/.test(trimmed) && /^[^/:?#]+\.[^/?#]+/.test(trimmed)) {
    return `https://${trimmed}`;
  }
  return trimmed;
}

export interface QuickLinkDraft {
  name: string;
  url: string;
}

export type QuickLinkValidationResult =
  | {
      valid: true;
      value: QuickLinkDraft;
    }
  | {
      valid: false;
      field: 'name' | 'url';
      message: string;
    };

export function validateQuickLinkDraft(
  draft: QuickLinkDraft,
): QuickLinkValidationResult {
  const name = draft.name.trim();
  if (!name) {
    return { valid: false, field: 'name', message: '请输入网站名称' };
  }
  if (exceedsTextLimit(name, QUICK_LINK_NAME_MAX_LENGTH)) {
    return {
      valid: false,
      field: 'name',
      message: `网站名称最多 ${QUICK_LINK_NAME_MAX_LENGTH} 个字符`,
    };
  }
  if (hasControlChar(name)) {
    return { valid: false, field: 'name', message: '网站名称包含非法字符' };
  }

  const normalizedUrl = normalizeHttpUrlInput(draft.url);
  if (!normalizedUrl) {
    return { valid: false, field: 'url', message: '请输入网站链接' };
  }
  if (
    exceedsTextLimit(
      normalizedUrl,
      QUICK_LINK_URL_MAX_LENGTH,
      QUICK_LINK_URL_MAX_LENGTH,
    )
  ) {
    return {
      valid: false,
      field: 'url',
      message: `链接长度不能超过 ${QUICK_LINK_URL_MAX_LENGTH} 字节`,
    };
  }
  if (
    hasWhitespaceOrControl(normalizedUrl) ||
    !isSafeHttpUrl(normalizedUrl)
  ) {
    return {
      valid: false,
      field: 'url',
      message: '请输入有效的 http:// 或 https:// 网址（不能包含空格）',
    };
  }

  return {
    valid: true,
    value: {
      name,
      url: normalizedUrl,
    },
  };
}

export interface SearchEngineDraft {
  name: string;
  searchUrlTemplate: string;
  placeholder: string;
}

export type SearchEngineValidationResult =
  | {
      valid: true;
      value: SearchEngineDraft;
    }
  | {
      valid: false;
      field: 'name' | 'searchUrlTemplate' | 'placeholder';
      message: string;
    };

export function validateSearchEngineDraft(
  draft: SearchEngineDraft,
): SearchEngineValidationResult {
  const name = draft.name.trim();
  if (!name) {
    return { valid: false, field: 'name', message: '请输入搜索引擎名称' };
  }
  if (exceedsTextLimit(name, SEARCH_ENGINE_NAME_MAX_LENGTH)) {
    return {
      valid: false,
      field: 'name',
      message: `搜索引擎名称最多 ${SEARCH_ENGINE_NAME_MAX_LENGTH} 个字符`,
    };
  }
  if (hasControlChar(name)) {
    return {
      valid: false,
      field: 'name',
      message: '搜索引擎名称包含非法字符',
    };
  }

  const normalizedTemplate = normalizeHttpUrlInput(draft.searchUrlTemplate);
  if (!normalizedTemplate) {
    return {
      valid: false,
      field: 'searchUrlTemplate',
      message: '请输入搜索链接模板',
    };
  }
  if (
    exceedsTextLimit(
      normalizedTemplate,
      SEARCH_ENGINE_URL_MAX_LENGTH,
      SEARCH_ENGINE_URL_MAX_LENGTH,
    )
  ) {
    return {
      valid: false,
      field: 'searchUrlTemplate',
      message: `搜索链接长度不能超过 ${SEARCH_ENGINE_URL_MAX_LENGTH} 字节`,
    };
  }
  if (hasWhitespaceOrControl(normalizedTemplate)) {
    return {
      valid: false,
      field: 'searchUrlTemplate',
      message: '搜索链接不能包含空格或非法字符',
    };
  }
  if (!normalizedTemplate.includes(SEARCH_QUERY_PLACEHOLDER)) {
    return {
      valid: false,
      field: 'searchUrlTemplate',
      message: `搜索链接必须包含 ${SEARCH_QUERY_PLACEHOLDER} 占位符`,
    };
  }

  const testUrl = replaceSearchQueryPlaceholder(
    normalizedTemplate,
    'wasteland',
  );
  if (!isSafeHttpUrl(testUrl)) {
    return {
      valid: false,
      field: 'searchUrlTemplate',
      message: '请输入有效的 http:// 或 https:// 搜索链接模板',
    };
  }

  const placeholder = draft.placeholder.trim();
  if (exceedsTextLimit(placeholder, SEARCH_ENGINE_PLACEHOLDER_MAX_LENGTH)) {
    return {
      valid: false,
      field: 'placeholder',
      message: `搜索提示语最多 ${SEARCH_ENGINE_PLACEHOLDER_MAX_LENGTH} 个字符`,
    };
  }
  if (hasControlChar(placeholder)) {
    return {
      valid: false,
      field: 'placeholder',
      message: '搜索提示语包含非法字符',
    };
  }

  return {
    valid: true,
    value: {
      name,
      searchUrlTemplate: normalizedTemplate,
      placeholder,
    },
  };
}
