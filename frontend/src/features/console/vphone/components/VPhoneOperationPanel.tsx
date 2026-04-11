import { useState, useEffect, useRef } from 'react';
import {
  Smartphone,
  Play,
  Pause,
  RotateCcw,
  Power,
  Camera,
  MousePointer,
  Type,
  ChevronLeft,
  ChevronRight,
  Home,
  Square,
  Menu,
  Volume2,
  VolumeX,
  Wifi,
  Battery,
  Signal,
  Maximize2,
  Minimize2,
  Terminal,
  MessageSquare,
  Settings,
  Send,
  Loader2,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Textarea } from '@/components/ui/textarea';
import { cn } from '@/lib/utils';
import { VirtualPhone, AutoGLMCommand, VPhoneTask } from '../types';
import { AutoGLMService } from '../services/autoglm';

interface VPhoneOperationPanelProps {
  phone: VirtualPhone;
  isZh?: boolean;
  onClose?: () => void;
}

interface LogEntry {
  id: string;
  timestamp: string;
  type: 'command' | 'response' | 'error' | 'system';
  message: string;
}

export function VPhoneOperationPanel({ phone, isZh = true, onClose }: VPhoneOperationPanelProps) {
  const [isConnected, setIsConnected] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [isMuted, setIsMuted] = useState(false);
  const [activeTab, setActiveTab] = useState('screen');
  const [command, setCommand] = useState('');
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [isExecuting, setIsExecuting] = useState(false);
  const [screenshot, setScreenshot] = useState<string | null>(null);
  const logsEndRef = useRef<HTMLDivElement>(null);

  // 自动滚动日志
  useEffect(() => {
    logsEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [logs]);

  // 添加日志
  const addLog = (type: LogEntry['type'], message: string) => {
    setLogs((prev) => [
      ...prev,
      {
        id: `log-${Date.now()}-${Math.random()}`,
        timestamp: new Date().toLocaleTimeString(),
        type,
        message,
      },
    ]);
  };

  // 连接虚拟手机
  const handleConnect = async () => {
    setIsConnected(true);
    addLog('system', isZh ? '已连接到虚拟手机' : 'Connected to virtual phone');
    // 获取初始截图
    refreshScreenshot();
  };

  // 断开连接
  const handleDisconnect = () => {
    setIsConnected(false);
    addLog('system', isZh ? '已断开连接' : 'Disconnected');
  };

  // 刷新截图
  const refreshScreenshot = async () => {
    try {
      const img = await AutoGLMService.screenshot(phone.id);
      setScreenshot(img);
    } catch (error) {
      console.error('Screenshot failed:', error);
    }
  };

  // 执行 AutoGLM 命令
  const handleExecuteCommand = async () => {
    if (!command.trim() || isExecuting) return;

    setIsExecuting(true);
    addLog('command', command);

    try {
      const result = await AutoGLMService.executeCommand(phone.id, command);
      addLog('response', `${isZh ? '命令已发送' : 'Command sent'}: ${result.id}`);

      // 轮询命令状态
      pollCommandStatus(result.id);
    } catch (error) {
      addLog('error', `${isZh ? '执行失败' : 'Execution failed'}: ${error}`);
    } finally {
      setIsExecuting(false);
      setCommand('');
    }
  };

  // 轮询命令状态
  const pollCommandStatus = async (commandId: string) => {
    const interval = setInterval(async () => {
      try {
        const status = await AutoGLMService.getCommandStatus(phone.id, commandId);
        if (status.status === 'completed') {
          clearInterval(interval);
          addLog('response', `${isZh ? '命令完成' : 'Command completed'}`);
          refreshScreenshot();
        } else if (status.status === 'failed') {
          clearInterval(interval);
          addLog('error', `${isZh ? '命令失败' : 'Command failed'}`);
        }
      } catch (error) {
        clearInterval(interval);
        addLog('error', `${isZh ? '获取状态失败' : 'Failed to get status'}`);
      }
    }, 1000);
  };

  // 处理屏幕点击
  const handleScreenClick = async (e: React.MouseEvent<HTMLDivElement>) => {
    if (!isConnected) return;

    const rect = e.currentTarget.getBoundingClientRect();
    const x = ((e.clientX - rect.left) / rect.width) * 1080; // 假设屏幕宽度1080
    const y = ((e.clientY - rect.top) / rect.height) * 1920; // 假设屏幕高度1920

    try {
      await AutoGLMService.tap(phone.id, Math.round(x), Math.round(y));
      addLog('command', `Tap (${Math.round(x)}, ${Math.round(y)})`);
      setTimeout(refreshScreenshot, 500);
    } catch (error) {
      addLog('error', `${isZh ? '点击失败' : 'Tap failed'}`);
    }
  };

  // 处理滑动
  const handleSwipe = async (direction: 'up' | 'down' | 'left' | 'right') => {
    if (!isConnected) return;

    const centerX = 540;
    const centerY = 960;
    const distance = 300;

    const endPositions = {
      up: { x: centerX, y: centerY - distance },
      down: { x: centerX, y: centerY + distance },
      left: { x: centerX - distance, y: centerY },
      right: { x: centerX + distance, y: centerY },
    };

    const end = endPositions[direction];

    try {
      await AutoGLMService.swipe(phone.id, centerX, centerY, end.x, end.y, 300);
      addLog('command', `Swipe ${direction}`);
      setTimeout(refreshScreenshot, 500);
    } catch (error) {
      addLog('error', `${isZh ? '滑动失败' : 'Swipe failed'}`);
    }
  };

  // 处理按键
  const handleKeyPress = async (key: string) => {
    if (!isConnected) return;

    switch (key) {
      case 'home':
        addLog('command', 'Home');
        break;
      case 'back':
        addLog('command', 'Back');
        break;
      case 'recent':
        addLog('command', 'Recent Apps');
        break;
      case 'power':
        addLog('command', 'Power');
        break;
    }
  };

  const getStatusBadge = () => {
    const statusMap = {
      idle: { label: isZh ? '空闲' : 'Idle', color: 'bg-green-500' },
      in_use: { label: isZh ? '使用中' : 'In Use', color: 'bg-blue-500' },
      reserved: { label: isZh ? '已预留' : 'Reserved', color: 'bg-yellow-500' },
      offline: { label: isZh ? '离线' : 'Offline', color: 'bg-gray-500' },
      error: { label: isZh ? '错误' : 'Error', color: 'bg-red-500' },
    };
    const status = statusMap[phone.status];
    return (
      <Badge className={status.color}>
        <span className="w-2 h-2 bg-white rounded-full mr-1 animate-pulse" />
        {status.label}
      </Badge>
    );
  };

  return (
    <Card className={cn('h-full flex flex-col', isFullscreen && 'fixed inset-0 z-50')}>
      <CardHeader className="pb-3 border-b">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <Smartphone className="w-5 h-5 text-blue-500" />
            <div>
              <CardTitle className="text-base">
                {isZh ? '虚拟手机' : 'Virtual Phone'} #{phone.phone_index + 1}
              </CardTitle>
              <p className="text-xs text-muted-foreground">{phone.device_model || 'Android 14'}</p>
            </div>
          </div>
          <div className="flex items-center gap-2">
            {getStatusBadge()}
            <Button
              variant="ghost"
              size="sm"
              className="h-8 w-8 p-0"
              onClick={() => setIsFullscreen(!isFullscreen)}
            >
              {isFullscreen ? <Minimize2 className="w-4 h-4" /> : <Maximize2 className="w-4 h-4" />}
            </Button>
            {onClose && (
              <Button variant="ghost" size="sm" className="h-8 w-8 p-0" onClick={onClose}>
                ✕
              </Button>
            )}
          </div>
        </div>
      </CardHeader>

      <CardContent className="flex-1 p-0">
        <Tabs value={activeTab} onValueChange={setActiveTab} className="h-full flex flex-col">
          <TabsList className="w-full justify-start rounded-none border-b px-4">
            <TabsTrigger value="screen">{isZh ? '屏幕' : 'Screen'}</TabsTrigger>
            <TabsTrigger value="terminal">{isZh ? '终端' : 'Terminal'}</TabsTrigger>
            <TabsTrigger value="settings">{isZh ? '设置' : 'Settings'}</TabsTrigger>
          </TabsList>

          {/* 屏幕控制 */}
          <TabsContent value="screen" className="flex-1 m-0 p-4 flex flex-col">
            {/* 状态栏 */}
            <div className="flex items-center justify-between mb-4 px-2 py-1 bg-black text-white rounded">
              <div className="flex items-center gap-2 text-xs">
                <span>12:00</span>
              </div>
              <div className="flex items-center gap-2">
                <Signal className="w-4 h-4" />
                <Wifi className="w-4 h-4" />
                <Battery className="w-4 h-4" />
              </div>
            </div>

            {/* 屏幕区域 */}
            <div className="flex-1 flex gap-4">
              {/* 手机屏幕 */}
              <div className="flex-1 relative">
                <div
                  className={cn(
                    'w-full h-full bg-muted rounded-lg border-2 border-dashed flex items-center justify-center cursor-pointer transition-colors',
                    isConnected
                      ? 'border-blue-500 cursor-crosshair'
                      : 'border-border hover:border-border'
                  )}
                  onClick={handleScreenClick}
                >
                  {screenshot ? (
                    <img
                      src={screenshot}
                      alt="Phone Screen"
                      className="w-full h-full object-contain rounded-lg"
                    />
                  ) : (
                    <div className="text-center text-muted-foreground">
                      <Smartphone className="w-16 h-16 mx-auto mb-4" />
                      <p>{isZh ? '点击连接查看屏幕' : 'Click connect to view screen'}</p>
                    </div>
                  )}
                </div>

                {/* 连接按钮 */}
                {!isConnected && (
                  <div className="absolute inset-0 flex items-center justify-center bg-black/50 rounded-lg">
                    <Button onClick={handleConnect}>
                      <Power className="w-4 h-4 mr-2" />
                      {isZh ? '连接' : 'Connect'}
                    </Button>
                  </div>
                )}
              </div>

              {/* 控制按钮 */}
              <div className="w-16 flex flex-col items-center gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  className="h-10 w-10 p-0"
                  onClick={() => handleKeyPress('power')}
                  disabled={!isConnected}
                >
                  <Power className="w-4 h-4" />
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  className="h-10 w-10 p-0"
                  onClick={() => handleKeyPress('home')}
                  disabled={!isConnected}
                >
                  <div className="w-3 h-3 border-2 border-current rounded-sm" />
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  className="h-10 w-10 p-0"
                  onClick={() => handleKeyPress('back')}
                  disabled={!isConnected}
                >
                  <ChevronLeft className="w-4 h-4" />
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  className="h-10 w-10 p-0"
                  onClick={() => handleKeyPress('recent')}
                  disabled={!isConnected}
                >
                  <Square className="w-4 h-4" />
                </Button>
                <div className="flex-1" />
                <Button
                  variant="outline"
                  size="sm"
                  className="h-10 w-10 p-0"
                  onClick={() => setIsMuted(!isMuted)}
                >
                  {isMuted ? <VolumeX className="w-4 h-4" /> : <Volume2 className="w-4 h-4" />}
                </Button>
              </div>
            </div>

            {/* 方向控制 */}
            <div className="flex justify-center gap-2 mt-4">
              <Button variant="outline" size="sm" onClick={() => handleSwipe('left')} disabled={!isConnected}>
                <ChevronLeft className="w-4 h-4" />
              </Button>
              <div className="flex flex-col gap-2">
                <Button variant="outline" size="sm" onClick={() => handleSwipe('up')} disabled={!isConnected}>
                  ↑
                </Button>
                <Button variant="outline" size="sm" onClick={() => handleSwipe('down')} disabled={!isConnected}>
                  ↓
                </Button>
              </div>
              <Button variant="outline" size="sm" onClick={() => handleSwipe('right')} disabled={!isConnected}>
                <ChevronRight className="w-4 h-4" />
              </Button>
            </div>
          </TabsContent>

          {/* 终端控制 */}
          <TabsContent value="terminal" className="flex-1 m-0 flex flex-col">
            {/* 日志区域 */}
            <ScrollArea className="flex-1 p-4">
              <div className="space-y-2 font-mono text-sm">
                {logs.map((log) => (
                  <div key={log.id} className="flex gap-2">
                    <span className="text-muted-foreground text-xs">{log.timestamp}</span>
                    <span
                      className={cn(
                        'break-all',
                        log.type === 'command' && 'text-blue-600',
                        log.type === 'response' && 'text-green-600',
                        log.type === 'error' && 'text-red-600',
                        log.type === 'system' && 'text-muted-foreground'
                      )}
                    >
                      {log.type === 'command' && '> '}
                      {log.message}
                    </span>
                  </div>
                ))}
                <div ref={logsEndRef} />
              </div>
            </ScrollArea>

            {/* 命令输入 */}
            <div className="p-4 border-t">
              <div className="flex gap-2">
                <Textarea
                  placeholder={isZh ? '输入 AutoGLM 命令...' : 'Enter AutoGLM command...'}
                  value={command}
                  onChange={(e) => setCommand(e.target.value)}
                  className="flex-1 min-h-[60px] resize-none"
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && e.metaKey) {
                      handleExecuteCommand();
                    }
                  }}
                  disabled={!isConnected || isExecuting}
                />
                <div className="flex flex-col gap-2">
                  <Button
                    onClick={handleExecuteCommand}
                    disabled={!isConnected || isExecuting || !command.trim()}
                    className="flex-1"
                  >
                    {isExecuting ? (
                      <Loader2 className="w-4 h-4 animate-spin" />
                    ) : (
                      <Send className="w-4 h-4" />
                    )}
                  </Button>
                  <Button variant="outline" size="sm" onClick={() => setLogs([])} disabled={logs.length === 0}>
                    {isZh ? '清除' : 'Clear'}
                  </Button>
                </div>
              </div>
              <p className="text-xs text-muted-foreground mt-2">
                {isZh ? 'Cmd+Enter 执行命令' : 'Cmd+Enter to execute'}
              </p>
            </div>
          </TabsContent>

          {/* 设置 */}
          <TabsContent value="settings" className="m-0 p-4">
            <div className="space-y-4">
              <div className="flex items-center justify-between p-3 border rounded">
                <span>{isZh ? '屏幕分辨率' : 'Screen Resolution'}</span>
                <Badge variant="outline">1080x1920</Badge>
              </div>
              <div className="flex items-center justify-between p-3 border rounded">
                <span>{isZh ? 'Android 版本' : 'Android Version'}</span>
                <Badge variant="outline">14.0</Badge>
              </div>
              <div className="flex items-center justify-between p-3 border rounded">
                <span>{isZh ? 'IP 地址' : 'IP Address'}</span>
                <Badge variant="outline">{phone.ip || '192.168.1.100'}</Badge>
              </div>
              <div className="flex items-center justify-between p-3 border rounded">
                <span>{isZh ? '设备型号' : 'Device Model'}</span>
                <Badge variant="outline">{phone.device_model || 'Pixel 7'}</Badge>
              </div>

              <div className="pt-4 border-t">
                <Button variant="destructive" className="w-full" onClick={handleDisconnect}>
                  <Power className="w-4 h-4 mr-2" />
                  {isZh ? '断开连接' : 'Disconnect'}
                </Button>
              </div>
            </div>
          </TabsContent>
        </Tabs>
      </CardContent>
    </Card>
  );
}

export default VPhoneOperationPanel;
