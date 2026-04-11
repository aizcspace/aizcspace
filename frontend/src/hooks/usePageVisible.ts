import { useState, useEffect } from 'react';

/**
 * Hook: 检测页面是否可见
 * 用于轮询场景：仅在页面可见时继续轮询，节省资源
 */
export function usePageVisible(): boolean {
  const [isVisible, setIsVisible] = useState(() => typeof document !== 'undefined' && !document.hidden);

  useEffect(() => {
    if (typeof document === 'undefined') return;

    const handleVisibilityChange = () => {
      setIsVisible(!document.hidden);
    };

    document.addEventListener('visibilitychange', handleVisibilityChange);
    return () => {
      document.removeEventListener('visibilitychange', handleVisibilityChange);
    };
  }, []);

  return isVisible;
}
