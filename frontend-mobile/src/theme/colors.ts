/**
 * Color Palette
 */

export const colors = {
  // Primary Colors
  primary: {
    50: '#E6F0FF',
    100: '#CCE0FF',
    200: '#99C2FF',
    300: '#66A3FF',
    400: '#3385FF',
    500: '#0066FF', // Main primary
    600: '#0052CC',
    700: '#003D99',
    800: '#002966',
    900: '#001433',
  },

  // Secondary Colors
  secondary: {
    50: '#F0E6FF',
    100: '#E0CCFF',
    200: '#C299FF',
    300: '#A366FF',
    400: '#8533FF',
    500: '#6600FF', // Main secondary
    600: '#5200CC',
    700: '#3D0099',
    800: '#290066',
    900: '#140033',
  },

  // Success
  success: {
    50: '#E6F9F0',
    100: '#CCF3E0',
    200: '#99E7C2',
    300: '#66DBA3',
    400: '#33CF85',
    500: '#00C366', // Main success
    600: '#009C52',
    700: '#00753D',
    800: '#004E29',
    900: '#002714',
  },

  // Warning
  warning: {
    50: '#FFF9E6',
    100: '#FFF3CC',
    200: '#FFE799',
    300: '#FFDB66',
    400: '#FFCF33',
    500: '#FFC300', // Main warning
    600: '#CC9C00',
    700: '#997500',
    800: '#664E00',
    900: '#332700',
  },

  // Error
  error: {
    50: '#FFE6E6',
    100: '#FFCCCC',
    200: '#FF9999',
    300: '#FF6666',
    400: '#FF3333',
    500: '#FF0000', // Main error
    600: '#CC0000',
    700: '#990000',
    800: '#660000',
    900: '#330000',
  },

  // Neutral/Gray
  gray: {
    50: '#F9FAFB',
    100: '#F3F4F6',
    200: '#E5E7EB',
    300: '#D1D5DB',
    400: '#9CA3AF',
    500: '#6B7280',
    600: '#4B5563',
    700: '#374151',
    800: '#1F2937',
    900: '#111827',
  },

  // Background
  background: {
    light: '#FFFFFF',
    dark: '#0A0E27',
    card: {
      light: '#FFFFFF',
      dark: '#1A1F3A',
    },
  },

  // Text
  text: {
    primary: {
      light: '#111827',
      dark: '#F9FAFB',
    },
    secondary: {
      light: '#6B7280',
      dark: '#9CA3AF',
    },
    disabled: {
      light: '#D1D5DB',
      dark: '#4B5563',
    },
  },

  // Border
  border: {
    light: '#E5E7EB',
    dark: '#374151',
  },

  // Special
  transparent: 'transparent',
  white: '#FFFFFF',
  black: '#000000',
} as const;

export type ColorPalette = typeof colors;
