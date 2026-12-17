export const WEREAD_KEY_PREFIX = 'wrk-';

const MIN_WEREAD_KEY_LENGTH = 8;
const MAX_WEREAD_KEY_LENGTH = 256;
const INVALID_KEY_CHAR_PATTERN = /[\s\u0000-\u001F\u007F-\u009F]/;
const utf8Encoder = new TextEncoder();

export type WeReadKeyValidationResult =
  | {
      valid: true;
      normalizedKey: string;
    }
  | {
      valid: false;
      message: string;
    };

export function validateWeReadKey(raw: string): WeReadKeyValidationResult {
  const normalizedKey = raw.trim();
  if (!normalizedKey) {
    return {
      valid: false,
      message: '请输入微信读书密钥',
    };
  }

  if (INVALID_KEY_CHAR_PATTERN.test(normalizedKey)) {
    return {
      valid: false,
      message: '密钥不能包含空格、换行符或非法字符',
    };
  }

  if (!normalizedKey.startsWith(WEREAD_KEY_PREFIX)) {
    return {
      valid: false,
      message: `密钥需以 ${WEREAD_KEY_PREFIX} 开头，请从微信读书 Skill 页面复制`,
    };
  }

  const charLength = Array.from(normalizedKey).length;
  const byteLength = utf8Encoder.encode(normalizedKey).length;

  if (charLength < MIN_WEREAD_KEY_LENGTH || byteLength < MIN_WEREAD_KEY_LENGTH) {
    return {
      valid: false,
      message: '密钥长度不足，请确认是否完整复制',
    };
  }

  if (charLength > MAX_WEREAD_KEY_LENGTH || byteLength > MAX_WEREAD_KEY_LENGTH) {
    return {
      valid: false,
      message: '密钥长度超出限制，请确认未粘贴多余内容',
    };
  }

  return {
    valid: true,
    normalizedKey,
  };
}
