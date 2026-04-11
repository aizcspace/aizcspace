import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import App from './App.tsx'

// 临时简化，移除可能导致问题的依赖
console.log('🚀 应用启动中...');

try {
  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <App />
    </StrictMode>,
  )
  console.log('✅ 应用渲染成功');
} catch (error) {
  console.error('❌ 应用渲染失败:', error);
}
