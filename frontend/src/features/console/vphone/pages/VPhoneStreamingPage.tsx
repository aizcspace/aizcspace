/**
 * VPhoneStreamingPage - 虚拟手机投屏主页面
 *
 * 功能:
 * - 实时投屏显示 (WebSocket 流)
 * - 远程触摸控制
 * - 多工作台共享显示
 * - 任务队列查看
 * - 快速操作面板
 */

import { useState, useEffect, useRef, useCallback } from 'react';
import {
  Smartphone,
  Play,
  Pause,
  RotateCcw,
  Power,
  Maximize2,
  Minimize2,
  Wifi,
  Battery,
  Signal,
  Touchpad,
  Terminal,
  ListTodo,
  Users,
  Settings,
  ChevronLeft,
  ChevronRight,
  Home,
  Square,
  Menu as MenuIcon,
  Plus,
  MoreVertical,
  AlertCircle,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { cn } from '@/lib/utils';
import { VPhoneCreateDialog } from '../components/VPhoneCreateDialog';
import { VPhoneTaskPanel } from '../components/VPhoneTaskPanel';
import { VPhoneWorkbenchPanel } from '../components/VPhoneWorkbenchPanel';
import { useVPhoneStore } from '../store/vphoneStore';
import { useVPhoneDevices } from '../hooks/useVPhoneDevices';
import { vphoneApi } from '../services/vphoneApi';
import type { VirtualPhone, WorkbenchType } from '../types';

// 工作台配置
const WORKBENCHES: { id: WorkbenchType; name: string; color: string }[] = [
  { id: 'dev', name: '开发', color: 'bg-blue-500' },
  { id: 'video', name: '视频', color: 'bg-purple-500' },
  { id: 'quant', name: '量化', color: 'bg-green-500' },
  { id: 'ecommerce', name: '电商', color: 'bg-orange-500' },
];

export default function VPhoneStreamingPage() {
  // 状态
  const [selectedDevice, setSelectedDevice] = useState<VirtualPhone | null>(null);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [activeTab, setActiveTab] = useState('screen');
  const [isConnected, setIsConnected] = useState(false);
  const [frameData, setFrameData] = useState<string | null>(null);
  const [isCreateOpen, setIsCreateOpen] = useState(false);

  // WebSocket 引用
  const wsRef = useRef<WebSocket | null>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const imageRef = useRef<HTMLImageElement | null>(null);

  const { currentWorkbench } = useVPhoneStore();
  const { data: devices = [], refetch: refetchDevices } = useVPhoneDevices();

  // WebSocket 连接
  useEffect(() => {
    if (!selectedDevice) return;

    const wsUrl = vphoneApi.getWebSocketUrl(selectedDevice.id);
    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;

    ws.onopen = () => {
      setIsConnected(true);
      // 发送认证信息
      ws.send(JSON.stringify({
        type: 'auth',
        token: localStorage.getItem('token'),
        workbench: currentWorkbench,
      }));
      // 请求流
      ws.send(JSON.stringify({
        type: 'stream_start',
        quality: 80,
        fps: 15,
      }));
    };

    ws.onmessage = (event) => {
      const message = JSON.parse(event.data);
      switch (message.type) {
        case 'frame':
          // 接收 base64 图片帧
          setFrameData(message.data.image);
          break;
        case 'status':
          console.log('Device status:', message.data);
          break;
        case 'log':
          console.log('Log:', message.data.message);
          break;
      }
    };

    ws.onclose = () => {
      setIsConnected(false);
    };

    return () => {
      ws.close();
    };
  }, [selectedDevice, currentWorkbench]);

  // 触摸事件处理
  const handleTouchStart = useCallback((e: React.MouseEvent<HTMLDivElement>) => {
    if (!selectedDevice || !wsRef.current) return;
    const rect = e.currentTarget.getBoundingClientRect();
    const scaleX = 1080 / rect.width;  // 假设屏幕分辨率 1080
    const scaleY = 1920 / rect.height; // 假设屏幕分辨率 1920
    const x = Math.round((e.clientX - rect.left) * scaleX);
    const y = Math.round((e.clientY - rect.top) * scaleY);

    wsRef.current.send(JSON.stringify({
      type: 'touch',
      data: { action: 'down', x, y, workbench: currentWorkbench },
    }));
  }, [selectedDevice, currentWorkbench]);

  const handleTouchEnd = useCallback(() => {
    if (!wsRef.current) return;
    wsRef.current.send(JSON.stringify({
      type: 'touch',
      data: { action: 'up' },
    }));
  }, []);

  // 按键控制
  const sendKeyEvent = useCallback((key: string) => {
    if (!wsRef.current || !selectedDevice) return;
    wsRef.current.send(JSON.stringify({
      type: 'key',
      data: { key, workbench: currentWorkbench },
    }));
  }, [selectedDevice, currentWorkbench]);

  return (
    <div className="h-full flex flex-col p-4 gap-4">
      {/* 顶部工具栏 */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-4">
          <h1 className="text-2xl font-bold">虚拟手机</h1>
          <div className="flex items-center gap-2">
            <Badge variant="secondary">当前工作台: {WORKBENCHES.find(w => w.id === currentWorkbench)?.name}</Badge>
            {selectedDevice && (
              <Badge className={isConnected ? 'bg-green-500' : 'bg-red-500'}>
                {isConnected ? '已连接' : '未连接'}
              </Badge>
            )}
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" onClick={() => setIsCreateOpen(true)}>
            <Plus className="w-4 h-4 mr-2" />
            添加设备
          </Button>
          <Button variant="outline" onClick={() => refetchDevices()}>
            <RotateCcw className="w-4 h-4" />
          </Button>
        </div>
      </div>

      {/* 主内容区 */}
      <div className="flex-1 flex gap-4 min-h-0">
        {/* 左侧设备列表 */}
        <Card className="w-64 flex flex-col">
          <CardHeader className="pb-3">
            <CardTitle className="text-sm flex items-center gap-2">
              <Smartphone className="w-4 h-4" />
              设备列表 ({devices.length})
            </CardTitle>
          </CardHeader>
          <CardContent className="flex-1 overflow-auto space-y-2">
            {devices.map((device) => (
              <div
                key={device.id}
                onClick={() => setSelectedDevice(device)}
                className={cn(
                  'p-3 rounded-lg border cursor-pointer transition-colors',
                  selectedDevice?.id === device.id
                    ? 'border-primary bg-primary/5'
                    : 'hover:bg-muted'
                )}
              >
                <div className="flex items-center justify-between mb-2">
                  <span className="font-medium">{device.name}</span>
                  <div className={cn(
                    'w-2 h-2 rounded-full',
                    device.status === 'online' ? 'bg-green-500' :
                    device.status === 'busy' ? 'bg-yellow-500' : 'bg-gray-400'
                  )} />
                </div>
                <div className="text-xs text-muted-foreground space-y-1">
                  <div className="flex items-center gap-1">
                    <span>绑定:</span>
                    <div className="flex gap-0.5">
                      {device.bound_workbenches?.map((wb) => (
                        <span
                          key={wb}
                          className={cn(
                            'w-2 h-2 rounded-full',
                            WORKBENCHES.find(w => w.id === wb)?.color
                          )}
                          title={WORKBENCHES.find(w => w.id === wb)?.name}
                        />
                      ))}
                    </div>
                  </div>
                  {device.current_task && (
                    <div className="flex items-center gap-1 text-yellow-600">
                      <AlertCircle className="w-3 h-3" />
                      <span>正在执行 {device.current_task.workbench} 的任务</span>
                    </div>
                  )}
                </div>
              </div>
            ))}
          </CardContent>
        </Card>

        {/* 中间投屏区 */}
        <Card className={cn(
          'flex-1 flex flex-col',
          isFullscreen && 'fixed inset-0 z-50 rounded-none'
        )}>
          {selectedDevice ? (
            <>
              <CardHeader className="pb-3 border-b">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-3">
                    <Smartphone className="w-5 h-5 text-primary" />
                    <div>
                      <CardTitle className="text-base">{selectedDevice.name}</CardTitle>
                      <p className="text-xs text-muted-foreground">
                        {selectedDevice.model} • {selectedDevice.resolution}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    {/* 状态栏 */}
                    <div className="flex items-center gap-2 px-3 py-1 bg-black text-white rounded text-xs">
                      <span>{new Date().toLocaleTimeString()}</span>
                      <Signal className="w-3 h-3" />
                      <Wifi className="w-3 h-3" />
                      <Battery className="w-3 h-3" />
                    </div>
                    <Button
                      variant="ghost"
                      size="sm"
                      className="h-8 w-8 p-0"
                      onClick={() => setIsFullscreen(!isFullscreen)}
                    >
                      {isFullscreen ? <Minimize2 className="w-4 h-4" /> : <Maximize2 className="w-4 h-4" />}
                    </Button>
                  </div>
                </div>
              </CardHeader>

              <CardContent className="flex-1 p-0 flex">
                <Tabs value={activeTab} onValueChange={setActiveTab} className="flex-1 flex flex-col">
                  <TabsList className="w-full justify-start rounded-none border-b px-4">
                    <TabsTrigger value="screen" className="flex items-center gap-2">
                      <Smartphone className="w-4 h-4" />
                      投屏
                    </TabsTrigger>
                    <TabsTrigger value="tasks" className="flex items-center gap-2">
                      <ListTodo className="w-4 h-4" />
                      任务队列
                    </TabsTrigger>
                    <TabsTrigger value="workbenches" className="flex items-center gap-2">
                      <Users className="w-4 h-4" />
                      工作台共享
                    </TabsTrigger>
                    <TabsTrigger value="terminal" className="flex items-center gap-2">
                      <Terminal className="w-4 h-4" />
                      终端
                    </TabsTrigger>
                  </TabsList>

                  {/* 投屏标签 */}
                  <TabsContent value="screen" className="flex-1 m-0 p-4 flex gap-4">
                    {/* 手机屏幕显示区 */}
                    <div className="flex-1 flex flex-col">
                      <div
                        className={cn(
                          'flex-1 bg-muted rounded-lg border-2 border-dashed relative overflow-hidden',
                          isConnected ? 'border-primary cursor-crosshair' : 'border-border'
                        )}
                        onMouseDown={handleTouchStart}
                        onMouseUp={handleTouchEnd}
                        onMouseLeave={handleTouchEnd}
                      >
                        {frameData ? (
                          <img
                            src={`data:image/jpeg;base64,${frameData}`}
                            alt="Phone Screen"
                            className="w-full h-full object-contain"
                          />
                        ) : (
                          <div className="absolute inset-0 flex items-center justify-center text-muted-foreground">
                            <div className="text-center">
                              <Smartphone className="w-16 h-16 mx-auto mb-4 opacity-30" />
                              <p>{isConnected ? '等待画面...' : '点击连接'}</p>
                            </div>
                          </div>
                        )}

                        {/* 连接覆盖层 */}
                        {!isConnected && (
                          <div className="absolute inset-0 flex items-center justify-center bg-black/50">
                            <Button onClick={() => { /* 重新连接 */ }}>
                              <Power className="w-4 h-4 mr-2" />
                              连接设备
                            </Button>
                          </div>
                        )}

                        {/* 当前操作提示 */}
                        {selectedDevice.current_task && (
                          <div className="absolute top-4 left-4 right-4 bg-yellow-500/90 text-white px-4 py-2 rounded-lg flex items-center justify-between">
                            <span className="text-sm font-medium">
                              {selectedDevice.current_task.workbench} 正在控制此设备
                            </span>
                            <Badge variant="secondary" className="bg-white/20">
                              {selectedDevice.current_task.instruction}
                            </Badge>
                          </div>
                        )}
                      </div>

                      {/* 方向控制 */}
                      <div className="flex justify-center gap-2 mt-4">
                        <Button variant="outline" size="sm" onClick={() => sendKeyEvent('back')}>
                          <ChevronLeft className="w-4 h-4" />
                        </Button>
                        <div className="flex flex-col gap-2">
                          <Button variant="outline" size="sm" onClick={() => sendKeyEvent('up')}>
                            ↑
                          </Button>
                          <Button variant="outline" size="sm" onClick={() => sendKeyEvent('down')}>
                            ↓
                          </Button>
                        </div>
                        <Button variant="outline" size="sm" onClick={() => sendKeyEvent('recent')}>
                          <ChevronRight className="w-4 h-4" />
                        </Button>
                      </div>
                    </div>

                    {/* 右侧控制按钮 */}
                    <div className="w-16 flex flex-col items-center gap-2">
                      <Button variant="outline" size="sm" className="h-10 w-10 p-0" onClick={() => sendKeyEvent('power')}>
                        <Power className="w-4 h-4" />
                      </Button>
                      <Button variant="outline" size="sm" className="h-10 w-10 p-0" onClick={() => sendKeyEvent('home')}>
                        <div className="w-3 h-3 border-2 border-current rounded-sm" />
                      </Button>
                      <Button variant="outline" size="sm" className="h-10 w-10 p-0" onClick={() => sendKeyEvent('back')}>
                        <ChevronLeft className="w-4 h-4" />
                      </Button>
                      <Button variant="outline" size="sm" className="h-10 w-10 p-0" onClick={() => sendKeyEvent('recent')}>
                        <Square className="w-4 h-4" />
                      </Button>
                      <div className="flex-1" />
                      <Button variant="outline" size="sm" className="h-10 w-10 p-0">
                        <Touchpad className="w-4 h-4" />
                      </Button>
                    </div>
                  </TabsContent>

                  {/* 任务队列标签 */}
                  <TabsContent value="tasks" className="flex-1 m-0">
                    <VPhoneTaskPanel deviceId={selectedDevice.id} />
                  </TabsContent>

                  {/* 工作台共享标签 */}
                  <TabsContent value="workbenches" className="flex-1 m-0">
                    <VPhoneWorkbenchPanel device={selectedDevice} />
                  </TabsContent>

                  {/* 终端标签 */}
                  <TabsContent value="terminal" className="flex-1 m-0 p-4">
                    <div className="h-full bg-black rounded-lg p-4 font-mono text-sm text-green-400 overflow-auto">
                      <div className="text-muted-foreground mb-2">$ adb shell</div>
                      <div className="space-y-1">
                        <div>connected to {selectedDevice.id}</div>
                        <div>shell@android:/ $ <span className="animate-pulse">_</span></div>
                      </div>
                    </div>
                  </TabsContent>
                </Tabs>
              </CardContent>
            </>
          ) : (
            <CardContent className="flex-1 flex items-center justify-center">
              <div className="text-center text-muted-foreground">
                <Smartphone className="w-16 h-16 mx-auto mb-4 opacity-30" />
                <p>请选择或添加一个设备</p>
              </div>
            </CardContent>
          )}
        </Card>
      </div>

      {/* 创建设备对话框 */}
      <VPhoneCreateDialog open={isCreateOpen} onOpenChange={setIsCreateOpen} />
    </div>
  );
}
