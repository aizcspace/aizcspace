/**
 * Theme Configuration
 */

import { colors } from './colors';
import { typography } from './typography';
import { spacing, borderRadius, shadows } from './spacing';

export const lightTheme = {
  colors: {
    primary: colors.primary[500],
    secondary: colors.secondary[500],
    success: colors.success[500],
    warning: colors.warning[500],
    error: colors.error[500],
    background: colors.background.light,
    card: colors.background.card.light,
    text: colors.text.primary.light,
    textSecondary: colors.text.secondary.light,
    textDisabled: colors.text.disabled.light,
    border: colors.border.light,
    ...colors,
  },
  typography,
  spacing,
  borderRadius,
  shadows,
  isDark: false,
} as const;

export const darkTheme = {
  colors: {
    primary: colors.primary[500],
    secondary: colors.secondary[500],
    success: colors.success[500],
    warning: colors.warning[500],
    error: colors.error[500],
    background: colors.background.dark,
    card: colors.background.card.dark,
    text: colors.text.primary.dark,
    textSecondary: colors.text.secondary.dark,
    textDisabled: colors.text.disabled.dark,
    border: colors.border.dark,
    ...colors,
  },
  typography,
  spacing,
  borderRadius,
  shadows,
  isDark: true,
} as const;

export type Theme = typeof lightTheme;

export { colors, typography, spacing, borderRadius, shadows };
