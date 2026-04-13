// OpenClaw Plugin Management Page
import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { openclawApi, OpenClawPlugin, Task, PluginStatus, PluginRole } from '@/services/api/openclaw';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { toast } from '@/hooks/use-toast';
import { Plug, Server, Cpu, MemoryStick, HardDrive, Gauge, CheckCircle2, XCircle, AlertCircle, Loader2, RefreshCw, Play, Pause, Trash2, Plus, Zap, ListTodo } from 'lucide-react';

const StatusBadge = ({ status }: { status: PluginStatus }) => {
  const statusConfig = {
    connected: { color: 'bg-green-500', icon: CheckCircle2, text: 'Connected' },
    disconnected: { color: 'bg-gray-500', icon: XCircle, text: 'Disconnected' },
    connecting: { color: 'bg-yellow-500', icon: Loader2, text: 'Connecting' },
    error: { color: 'bg-red-500', icon: AlertCircle, text: 'Error' },
  };
  const config = statusConfig[status] || statusConfig.disconnected;
  const Icon = config.icon;

  return (
    <Badge className={`${config.color} text-white flex items-center gap-1`}>
      <Icon className="w-3 h-3" />
      {config.text}
    </Badge>
  );
};

const RoleBadge = ({ role }: { role: PluginRole }) => {
  const roleConfig = {
    worker: { color: 'bg-blue-500', text: 'Worker' },
    master: { color: 'bg-purple-500', text: 'Master' },
    hybrid: { color: 'bg-orange-500', text: 'Hybrid' },
  };
  const config = roleConfig[role] || roleConfig.worker;
  return <Badge className={`${config.color} text-white`}>{config.text}</Badge>;
};

const RegisterPluginDialog = ({ onRegister }: { onRegister: (data: any) => void }) => {
  const [open, setOpen] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    endpoint: '',
    role: 'worker' as PluginRole,
    version: '1.0.0',
  });

  const handleSubmit = () => {
    onRegister(formData);
    setOpen(false);
    setFormData({ name: '', endpoint: '', role: 'worker', version: '1.0.0' });
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button className="gap-2">
          <Plus className="w-4 h-4" />
          Register Plugin
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-[425px]">
        <DialogHeader>
          <DialogTitle>Register OpenClaw Plugin</DialogTitle>
          <DialogDescription>Connect a new OpenClaw instance to the GAAS platform.</DialogDescription>
        </DialogHeader>
        <div className="grid gap-4 py-4">
          <div className="grid gap-2">
            <Label htmlFor="name">Plugin Name</Label>
            <Input
              id="name"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              placeholder="My OpenClaw Instance"
            />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="endpoint">Endpoint URL</Label>
            <Input
              id="endpoint"
              value={formData.endpoint}
              onChange={(e) => setFormData({ ...formData, endpoint: e.target.value })}
              placeholder="http://localhost:2026"
            />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="role">Role</Label>
            <Select
              value={formData.role}
              onValueChange={(value) => setFormData({ ...formData, role: value as PluginRole })}
            >
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="worker">Worker (Execute tasks)</SelectItem>
                <SelectItem value="master">Master (Distribute tasks)</SelectItem>
                <SelectItem value="hybrid">Hybrid (Both)</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
          <Button onClick={handleSubmit} disabled={!formData.name || !formData.endpoint}>Register</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
};

export default function OpenClawPage() {
  const queryClient = useQueryClient();
  const [activeTab, setActiveTab] = useState('plugins');

  const { data: pluginsData, isLoading: isLoadingPlugins, refetch: refetchPlugins } = useQuery({
    queryKey: ['openclaw-plugins'],
    queryFn: () => openclawApi.listPlugins(),
  });

  const { data: tasksData, isLoading: isLoadingTasks } = useQuery({
    queryKey: ['openclaw-tasks'],
    queryFn: () => openclawApi.listTasks(),
  });

  const registerMutation = useMutation({
    mutationFn: openclawApi.registerPlugin,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['openclaw-plugins'] });
      toast({ title: 'Plugin registered', description: 'The OpenClaw plugin has been registered successfully.' });
    },
    onError: (error: Error) => {
      toast({ title: 'Registration failed', description: error.message, variant: 'destructive' });
    },
  });

  const connectMutation = useMutation({
    mutationFn: openclawApi.connectPlugin,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['openclaw-plugins'] });
      toast({ title: 'Plugin connected', description: 'The plugin is now connected.' });
    },
    onError: (error: Error) => {
      toast({ title: 'Connection failed', description: error.message, variant: 'destructive' });
    },
  });

  const disconnectMutation = useMutation({
    mutationFn: (pluginId: string) => openclawApi.disconnectPlugin(pluginId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['openclaw-plugins'] });
      toast({ title: 'Plugin disconnected', description: 'The plugin has been disconnected.' });
    },
    onError: (error: Error) => {
      toast({ title: 'Disconnection failed', description: error.message, variant: 'destructive' });
    },
  });

  const unregisterMutation = useMutation({
    mutationFn: openclawApi.unregisterPlugin,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['openclaw-plugins'] });
      toast({ title: 'Plugin unregistered', description: 'The plugin has been removed.' });
    },
    onError: (error: Error) => {
      toast({ title: 'Unregister failed', description: error.message, variant: 'destructive' });
    },
  });

  const plugins = pluginsData?.plugins || [];
  const tasks = tasksData?.tasks || [];
  const connectedCount = plugins.filter((p: OpenClawPlugin) => p.status === 'connected').length;
  const activeTasksCount = tasks.filter((t: Task) => t.status === 'running').length;

  const PluginCard = ({ plugin }: { plugin: OpenClawPlugin }) => (
    <Card className="hover:shadow-lg transition-shadow">
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between">
          <div>
            <CardTitle className="text-lg flex items-center gap-2">
              <Server className="w-5 h-5" />
              {plugin.name}
            </CardTitle>
            <CardDescription className="text-xs mt-1">ID: {plugin.id}</CardDescription>
          </div>
          <div className="flex flex-col gap-1">
            <StatusBadge status={plugin.status} />
            <RoleBadge role={plugin.role} />
          </div>
        </div>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="grid grid-cols-2 gap-2 text-sm">
          <div className="flex items-center gap-2 text-muted-foreground">
            <Cpu className="w-4 h-4" />
            <span>{plugin.resources?.cpu || 'N/A'}</span>
          </div>
          <div className="flex items-center gap-2 text-muted-foreground">
            <MemoryStick className="w-4 h-4" />
            <span>{plugin.resources?.memory || 'N/A'}</span>
          </div>
          <div className="flex items-center gap-2 text-muted-foreground">
            <HardDrive className="w-4 h-4" />
            <span>{plugin.resources?.storage || 'N/A'}</span>
          </div>
          <div className="flex items-center gap-2 text-muted-foreground">
            <Gauge className="w-4 h-4" />
            <span>{plugin.resources?.network_speed || 'N/A'}</span>
          </div>
        </div>
        <div className="bg-muted rounded-lg p-3 space-y-2">
          <div className="flex justify-between text-sm">
            <span className="text-muted-foreground">Tasks</span>
            <span className="font-medium">{plugin.stats?.completed_tasks || 0} / {plugin.stats?.total_tasks || 0}</span>
          </div>
          <div className="flex justify-between text-sm">
            <span className="text-muted-foreground">Success Rate</span>
            <span className="font-medium">{((plugin.stats?.success_rate || 0) * 100).toFixed(1)}%</span>
          </div>
        </div>
        <div className="flex gap-2">
          {plugin.status === 'connected' ? (
            <Button variant="outline" size="sm" className="flex-1" onClick={() => disconnectMutation.mutate(plugin.id)} disabled={disconnectMutation.isPending}>
              {disconnectMutation.isPending ? <Loader2 className="w-4 h-4 mr-1 animate-spin" /> : <Pause className="w-4 h-4 mr-1" />}
              Disconnect
            </Button>
          ) : (
            <Button size="sm" className="flex-1" onClick={() => connectMutation.mutate(plugin.id)} disabled={connectMutation.isPending || plugin.status === 'connecting'}>
              {connectMutation.isPending ? <Loader2 className="w-4 h-4 mr-1 animate-spin" /> : <Play className="w-4 h-4 mr-1" />}
              Connect
            </Button>
          )}
          <Button variant="destructive" size="sm" onClick={() => unregisterMutation.mutate(plugin.id)} disabled={unregisterMutation.isPending}>
            {unregisterMutation.isPending ? <Loader2 className="w-4 h-4 animate-spin" /> : <Trash2 className="w-4 h-4" />}
          </Button>
        </div>
      </CardContent>
    </Card>
  );

  return (
    <div className="container mx-auto py-6 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold flex items-center gap-3">
            <Plug className="w-8 h-8" />
            OpenClaw Plugins
          </h1>
          <p className="text-muted-foreground mt-1">Manage distributed AI task execution across OpenClaw instances</p>
        </div>
        <div className="flex items-center gap-3">
          <Button variant="outline" size="icon" onClick={() => refetchPlugins()}>
            <RefreshCw className="w-4 h-4" />
          </Button>
          <RegisterPluginDialog onRegister={registerMutation.mutate} />
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-muted-foreground">Total Plugins</p>
                <p className="text-2xl font-bold">{plugins.length}</p>
              </div>
              <Server className="w-8 h-8 text-muted-foreground" />
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-muted-foreground">Connected</p>
                <p className="text-2xl font-bold text-green-600">{connectedCount}</p>
              </div>
              <Plug className="w-8 h-8 text-green-500" />
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-muted-foreground">Active Tasks</p>
                <p className="text-2xl font-bold text-blue-600">{activeTasksCount}</p>
              </div>
              <Loader2 className="w-8 h-8 text-blue-500" />
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-muted-foreground">Total Tasks</p>
                <p className="text-2xl font-bold">{tasks.length}</p>
              </div>
              <ListTodo className="w-8 h-8 text-muted-foreground" />
            </div>
          </CardContent>
        </Card>
      </div>

      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="plugins" className="gap-2"><Server className="w-4 h-4" /> Plugins</TabsTrigger>
          <TabsTrigger value="tasks" className="gap-2"><ListTodo className="w-4 h-4" /> Tasks</TabsTrigger>
          <TabsTrigger value="discovery" className="gap-2"><Zap className="w-4 h-4" /> Discovery</TabsTrigger>
        </TabsList>

        <TabsContent value="plugins" className="mt-6">
          {isLoadingPlugins ? (
            <div className="flex items-center justify-center h-64">
              <Loader2 className="w-8 h-8 animate-spin text-muted-foreground" />
            </div>
          ) : plugins.length === 0 ? (
            <Card>
              <CardContent className="flex flex-col items-center justify-center py-12">
                <Plug className="w-12 h-12 text-muted-foreground mb-4" />
                <h3 className="text-lg font-medium">No plugins registered</h3>
                <p className="text-muted-foreground text-sm mt-1">Register your first OpenClaw plugin to get started.</p>
                <RegisterPluginDialog onRegister={registerMutation.mutate} />
              </CardContent>
            </Card>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              {plugins.map((plugin: OpenClawPlugin) => <PluginCard key={plugin.id} plugin={plugin} />)}
            </div>
          )}
        </TabsContent>

        <TabsContent value="tasks" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2"><ListTodo className="w-5 h-5" /> Task History</CardTitle>
              <CardDescription>View and manage distributed task execution</CardDescription>
            </CardHeader>
            <CardContent>
              {isLoadingTasks ? (
                <div className="flex items-center justify-center h-64"><Loader2 className="w-8 h-8 animate-spin text-muted-foreground" /></div>
              ) : tasks.length === 0 ? (
                <div className="flex flex-col items-center justify-center h-64 text-muted-foreground">
                  <ListTodo className="w-12 h-12 mb-4" />
                  <p>No tasks found</p>
                </div>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>ID</TableHead>
                      <TableHead>Type</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead>Priority</TableHead>
                      <TableHead>Created</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {tasks.map((task: Task) => (
                      <TableRow key={task.id}>
                        <TableCell className="font-mono text-xs">{task.id.slice(0, 8)}...</TableCell>
                        <TableCell className="capitalize">{task.type.replace('_', ' ')}</TableCell>
                        <TableCell><Badge>{task.status}</Badge></TableCell>
                        <TableCell>{task.priority}</TableCell>
                        <TableCell>{new Date(task.created_at).toLocaleString()}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="discovery" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2"><Zap className="w-5 h-5" /> Plugin Discovery</CardTitle>
              <CardDescription>Discover available OpenClaw workers for task distribution</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="flex flex-col items-center justify-center py-12 text-muted-foreground">
                <Zap className="w-12 h-12 mb-4" />
                <h3 className="text-lg font-medium">Discovery Service</h3>
                <p className="text-sm mt-1 max-w-md text-center">Automatically discover and connect to available OpenClaw instances in your network.</p>
                <Button className="mt-4 gap-2" onClick={() => refetchPlugins()}>
                  <RefreshCw className="w-4 h-4" />
                  Scan for Plugins
                </Button>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
