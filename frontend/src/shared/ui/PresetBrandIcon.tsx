import React, { useId } from 'react';

export interface PresetBrandIconProps {
  id: string;
  size?: number | string;
  fallback?: React.ReactNode;
}

function renderPresetBrandNodes(
  id: string,
  geminiGradientId: string,
): React.ReactNode {
  switch (id) {
    case 'bilibili':
      return (
        <>
          <path
            d="M8 4.8l2.2 2.4M16 4.8l-2.2 2.4"
            stroke="#FF85A2"
            strokeWidth="1.8"
            strokeLinecap="round"
          />
          <rect
            x="3.5"
            y="7.2"
            width="17"
            height="12"
            rx="3.4"
            fill="rgba(255, 133, 162, 0.16)"
            stroke="#FF85A2"
            strokeWidth="1.8"
          />
          <path
            d="M9.4 12.2v2M14.6 12.2v2"
            stroke="#FF85A2"
            strokeWidth="1.9"
            strokeLinecap="round"
          />
        </>
      );

    case 'yhdm':
      return (
        <>
          <g
            fill="rgba(253, 164, 175, 0.16)"
            stroke="#FDA4AF"
            strokeWidth="1.65"
            strokeLinejoin="round"
          >
            <path d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z" />
            <path
              d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z"
              transform="rotate(72 12 12)"
            />
            <path
              d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z"
              transform="rotate(144 12 12)"
            />
            <path
              d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z"
              transform="rotate(216 12 12)"
            />
            <path
              d="M12 3.2c1.7 1.5 2.4 4.1 1.1 6.2L12 10.9l-1.1-1.5C9.6 7.3 10.3 4.7 12 3.2Z"
              transform="rotate(288 12 12)"
            />
          </g>
          <circle cx="12" cy="12" r="1.5" fill="#FDA4AF" />
        </>
      );

    case 'weread':
      return (
        <>
          <path
            d="M4 6.5c2.6 0 5.4.7 8 2.2 2.6-1.5 5.4-2.2 8-2.2v11.2c-2.6 0-5.4.7-8 2.1-2.6-1.4-5.4-2.1-8-2.1V6.5Z"
            fill="rgba(125, 211, 252, 0.16)"
            stroke="#7DD3FC"
            strokeWidth="1.8"
            strokeLinejoin="round"
          />
          <path
            d="M12 8.7v11"
            stroke="#7DD3FC"
            strokeWidth="1.7"
            strokeLinecap="round"
          />
        </>
      );

    case 'feishu':
      return (
        <>
          <path
            d="M4.6 5.4 13.8 10 9.6 14.4 4.6 11.4V5.4Z"
            fill="rgba(45, 212, 191, 0.22)"
            stroke="#2DD4BF"
            strokeWidth="1.65"
            strokeLinejoin="round"
          />
          <path
            d="M19.4 6.2 9.6 14.4l4.1 4.2c3.2-1.4 5.7-4.8 5.7-9.6V6.2Z"
            fill="rgba(56, 189, 248, 0.2)"
            stroke="#38BDF8"
            strokeWidth="1.65"
            strokeLinejoin="round"
          />
        </>
      );

    case 'baidu':
      return (
        <g
          fill="rgba(147, 197, 253, 0.18)"
          stroke="#93C5FD"
          strokeWidth="1.6"
        >
          <ellipse
            cx="5.6"
            cy="11"
            rx="1.65"
            ry="2.35"
            transform="rotate(-18 5.6 11)"
          />
          <ellipse
            cx="9.4"
            cy="6.8"
            rx="1.75"
            ry="2.45"
            transform="rotate(-7 9.4 6.8)"
          />
          <ellipse
            cx="14.6"
            cy="6.8"
            rx="1.75"
            ry="2.45"
            transform="rotate(8 14.6 6.8)"
          />
          <ellipse
            cx="18.4"
            cy="11"
            rx="1.65"
            ry="2.35"
            transform="rotate(19 18.4 11)"
          />
          <path
            d="M12 11.4c-2.4 0-3.9 1.65-4.7 3.25-.8 1.5-.9 3.25.4 4.2 1.15.85 2.55.55 3.6.35.48-.1.92-.1 1.4 0 1.05.2 2.45.5 3.6-.35 1.3-.95 1.2-2.7.4-4.2-.8-1.6-2.3-3.25-4.7-3.25Z"
            strokeLinejoin="round"
          />
        </g>
      );

    case 'bing':
      return (
        <>
          <path
            d="M6.6 3.8l3.5 1.3v11.8l4.9-2.8-2.2-1.1-1.3-3.4 6.6 2.4v3.7L10.1 20.3l-3.5-2V3.8Z"
            fill="rgba(94, 234, 212, 0.16)"
            stroke="#5EEAD4"
            strokeWidth="1.75"
            strokeLinejoin="round"
          />
          <path
            d="M11.5 9.6l6.6 2.4v3.7l-3.1 1.8"
            stroke="#99F6E4"
            strokeWidth="1.5"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    case 'google':
      return (
        <>
          <circle cx="12" cy="12" r="7.2" fill="rgba(226, 232, 240, 0.08)" />
          <path
            d="M17.1 6.9A7.2 7.2 0 0 0 5.5 9"
            stroke="#FCA5A5"
            strokeWidth="2.2"
            strokeLinecap="round"
          />
          <path
            d="M5.5 9A7.2 7.2 0 0 0 5.5 15"
            stroke="#FDE047"
            strokeWidth="2.2"
            strokeLinecap="round"
          />
          <path
            d="M5.5 15A7.2 7.2 0 0 0 17.1 17.1"
            stroke="#86EFAC"
            strokeWidth="2.2"
            strokeLinecap="round"
          />
          <path
            d="M12.2 12h7a7.2 7.2 0 0 1-2.1 5.1"
            stroke="#93C5FD"
            strokeWidth="2.2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    case 'github':
      return (
        <>
          <path
            d="M14.6 20.2v-2.9a2.6 2.6 0 0 0-.7-2.1c2.5-.3 5.2-1.2 5.2-5.5a4.3 4.3 0 0 0-1.1-3 4 4 0 0 0-.1-2.9s-.9-.3-3 1.1a10.6 10.6 0 0 0-5.8 0c-2.1-1.4-3-1.1-3-1.1a4 4 0 0 0-.1 2.9 4.3 4.3 0 0 0-1.1 3c0 4.3 2.7 5.2 5.2 5.5a2.6 2.6 0 0 0-.7 2.1v2.9"
            fill="rgba(226, 232, 240, 0.15)"
            stroke="#E2E8F0"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <path
            d="M9.4 18.5c-3.2 1-3.2-1.6-4.5-2"
            stroke="#E2E8F0"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    case 'zhihu':
      return (
        <>
          <rect
            x="3.6"
            y="3.6"
            width="16.8"
            height="16.8"
            rx="4.6"
            fill="rgba(56, 189, 248, 0.16)"
            stroke="#7DD3FC"
            strokeWidth="1.75"
          />
          <path
            d="M8.6 8.7h6.8l-6.8 6.6h6.8"
            stroke="#BAE6FD"
            strokeWidth="1.85"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    case 'chatgpt':
      return (
        <>
          <circle cx="12" cy="12" r="7.4" fill="rgba(110, 231, 183, 0.12)" />
          <g
            stroke="#6EE7B7"
            strokeWidth="1.6"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M10.75 9.83V7.33a2.5 2.5 0 1 1 4.67 1.25" />
            <path
              d="M10.75 9.83V7.33a2.5 2.5 0 1 1 4.67 1.25"
              transform="rotate(60 12 12)"
            />
            <path
              d="M10.75 9.83V7.33a2.5 2.5 0 1 1 4.67 1.25"
              transform="rotate(120 12 12)"
            />
            <path
              d="M10.75 9.83V7.33a2.5 2.5 0 1 1 4.67 1.25"
              transform="rotate(180 12 12)"
            />
            <path
              d="M10.75 9.83V7.33a2.5 2.5 0 1 1 4.67 1.25"
              transform="rotate(240 12 12)"
            />
            <path
              d="M10.75 9.83V7.33a2.5 2.5 0 1 1 4.67 1.25"
              transform="rotate(300 12 12)"
            />
          </g>
        </>
      );

    case 'gemini':
      return (
        <>
          <defs>
            <linearGradient
              id={geminiGradientId}
              x1="4"
              y1="4"
              x2="20"
              y2="20"
              gradientUnits="userSpaceOnUse"
            >
              <stop offset="0%" stopColor="#C4B5FD" />
              <stop offset="100%" stopColor="#7DD3FC" />
            </linearGradient>
          </defs>
          <path
            d="M12 3.6c.9 4.9 3.5 7.5 8.4 8.4-4.9.9-7.5 3.5-8.4 8.4-.9-4.9-3.5-7.5-8.4-8.4 4.9-.9 7.5-3.5 8.4-8.4Z"
            fill="rgba(196, 181, 253, 0.16)"
            stroke={`url(#${geminiGradientId})`}
            strokeWidth="1.75"
            strokeLinejoin="round"
          />
        </>
      );

    case 'juejin':
      return (
        <>
          <path
            d="M12 4.6 14.8 7 12 9.4 9.2 7 12 4.6Z"
            fill="rgba(96, 165, 250, 0.22)"
            stroke="#60A5FA"
            strokeWidth="1.7"
            strokeLinejoin="round"
          />
          <path
            d="M6.4 10.7 12 15.1l5.6-4.4"
            stroke="#93C5FD"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <path
            d="M4.4 14.5 12 20.1l7.6-5.6"
            stroke="#60A5FA"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    case 'douban':
      return (
        <>
          <rect
            x="3.6"
            y="3.6"
            width="16.8"
            height="16.8"
            rx="4.6"
            fill="rgba(110, 231, 183, 0.15)"
            stroke="#6EE7B7"
            strokeWidth="1.7"
          />
          <path
            d="M8 7.7h8M9.8 13.4l.6 2.8M14.2 13.4l-.6 2.8M7.6 16.4h8.8"
            stroke="#A7F3D0"
            strokeWidth="1.65"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <rect
            x="8.8"
            y="10.2"
            width="6.4"
            height="3.1"
            rx="0.9"
            stroke="#A7F3D0"
            strokeWidth="1.6"
          />
        </>
      );

    case 'v2ex':
      return (
        <>
          <rect
            x="3.6"
            y="3.6"
            width="16.8"
            height="16.8"
            rx="4.6"
            fill="rgba(203, 213, 225, 0.14)"
            stroke="#CBD5E1"
            strokeWidth="1.7"
          />
          <path
            d="M7.8 8.6 11.4 15.8 15 8.6"
            stroke="#F1F5F9"
            strokeWidth="1.85"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <circle cx="16.3" cy="15.2" r="1.05" fill="#CBD5E1" />
        </>
      );

    case 'sspai':
      return (
        <>
          <circle
            cx="12"
            cy="12"
            r="8.4"
            fill="rgba(253, 164, 175, 0.16)"
            stroke="#FDA4AF"
            strokeWidth="1.75"
          />
          <path
            d="M7.8 9.4c2.4-.7 6-.7 8.4 0M10.1 9.2v6.2M14 9.2v5.1c0 .8.4 1.2 1.1 1.1"
            stroke="#FECDD3"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    case 'youtube':
      return (
        <>
          <rect
            x="3.2"
            y="6"
            width="17.6"
            height="12"
            rx="3.8"
            fill="rgba(252, 165, 165, 0.16)"
            stroke="#FCA5A5"
            strokeWidth="1.75"
          />
          <path
            d="M10.4 9.6 14.9 12l-4.5 2.4V9.6Z"
            fill="rgba(252, 165, 165, 0.34)"
            stroke="#FECACA"
            strokeWidth="1.5"
            strokeLinejoin="round"
          />
        </>
      );

    case 'tencent-video':
      return (
        <>
          <path
            d="M6.4 5.6c0-1 1.1-1.6 2-1.1l10.2 6.4c.8.5.8 1.7 0 2.2l-10.2 6.4c-.9.5-2-.1-2-1.1V5.6Z"
            fill="rgba(147, 197, 253, 0.14)"
          />
          <path
            d="M7.3 5.1 17.8 11.4c.6.35.6 1.25 0 1.6"
            stroke="#FDBA74"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <path
            d="M17.8 12.6 7.3 18.9c-.6.35-1.3-.1-1.3-.8"
            stroke="#7DD3FC"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <path
            d="M6 17.9V6.1c0-.7.7-1.15 1.3-.8"
            stroke="#6EE7B7"
            strokeWidth="2"
            strokeLinecap="round"
          />
          <path
            d="M10 9.6 14.3 12 10 14.4V9.6Z"
            fill="rgba(248, 250, 252, 0.22)"
            stroke="#F8FAFC"
            strokeWidth="1.45"
            strokeLinejoin="round"
          />
        </>
      );

    case 'notion':
      return (
        <>
          <path
            d="M6.4 5.8 8.3 4.2h9.2c1 0 1.8.7 1.8 1.6"
            stroke="#CBD5E1"
            strokeWidth="1.5"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <rect
            x="4.5"
            y="5.8"
            width="14.8"
            height="14.2"
            rx="2.6"
            fill="rgba(226, 232, 240, 0.14)"
            stroke="#E2E8F0"
            strokeWidth="1.7"
          />
          <path
            d="M9.1 16V9.8L14.7 16V9.8"
            stroke="#F8FAFC"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    case 'duckduckgo':
      return (
        <>
          <circle
            cx="12"
            cy="12"
            r="8.4"
            fill="rgba(253, 186, 116, 0.16)"
            stroke="#FDBA74"
            strokeWidth="1.75"
          />
          <path
            d="M8.8 16.5v-3.4a3.3 3.3 0 0 1 6.5-.8M13.5 12.1h3c.7 0 1.1.5.9 1.1-.2.6-.9.9-1.8.9h-2.1"
            stroke="#FED7AA"
            strokeWidth="1.65"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <circle cx="12.1" cy="11" r="0.9" fill="#FED7AA" />
        </>
      );

    case 'xiaohongshu':
      return (
        <>
          <path
            d="M5.6 5.4A1.8 1.8 0 0 1 7.4 3.6h9.6a1.4 1.4 0 0 1 1.4 1.4v14a1.4 1.4 0 0 1-1.4 1.4H7.4a1.8 1.8 0 0 1-1.8-1.8V5.4Z"
            fill="rgba(251, 113, 133, 0.16)"
            stroke="#FB7185"
            strokeWidth="1.75"
            strokeLinejoin="round"
          />
          <path d="M8.6 3.8v16.4" stroke="#FB7185" strokeWidth="1.5" />
          <path
            d="M11.3 9.5h4.4M11.3 13h3.1"
            stroke="#FECDD3"
            strokeWidth="1.65"
            strokeLinecap="round"
          />
        </>
      );

    case 'mdn':
      return (
        <>
          <rect
            x="3.4"
            y="4.8"
            width="17.2"
            height="14.4"
            rx="3.6"
            fill="rgba(147, 197, 253, 0.15)"
            stroke="#93C5FD"
            strokeWidth="1.7"
          />
          <path
            d="M6.7 15.1 8.4 9l2.2 4.3L13 9l1.1 6.1M16 15.1h1.7"
            stroke="#DBEAFE"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    case 'stackoverflow':
      return (
        <>
          <path
            d="M5.4 13.6v4.4a1.4 1.4 0 0 0 1.4 1.4h10.4a1.4 1.4 0 0 0 1.4-1.4v-4.4"
            fill="rgba(203, 213, 225, 0.12)"
            stroke="#CBD5E1"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          <path
            d="M8.2 16.4h7.6M8.7 13.2l7.3 1.2M9.9 9.7l6.6 2.9M12.2 5.4l5.4 4.4"
            stroke="#FCD34D"
            strokeWidth="1.75"
            strokeLinecap="round"
          />
        </>
      );

    case 'wikipedia':
      return (
        <>
          <circle
            cx="12"
            cy="12"
            r="8.4"
            fill="rgba(226, 232, 240, 0.13)"
            stroke="#CBD5E1"
            strokeWidth="1.65"
          />
          <path
            d="M6.9 9 9.5 15.4 12 10l2.5 5.4L17.1 9"
            stroke="#F8FAFC"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    case 'npm':
      return (
        <>
          <rect
            x="4"
            y="4"
            width="16"
            height="16"
            rx="3.4"
            fill="rgba(252, 165, 165, 0.16)"
            stroke="#FCA5A5"
            strokeWidth="1.75"
          />
          <path
            d="M8.4 16.6V8.8h7.2v7.8M12 11.4v5.2"
            stroke="#FECACA"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </>
      );

    default:
      return null;
  }
}

export const PresetBrandIcon: React.FC<PresetBrandIconProps> = ({
  id,
  size = 18,
  fallback = null,
}) => {
  const geminiGradientId = useId();
  const nodes = renderPresetBrandNodes(id, geminiGradientId);

  if (!nodes) {
    return <>{fallback}</>;
  }

  const isNumericSize = typeof size === 'number';

  return (
    <svg
      width={isNumericSize ? size : undefined}
      height={isNumericSize ? size : undefined}
      style={isNumericSize ? undefined : { width: size, height: size }}
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      {nodes}
    </svg>
  );
};
