export type IconName =
  | 'palette'
  | 'trophy'
  | 'brush'
  | 'sketch'
  | 'bolt'
  | 'timer'
  | 'sparkles'
  | 'bars'
  | 'arrowRight';

export interface NavItem {
  label: string;
  to: string;
}

export type AsyncState<T> =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'success'; data: T };
