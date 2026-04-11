import { useState, useEffect, useRef } from 'react';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { 
  RefreshCw, 
  Monitor, 
  Tablet, 
  Smartphone, 
  Loader2,
  AlertCircle,
  Code,
  Network
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { listRuntimeSessions, type RuntimeSession } from '../../../../services/runtime-sessions';

interface Project {
  id: string;
  name: string;
  previewUrl: string;
  devPort: number;
  isRunning?: boolean;
}

interface BrowserViewportProps {
  project: Project | null;
  device: 'desktop' | 'tablet' | 'mobile';
  onRefresh: () => void;
}

export default function BrowserViewport({
  project,
  device,
  onRefresh
}: BrowserViewportProps) {
  const { isZh } = useLanguage();
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [runtimeSession, setRuntimeSession] = useState<RuntimeSession | null>(null);
  const [devToolsOpen, setDevToolsOpen] = useState(false);
  const iframeRef = useRef<HTMLIFrameElement>(null);

  // 设备尺寸配置
  const deviceConfigs = {
    desktop: { 
      width: '100%', 
      height: '100%',
      maxWidth: '100%',
      maxHeight: '100%',
      name: isZh ? '桌面端' : 'Desktop',
      icon: Monitor
    },
    tablet: { 
      width: '768px', 
      height: '1024px',
      maxWidth: '768px',
      maxHeight: '1024px',
      name: isZh ? '平板端' : 'Tablet',
      icon: Tablet
    },
    mobile: { 
      width: '375px', 
      height: '667px',
      maxWidth: '375px',
      maxHeight: '667px',
      name: isZh ? '移动端' : 'Mobile',
      icon: Smartphone
    }
  };

  const currentConfig = deviceConfigs[device];
  const DeviceIcon = currentConfig.icon;

  // 加载运行时会话（用于预览）
  useEffect(() => {
    if (!project?.id) {
      setRuntimeSession(null);
      return;
    }

    let mounted = true;
    (async () => {
      try {
        const sessions = await listRuntimeSessions(project.id);
        const runningSession = sessions.find(s => s.status === 'running');
        if (!mounted) return;
        setRuntimeSession(runningSession || null);
      } catch (error) {
        console.error('Failed to load runtime session:', error);
        if (!mounted) return;
        setRuntimeSession(null);
      }
    })();

    return () => {
      mounted = false;
    };
  }, [project?.id]);

  // 获取预览URL
  const getPreviewUrl = (): string | null => {
    if (!project) return null;
    
    // 如果有运行时会话，尝试使用运行时的URL
    if (runtimeSession?.url) {
      // 假设运行时在3000端口提供服务
      return `http://localhost:${project.devPort || 3000}`;
    }
    
    // 否则使用项目的previewUrl
    return project.previewUrl || `http://localhost:${project.devPort || 3000}`;
  };

  // 刷新页面
  const handleRefresh = () => {
    setIsLoading(true);
    setError(null);
    
    // 刷新iframe
    if (iframeRef.current) {
      iframeRef.current.src = iframeRef.current.src;
    }
    
    onRefresh();
    
    // 模拟加载延迟
    setTimeout(() => {
      setIsLoading(false);
    }, 1000);
  };

  // iframe加载事件处理
  const handleIframeLoad = () => {
    setIsLoading(false);
    setError(null);
  };

  const handleIframeError = () => {
    setIsLoading(false);
    setError(isZh ? '连接失败，请检查项目是否正在运行' : 'Connection failed, please check if the project is running');
  };

  const previewUrl = getPreviewUrl();

  return (
    <div className="h-full w-full bg-white flex flex-col">
      {/* 工具栏 */}
      <div className="flex items-center justify-between px-4 py-2 bg-gray-50 border-b border-gray-200">
        <div className="flex items-center space-x-2">
          <Button
            variant="ghost"
            size="sm"
            onClick={handleRefresh}
            disabled={isLoading}
          >
            <RefreshCw className={`w-4 h-4 mr-1 ${isLoading ? 'animate-spin' : ''}`} />
            {isZh ? '刷新' : 'Refresh'}
          </Button>
          <Button
            variant={devToolsOpen ? 'default' : 'ghost'}
            size="sm"
            onClick={() => setDevToolsOpen(!devToolsOpen)}
          >
            <Code className="w-4 h-4 mr-1" />
            {isZh ? '开发者工具' : 'DevTools'}
          </Button>
        </div>
        <div className="flex items-center space-x-2">
          {runtimeSession && (
            <Badge variant="outline" className="flex items-center space-x-1">
              <Network className="w-3 h-3" />
              <span>{isZh ? '运行时已连接' : 'Runtime Connected'}</span>
            </Badge>
          )}
          {device !== 'desktop' && (
            <Badge variant="secondary" className="flex items-center space-x-1">
              <DeviceIcon className="w-3 h-3" />
              <span>{currentConfig.name}</span>
            </Badge>
          )}
        </div>
      </div>

      {/* 主内容区域 */}
      <div className="flex-1 relative overflow-hidden">
        {/* 浏览器视口 */}
        <div className="h-full w-full relative overflow-auto bg-gray-100 flex items-center justify-center p-4">
          {/* 设备框架 */}
          <div 
            className="bg-white shadow-2xl rounded-lg overflow-hidden relative"
            style={{
              width: device === 'desktop' ? '100%' : currentConfig.width,
              height: device === 'desktop' ? '100%' : currentConfig.height,
              maxWidth: device === 'desktop' ? '100%' : currentConfig.maxWidth,
              maxHeight: device === 'desktop' ? '100%' : currentConfig.maxHeight,
            }}
          >
            {/* 浏览器地址栏（模拟） */}
            <div className="bg-gray-200 px-3 py-2 flex items-center space-x-2 border-b border-gray-300">
              <div className="flex space-x-1">
                <div className="w-3 h-3 rounded-full bg-red-500"></div>
                <div className="w-3 h-3 rounded-full bg-yellow-500"></div>
                <div className="w-3 h-3 rounded-full bg-green-500"></div>
              </div>
              <div className="flex-1 bg-white rounded px-2 py-1 text-xs text-gray-600 truncate">
                {previewUrl || (isZh ? '无预览地址' : 'No preview URL')}
              </div>
            </div>

            {/* iframe内容 */}
            <div className="relative w-full h-full" style={{ height: 'calc(100% - 40px)' }}>
              {isLoading && (
                <div className="absolute inset-0 flex items-center justify-center bg-white z-10">
                  <div className="text-center">
                    <Loader2 className="w-8 h-8 animate-spin mx-auto mb-4 text-blue-500" />
                    <div className="text-lg font-medium text-gray-700">
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                    <div className="text-sm text-gray-500">
                      {isZh ? '正在连接项目服务器' : 'Connecting to project server'}
                    </div>
                  </div>
                </div>
              )}
              
              {error && !isLoading && (
                <div className="absolute inset-0 flex items-center justify-center bg-white z-10">
                  <div className="text-center">
                    <AlertCircle className="w-12 h-12 mx-auto mb-4 text-red-500" />
                    <div className="text-lg font-medium text-red-600 mb-2">
                      {isZh ? '连接失败' : 'Connection Failed'}
                    </div>
                    <div className="text-sm text-gray-500 mb-4">
                      {error}
                    </div>
                    <Button onClick={handleRefresh} size="sm">
                      <RefreshCw className="w-4 h-4 mr-1" />
                      {isZh ? '重试' : 'Retry'}
                    </Button>
                  </div>
                </div>
              )}

              {previewUrl ? (
                <iframe
                  ref={iframeRef}
                  src={previewUrl}
                  className="w-full h-full border-0"
                  onLoad={handleIframeLoad}
                  onError={handleIframeError}
                  title={isZh ? '项目预览' : 'Project Preview'}
                  sandbox="allow-same-origin allow-scripts allow-forms allow-popups allow-modals"
                />
              ) : (
                <div className="w-full h-full flex items-center justify-center bg-gray-50">
                  <div className="text-center">
                    <div className="text-6xl mb-4">🌐</div>
                    <h3 className="text-xl font-semibold text-gray-700 mb-2">
                      {isZh ? '无预览地址' : 'No Preview URL'}
                    </h3>
                    <p className="text-gray-500 mb-4">
                      {isZh ? '请配置项目的预览地址' : 'Please configure the project preview URL'}
                    </p>
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>

        {/* 开发者工具面板 */}
        {devToolsOpen && (
          <div className="absolute bottom-0 left-0 right-0 bg-gray-900 text-gray-100 border-t border-gray-700" style={{ height: '40%' }}>
            <div className="flex items-center justify-between px-4 py-2 border-b border-gray-700">
              <div className="flex items-center space-x-4">
                <button className="text-sm font-medium text-gray-300 hover:text-white">
                  {isZh ? '控制台' : 'Console'}
                </button>
                <button className="text-sm font-medium text-gray-500 hover:text-white">
                  {isZh ? '网络' : 'Network'}
                </button>
                <button className="text-sm font-medium text-gray-500 hover:text-white">
                  {isZh ? '元素' : 'Elements'}
                </button>
              </div>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => setDevToolsOpen(false)}
                className="text-gray-400 hover:text-white"
              >
                {isZh ? '关闭' : 'Close'}
              </Button>
            </div>
            <div className="h-full overflow-auto p-4 font-mono text-xs">
              <div className="space-y-2">
                <div className="text-green-400">
                  {isZh ? '> 开发者工具已就绪' : '> DevTools ready'}
                </div>
                {runtimeSession && (
                  <div className="text-blue-400">
                    {isZh ? `> 运行时会话: ${runtimeSession.id}` : `> Runtime session: ${runtimeSession.id}`}
                  </div>
                )}
                {previewUrl && (
                  <div className="text-yellow-400">
                    {isZh ? `> 预览地址: ${previewUrl}` : `> Preview URL: ${previewUrl}`}
                  </div>
                )}
                <div className="text-gray-500">
                  {isZh ? '> 提示: 开发者工具功能正在开发中...' : '> Tip: DevTools features are under development...'}
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
