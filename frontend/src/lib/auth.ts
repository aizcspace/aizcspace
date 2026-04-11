/**
 * Auth utilities
 * Provides token retrieval from localStorage/sessionStorage
 */

export function getAuthToken(): string | null {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem('access_token') || sessionStorage.getItem('access_token');
}
