import type { ReactNode } from 'react';
import type { IconName } from '../../types/common';

export function renderIconPath(name: IconName): ReactNode {
  switch (name) {
    case 'palette':
      return (
        <path
          fill="currentColor"
          d="M12 2C6.48 2 2 6.03 2 11c0 3.31 2.24 6 5.5 6h1.35c.72 0 1.15.72.88 1.38-.15.36-.23.75-.23 1.17 0 1.35 1.1 2.45 2.45 2.45C17.51 22 22 17.3 22 11.5 22 6.26 17.52 2 12 2zm-4.5 9a1.5 1.5 0 110-3 1.5 1.5 0 010 3zm3-3a1.5 1.5 0 110-3 1.5 1.5 0 010 3zm4.5 0a1.5 1.5 0 110-3 1.5 1.5 0 010 3zm2.5 3.5a1.5 1.5 0 110-3 1.5 1.5 0 010 3z"
        />
      );
    case 'trophy':
      return (
        <path
          fill="currentColor"
          d="M19 4h-2V3H7v1H5a1 1 0 00-1 1v3a4 4 0 004 4h.18A5.01 5.01 0 0011 14.9V18H8v2h8v-2h-3v-3.1a5.01 5.01 0 002.82-2.9H16a4 4 0 004-4V5a1 1 0 00-1-1zM6 8V6h1v3.8A2 2 0 016 8zm12 0a2 2 0 01-1 1.8V6h1v2z"
        />
      );
    case 'brush':
      return (
        <path
          fill="currentColor"
          d="M20.71 3.29a1 1 0 00-1.42 0l-9.9 9.9 1.42 1.42 9.9-9.9a1 1 0 000-1.42zM8 14c-1.66 0-3 1.34-3 3 0 1.31-1.16 2-2 2 .92 1.22 2.49 2 4 2 2.21 0 4-1.79 4-4 0-1.66-1.34-3-3-3z"
        />
      );
    case 'sketch':
      return (
        <path
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="square"
          d="M4 20h4L18.5 9.5a2.1 2.1 0 00-3-3L5 17v3zM13 6l5 5M4 11c2-2 4-2 5 0"
        />
      );
    case 'bolt':
      return <path fill="currentColor" d="M13 2L4 14h6l-1 8 10-12h-6l0-8z" />;
    case 'timer':
      return (
        <g fill="none" stroke="currentColor" strokeWidth="2.2">
          <rect x="9" y="2" width="6" height="2" fill="currentColor" stroke="none" />
          <circle cx="12" cy="13" r="8" />
          <path d="M12 9v4l2.5 2.5" strokeLinecap="square" />
        </g>
      );
    case 'sparkles':
      return (
        <path
          fill="none"
          stroke="currentColor"
          strokeWidth="1.9"
          d="M12 3l1.8 4.8L18.6 9.6l-4.8 1.8L12 16.2l-1.8-4.8L5.4 9.6l4.8-1.8L12 3zM19 16l.8 2.2L22 19l-2.2.8L19 22l-.8-2.2L16 19l2.2-.8L19 16z"
        />
      );
    case 'bars':
      return (
        <g fill="currentColor">
          <rect x="3" y="10" width="4.5" height="11" />
          <rect x="9.75" y="4" width="4.5" height="17" />
          <rect x="16.5" y="13" width="4.5" height="8" />
        </g>
      );
    case 'arrowRight':
      return (
        <path
          fill="none"
          stroke="currentColor"
          strokeWidth="2.2"
          strokeLinecap="square"
          d="M5 12h14M13 6l6 6-6 6"
        />
      );
  }
}
