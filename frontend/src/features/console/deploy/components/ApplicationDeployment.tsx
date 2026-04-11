import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';
import { 
  Plus, 
  Activity, 
  Eye, 
  Settings, 
  Trash2, 
  Play, 
  Square,
  AlertCircle,
  CheckCircle,
  Clock,
  Server,
  Package,
  RefreshCw
} from 'lucide-react';
import { useLanguage } from '@/hooks/useLanguage';

// 应用数据接口
interface Application {
  id: string;
  name: string;
  version: string;
  type: 'web_app' | 'api_service' | 'ai_model' | 'database' | 'cache' | 'batch_job';
  status: 'deploying' | 'running' | 'stopped' | 'error';
  image: string;
  replicas: number;
  resources: ResourceRequirements;
  environment: EnvironmentVariable[];
  healthCheck: HealthCheck;
  scaling: AutoScaling;
  clusterId: string;
  createdAt: Date;
  lastDeployed: Date;
}

interface ResourceRequirements {
  requests: {
    cpu: string;
    memory: string;
  };
  limits: {
    cpu: string;
    memory: string;
  };
}

interface EnvironmentVariable {
  name: string;
  value: string;
  secret?: boolean;
}

interface HealthCheck {
  enabled: boolean;
  path: string;
  port: number;
  initialDelaySeconds: number;
  periodSeconds: number;
}

interface AutoScaling {
  enabled: boolean;
  minReplicas: number;
  maxReplicas: number;
  targetCPUUtilizationPercentage: number;
}

interface OpenHandsProject {
  id: string;
  name: string;
  description: string;
  type: 'web_app' | 'api_service' | 'ai_model';
  lastModified: Date;
  size: number;
  status: 'ready' | 'building' | 'error';
}

const ApplicationDeployment: React.FC = () => {
  const { isZh } = useLanguage();
  const [applications, setApplications] = useState<Application[]>([]);
  const [projects, setProjects] = useState<OpenHandsProject[]>([]);
  const [clusters, setClusters] = useState<any[]>([]);
  const [showDeploymentWizard, setShowDeploymentWizard] = useState(false);
  const [currentStep, setCurrentStep] = useState(0);
  const [searchTerm, setSearchTerm] = useState('');
  const [filterStatus, setFilterStatus] = useState<string>('all');

  // 模拟数据
  useEffect(() => {
    setApplications([
      {
        id: '1',
        name: 'ai-chat-app',
        version: 'v1.2.0',
        type: 'web_app',
        status: 'running',
        image: 'ai-chat-app:v1.2.0',
        replicas: 3,
        resources: {
          requests: { cpu: '500m', memory: '1Gi' },
          limits: { cpu: '1', memory: '2Gi' }
        },
        environment: [
          { name: 'API_KEY', value: '***', secret: true },
          { name: 'ENV', value: 'production' }
        ],
        healthCheck: {
          enabled: true,
          path: '/health',
          port: 8089,
          initialDelaySeconds: 30,
          periodSeconds: 10
        },
        scaling: {
          enabled: true,
          minReplicas: 2,
          maxReplicas: 10,
          targetCPUUtilizationPercentage: 70
        },
        clusterId: '1',
        createdAt: new Date('2024-01-15'),
        lastDeployed: new Date('2024-01-20')
      },
      {
        id: '2',
        name: 'ml-model-api',
        version: 'v2.1.0',
        type: 'api_service',
        status: 'running',
        image: 'ml-model-api:v2.1.0',
        replicas: 2,
        resources: {
          requests: { cpu: '1', memory: '4Gi' },
          limits: { cpu: '2', memory: '8Gi' }
        },
        environment: [
          { name: 'MODEL_PATH', value: '/models/bert' },
          { name: 'GPU_ENABLED', value: 'true' }
        ],
        healthCheck: {
          enabled: true,
          path: '/api/health',
          port: 8000,
          initialDelaySeconds: 60,
          periodSeconds: 15
        },
        scaling: {
          enabled: true,
          minReplicas: 1,
          maxReplicas: 5,
          targetCPUUtilizationPercentage: 80
        },
        clusterId: '1',
        createdAt: new Date('2024-01-10'),
        lastDeployed: new Date('2024-01-18')
      },
      {
        id: '3',
        name: 'data-processor',
        version: 'v1.0.0',
        type: 'ai_model',
        status: 'deploying',
        image: 'data-processor:v1.0.0',
        replicas: 1,
        resources: {
          requests: { cpu: '2', memory: '8Gi' },
          limits: { cpu: '4', memory: '16Gi' }
        },
        environment: [
          { name: 'BATCH_SIZE', value: '32' },
          { name: 'WORKER_THREADS', value: '4' }
        ],
        healthCheck: {
          enabled: false,
          path: '',
          port: 0,
          initialDelaySeconds: 0,
          periodSeconds: 0
        },
        scaling: {
          enabled: false,
          minReplicas: 1,
          maxReplicas: 1,
          targetCPUUtilizationPercentage: 0
        },
        clusterId: '2',
        createdAt: new Date('2024-01-22'),
        lastDeployed: new Date('2024-01-22')
      },
      {
        id: '4',
        name: 'data-processor',
        version: 'v1.0.0',
        type: 'batch_job',
        status: 'running',
        image: 'data-processor:v1.0.0',
        replicas: 1,
        resources: {
          requests: { cpu: '2', memory: '4Gi' },
          limits: { cpu: '4', memory: '8Gi' }
        },
        environment: [
          { name: 'DB_HOST', value: 'postgres-cluster' },
          { name: 'BATCH_SIZE', value: '1000' }
        ],
        healthCheck: {
          enabled: false,
          path: '',
          port: 0,
          initialDelaySeconds: 0,
          periodSeconds: 0
        },
        scaling: {
          enabled: false,
          minReplicas: 1,
          maxReplicas: 1,
          targetCPUUtilizationPercentage: 0
        },
        clusterId: '1',
        createdAt: new Date('2024-01-19'),
        lastDeployed: new Date('2024-01-21')
      },
      {
        id: '5',
        name: 'monitoring-dashboard',
        version: 'v3.2.1',
        type: 'web_app',
        status: 'running',
        image: 'monitoring-dashboard:v3.2.1',
        replicas: 2,
        resources: {
          requests: { cpu: '200m', memory: '512Mi' },
          limits: { cpu: '500m', memory: '1Gi' }
        },
        environment: [
          { name: 'PROMETHEUS_URL', value: 'http://prometheus:9090' },
          { name: 'GRAFANA_URL', value: 'http://grafana:3000' }
        ],
        healthCheck: {
          enabled: true,
          path: '/health',
          port: 3000,
          initialDelaySeconds: 10,
          periodSeconds: 5
        },
        scaling: {
          enabled: true,
          minReplicas: 1,
          maxReplicas: 5,
          targetCPUUtilizationPercentage: 80
        },
        clusterId: '1',
        createdAt: new Date('2024-01-17'),
        lastDeployed: new Date('2024-01-20')
      },
      {
        id: '6',
        name: 'notification-service',
        version: 'v1.5.0',
        type: 'api_service',
        status: 'deploying',
        image: 'notification-service:v1.5.0',
        replicas: 3,
        resources: {
          requests: { cpu: '300m', memory: '1Gi' },
          limits: { cpu: '1', memory: '2Gi' }
        },
        environment: [
          { name: 'SMTP_HOST', value: 'smtp.example.com' },
          { name: 'REDIS_URL', value: 'redis://redis-cluster:6379' }
        ],
        healthCheck: {
          enabled: true,
          path: '/health',
          port: 8089,
          initialDelaySeconds: 15,
          periodSeconds: 10
        },
        scaling: {
          enabled: true,
          minReplicas: 2,
          maxReplicas: 8,
          targetCPUUtilizationPercentage: 70
        },
        clusterId: '2',
        createdAt: new Date('2024-01-23'),
        lastDeployed: new Date('2024-01-23')
      }
    ]);

    setProjects([
      {
        id: '1',
        name: 'AI Chat Application',
        description: '基于React和Node.js的AI聊天应用',
        type: 'web_app',
        lastModified: new Date('2024-01-20'),
        size: 256,
        status: 'ready'
      },
      {
        id: '2',
        name: 'ML Model API',
        description: '机器学习模型推理API服务',
        type: 'api_service',
        lastModified: new Date('2024-01-18'),
        size: 1024,
        status: 'ready'
      },
      {
        id: '3',
        name: 'Data Processing Pipeline',
        description: '数据处理和ETL管道',
        type: 'ai_model',
        lastModified: new Date('2024-01-22'),
        size: 512,
        status: 'building'
      }
    ]);

    setClusters([
      { id: '1', name: 'production-cluster', status: 'running' },
      { id: '2', name: 'staging-cluster', status: 'running' },
      { id: '3', name: 'dev-cluster', status: 'stopped' }
    ]);
  }, []);

  const TEXT = {
    title: { zh: '应用部署', en: 'Application Deployment' },
    subtitle: { zh: '从OpenHands项目部署应用到K8S集群', en: 'Deploy applications from OpenHands projects to K8S clusters' },
    createDeployment: { zh: '创建部署', en: 'Create Deployment' },
    search: { zh: '搜索应用...', en: 'Search applications...' },
    filterStatus: { zh: '状态筛选', en: 'Filter by Status' },
    all: { zh: '全部', en: 'All' },
    running: { zh: '运行中', en: 'Running' },
    deploying: { zh: '部署中', en: 'Deploying' },
    stopped: { zh: '已停止', en: 'Stopped' },
    error: { zh: '错误', en: 'Error' },
    deploymentWizard: { zh: '部署向导', en: 'Deployment Wizard' },
    wizardDescription: { zh: '从OpenHands项目部署应用到K8S集群', en: 'Deploy applications from OpenHands projects to K8S clusters' },
    step1: { zh: '选择项目', en: 'Select Project' },
    step1Desc: { zh: '从OpenHands项目中选择要部署的应用', en: 'Select the application to deploy from OpenHands projects' },
    step2: { zh: '选择集群', en: 'Select Cluster' },
    step2Desc: { zh: '选择目标K8S集群', en: 'Select target K8S cluster' },
    step3: { zh: '配置应用', en: 'Configure Application' },
    step3Desc: { zh: '配置应用参数和资源', en: 'Configure application parameters and resources' },
    step4: { zh: '部署确认', en: 'Deploy Confirmation' },
    step4Desc: { zh: '确认部署配置并开始部署', en: 'Confirm deployment configuration and start deployment' },
    next: { zh: '下一步', en: 'Next' },
    previous: { zh: '上一步', en: 'Previous' },
    deploy: { zh: '开始部署', en: 'Start Deployment' },
    cancel: { zh: '取消', en: 'Cancel' },
    view: { zh: '查看', en: 'View' },
    manage: { zh: '管理', en: 'Manage' },
    delete: { zh: '删除', en: 'Delete' },
    start: { zh: '启动', en: 'Start' },
    stop: { zh: '停止', en: 'Stop' },
    restart: { zh: '重启', en: 'Restart' },
    type: { zh: '类型', en: 'Type' },
    version: { zh: '版本', en: 'Version' },
    replicas: { zh: '副本数', en: 'Replicas' },
    cluster: { zh: '集群', en: 'Cluster' },
    createdAt: { zh: '创建时间', en: 'Created At' },
    lastDeployed: { zh: '最后部署', en: 'Last Deployed' },
    resources: { zh: '资源', en: 'Resources' },
    environment: { zh: '环境变量', en: 'Environment' },
    healthCheck: { zh: '健康检查', en: 'Health Check' },
    autoScaling: { zh: '自动扩缩容', en: 'Auto Scaling' },
    webApp: { zh: 'Web应用', en: 'Web App' },
    apiService: { zh: 'API服务', en: 'API Service' },
    aiModel: { zh: 'AI模型', en: 'AI Model' },
    database: { zh: '数据库', en: 'Database' },
    cache: { zh: '缓存', en: 'Cache' },
    ready: { zh: '就绪', en: 'Ready' },
    building: { zh: '构建中', en: 'Building' },
    selectProject: { zh: '选择项目', en: 'Select Project' },
    selectCluster: { zh: '选择集群', en: 'Select Cluster' },
    configureApp: { zh: '配置应用', en: 'Configure Application' },
    confirmDeploy: { zh: '确认部署', en: 'Confirm Deployment' },
    usage: { zh: '使用率', en: 'Usage' }
  };

  const getStatusVariant = (status: string) => {
    switch (status) {
      case 'running': return 'default';
      case 'stopped': return 'secondary';
      case 'error': return 'destructive';
      case 'deploying': return 'outline';
      default: return 'secondary';
    }
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'running': return <CheckCircle className="h-4 w-4 text-green-600" />;
      case 'stopped': return <Square className="h-4 w-4 text-gray-600" />;
      case 'error': return <AlertCircle className="h-4 w-4 text-red-600" />;
      case 'deploying': return <RefreshCw className="h-4 w-4 text-blue-600 animate-spin" />;
      default: return <AlertCircle className="h-4 w-4 text-gray-600" />;
    }
  };

  const getTypeLabel = (type: string) => {
    switch (type) {
      case 'web_app': return TEXT.webApp[isZh ? 'zh' : 'en'];
      case 'api_service': return TEXT.apiService[isZh ? 'zh' : 'en'];
      case 'ai_model': return TEXT.aiModel[isZh ? 'zh' : 'en'];
      case 'database': return TEXT.database[isZh ? 'zh' : 'en'];
      case 'cache': return TEXT.cache[isZh ? 'zh' : 'en'];
      default: return type;
    }
  };

  const filteredApplications = applications.filter(app => {
    const matchesSearch = app.name.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesStatus = filterStatus === 'all' || app.status === filterStatus;
    return matchesSearch && matchesStatus;
  });

  const steps = [
    { title: TEXT.step1[isZh ? 'zh' : 'en'], description: TEXT.step1Desc[isZh ? 'zh' : 'en'] },
    { title: TEXT.step2[isZh ? 'zh' : 'en'], description: TEXT.step2Desc[isZh ? 'zh' : 'en'] },
    { title: TEXT.step3[isZh ? 'zh' : 'en'], description: TEXT.step3Desc[isZh ? 'zh' : 'en'] },
    { title: TEXT.step4[isZh ? 'zh' : 'en'], description: TEXT.step4Desc[isZh ? 'zh' : 'en'] }
  ];

  return (
    <div className="space-y-3">
      {/* 部署向导 */}
      {showDeploymentWizard && (
        <Card>
          <CardHeader>
            <CardTitle>{TEXT.deploymentWizard[isZh ? 'zh' : 'en']}</CardTitle>
            <CardDescription>{TEXT.wizardDescription[isZh ? 'zh' : 'en']}</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-6">
              {/* 步骤指示器 */}
              <div className="flex items-center space-x-4">
                {steps.map((step, index) => (
                  <div key={index} className="flex items-center">
                    <div className={`w-8 h-8 rounded-full flex items-center justify-center text-sm font-medium ${
                      index <= currentStep ? 'bg-blue-500 text-white' : 'bg-gray-200 text-gray-600'
                    }`}>
                      {index + 1}
                    </div>
                    <div className="ml-2">
                      <p className="text-sm font-medium">{step.title}</p>
                      <p className="text-xs text-gray-500">{step.description}</p>
                    </div>
                    {index < steps.length - 1 && (
                      <div className="w-12 h-0.5 bg-gray-200 mx-4" />
                    )}
                  </div>
                ))}
              </div>

              {/* 步骤内容 */}
              <div className="min-h-[400px] p-6 border rounded-lg">
                {currentStep === 0 && (
                  <div className="space-y-4">
                    <h3 className="text-lg font-semibold">{TEXT.step1[isZh ? 'zh' : 'en']}</h3>
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                      {projects.map(project => (
                        <Card key={project.id} className="cursor-pointer hover:shadow-md transition-shadow">
                          <CardContent className="p-4">
                            <div className="space-y-2">
                              <div className="flex items-center justify-between">
                                <h4 className="font-semibold">{project.name}</h4>
                                <Badge variant={project.status === 'ready' ? 'default' : 'outline'}>
                                  {project.status === 'ready' ? TEXT.ready[isZh ? 'zh' : 'en'] : TEXT.building[isZh ? 'zh' : 'en']}
                                </Badge>
                              </div>
                              <p className="text-sm text-gray-600">{project.description}</p>
                              <div className="flex items-center justify-between text-xs text-gray-500">
                                <span>{getTypeLabel(project.type)}</span>
                                <span>{project.size}MB</span>
                              </div>
                            </div>
                          </CardContent>
                        </Card>
                      ))}
                    </div>
                  </div>
                )}

                {currentStep === 1 && (
                  <div className="space-y-4">
                    <h3 className="text-lg font-semibold">{TEXT.step2[isZh ? 'zh' : 'en']}</h3>
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                      {clusters.map(cluster => (
                        <Card key={cluster.id} className="cursor-pointer hover:shadow-md transition-shadow">
                          <CardContent className="p-4">
                            <div className="space-y-2">
                              <div className="flex items-center justify-between">
                                <h4 className="font-semibold">{cluster.name}</h4>
                                <Badge variant={cluster.status === 'running' ? 'default' : 'secondary'}>
                                  {cluster.status}
                                </Badge>
                              </div>
                              <p className="text-sm text-gray-600">
                                {isZh ? '集群状态' : 'Cluster Status'}: {cluster.status}
                              </p>
                            </div>
                          </CardContent>
                        </Card>
                      ))}
                    </div>
                  </div>
                )}

                {currentStep === 2 && (
                  <div className="space-y-4">
                    <h3 className="text-lg font-semibold">{TEXT.step3[isZh ? 'zh' : 'en']}</h3>
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                      <div className="space-y-4">
                        <div>
                          <Label htmlFor="appName">{isZh ? '应用名称' : 'Application Name'}</Label>
                          <Input id="appName" placeholder="my-app" />
                        </div>
                        <div>
                          <Label htmlFor="replicas">{isZh ? '副本数' : 'Replicas'}</Label>
                          <Input id="replicas" type="number" defaultValue="1" min="1" />
                        </div>
                        <div>
                          <Label htmlFor="cpu">{isZh ? 'CPU请求' : 'CPU Request'}</Label>
                          <Input id="cpu" placeholder="500m" />
                        </div>
                        <div>
                          <Label htmlFor="memory">{isZh ? '内存请求' : 'Memory Request'}</Label>
                          <Input id="memory" placeholder="1Gi" />
                        </div>
                      </div>
                      <div className="space-y-4">
                        <div>
                          <Label htmlFor="envVars">{isZh ? '环境变量' : 'Environment Variables'}</Label>
                          <Textarea id="envVars" placeholder="KEY1=value1&#10;KEY2=value2" rows={4} />
                        </div>
                        <div className="flex items-center space-x-2">
                          <input type="checkbox" id="healthCheck" />
                          <Label htmlFor="healthCheck">{isZh ? '启用健康检查' : 'Enable Health Check'}</Label>
                        </div>
                        <div className="flex items-center space-x-2">
                          <input type="checkbox" id="autoScaling" />
                          <Label htmlFor="autoScaling">{isZh ? '启用自动扩缩容' : 'Enable Auto Scaling'}</Label>
                        </div>
                      </div>
                    </div>
                  </div>
                )}

                {currentStep === 3 && (
                  <div className="space-y-4">
                    <h3 className="text-lg font-semibold">{TEXT.step4[isZh ? 'zh' : 'en']}</h3>
                    <div className="p-4 bg-gray-50 rounded-lg">
                      <h4 className="font-semibold mb-2">{isZh ? '部署配置摘要' : 'Deployment Configuration Summary'}</h4>
                      <div className="space-y-2 text-sm">
                        <div className="flex justify-between">
                          <span>{isZh ? '项目' : 'Project'}:</span>
                          <span>AI Chat Application</span>
                        </div>
                        <div className="flex justify-between">
                          <span>{isZh ? '集群' : 'Cluster'}:</span>
                          <span>production-cluster</span>
                        </div>
                        <div className="flex justify-between">
                          <span>{isZh ? '应用名称' : 'App Name'}:</span>
                          <span>ai-chat-app</span>
                        </div>
                        <div className="flex justify-between">
                          <span>{isZh ? '副本数' : 'Replicas'}:</span>
                          <span>3</span>
                        </div>
                        <div className="flex justify-between">
                          <span>{isZh ? '资源' : 'Resources'}:</span>
                          <span>CPU: 500m, Memory: 1Gi</span>
                        </div>
                      </div>
                    </div>
                  </div>
                )}
              </div>

              {/* 操作按钮 */}
              <div className="flex justify-between">
                <Button 
                  variant="outline" 
                  onClick={() => setCurrentStep(Math.max(0, currentStep - 1))}
                  disabled={currentStep === 0}
                >
                  {TEXT.previous[isZh ? 'zh' : 'en']}
                </Button>
                <div className="space-x-2">
                  <Button variant="outline" onClick={() => setShowDeploymentWizard(false)}>
                    {TEXT.cancel[isZh ? 'zh' : 'en']}
                  </Button>
                  <Button 
                    onClick={() => {
                      if (currentStep === steps.length - 1) {
                        // 开始部署
                        setShowDeploymentWizard(false);
                      } else {
                        setCurrentStep(Math.min(steps.length - 1, currentStep + 1));
                      }
                    }}
                  >
                    {currentStep === steps.length - 1 ? TEXT.deploy[isZh ? 'zh' : 'en'] : TEXT.next[isZh ? 'zh' : 'en']}
                  </Button>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      {/* 应用列表 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <CardTitle className="text-base font-semibold">{TEXT.title[isZh ? 'zh' : 'en']}</CardTitle>
              <CardDescription className="text-xs text-gray-600">{TEXT.subtitle[isZh ? 'zh' : 'en']}</CardDescription>
            </div>
            <Button 
              onClick={() => setShowDeploymentWizard(true)}
              className="bg-blue-500 hover:bg-blue-600 text-white shadow-md hover:shadow-lg transform hover:scale-105 active:scale-95 transition-all duration-200"
            >
              <Plus className="w-4 h-4 mr-2" />
              {TEXT.createDeployment[isZh ? 'zh' : 'en']}
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          {/* 搜索和筛选 */}
          <div className="flex items-center space-x-4 mb-4">
            <div className="flex-1">
              <Input
                placeholder={TEXT.search[isZh ? 'zh' : 'en']}
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                className="max-w-sm"
              />
            </div>
            <Select value={filterStatus} onValueChange={setFilterStatus}>
              <SelectTrigger className="w-40">
                <SelectValue placeholder={TEXT.filterStatus[isZh ? 'zh' : 'en']} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">{TEXT.all[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="running">{TEXT.running[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="deploying">{TEXT.deploying[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="stopped">{TEXT.stopped[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="error">{TEXT.error[isZh ? 'zh' : 'en']}</SelectItem>
              </SelectContent>
            </Select>
          </div>

          {/* 应用卡片列表 - 添加滚动效果 */}
          <div className="max-h-[500px] overflow-y-auto hide-scrollbar space-y-2">
            {filteredApplications.map(app => (
              <Card key={app.id} className="hover:shadow-md transition-shadow">
                <CardContent className="p-4">
                  <div className="flex items-start justify-between">
                    <div className="space-y-2 flex-1">
                      <div className="flex items-center gap-3">
                        <h3 className="text-lg font-semibold">{app.name}</h3>
                        <div className="flex items-center gap-2">
                          {getStatusIcon(app.status)}
                          <Badge variant={getStatusVariant(app.status)}>
                            {app.status}
                          </Badge>
                        </div>
                        <Badge variant="outline">
                          {getTypeLabel(app.type)}
                        </Badge>
                        <Badge variant="outline">
                          {app.version}
                        </Badge>
                      </div>
                      
                      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm text-gray-600">
                        <div className="flex items-center gap-2">
                          <Package className="h-4 w-4" />
                          <span>{TEXT.replicas[isZh ? 'zh' : 'en']}: {app.replicas}</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <Server className="h-4 w-4" />
                          <span>{TEXT.cluster[isZh ? 'zh' : 'en']}: {clusters.find(c => c.id === app.clusterId)?.name}</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <Clock className="h-4 w-4" />
                          <span>{TEXT.createdAt[isZh ? 'zh' : 'en']}: {app.createdAt.toLocaleDateString()}</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <Activity className="h-4 w-4" />
                          <span>{TEXT.lastDeployed[isZh ? 'zh' : 'en']}: {app.lastDeployed.toLocaleDateString()}</span>
                        </div>
                      </div>

                      {/* 资源信息 */}
                      <div className="flex items-center gap-6 text-sm">
                        <div>
                          <span className="font-medium">{TEXT.resources[isZh ? 'zh' : 'en']}: </span>
                          <span>CPU: {app.resources.requests.cpu}, Memory: {app.resources.requests.memory}</span>
                        </div>
                        {app.healthCheck.enabled && (
                          <div className="flex items-center gap-1">
                            <CheckCircle className="h-4 w-4 text-green-600" />
                            <span>{TEXT.healthCheck[isZh ? 'zh' : 'en']}</span>
                          </div>
                        )}
                        {app.scaling.enabled && (
                          <div className="flex items-center gap-1">
                            <RefreshCw className="h-4 w-4 text-blue-600" />
                            <span>{TEXT.autoScaling[isZh ? 'zh' : 'en']}</span>
                          </div>
                        )}
                      </div>
                    </div>
                    
                    <div className="flex items-center gap-2 ml-4">
                      <Button 
                        size="sm" 
                        variant="outline"
                        className="hover:bg-blue-50 hover:border-blue-300 hover:text-blue-600 transform hover:scale-105 active:scale-95 transition-all duration-200"
                      >
                        <Eye className="w-4 h-4 mr-1" />
                        {TEXT.view[isZh ? 'zh' : 'en']}
                      </Button>
                      <Button 
                        size="sm" 
                        variant="outline"
                        className="hover:bg-gray-50 hover:border-gray-300 hover:text-gray-600 transform hover:scale-105 active:scale-95 transition-all duration-200"
                      >
                        <Settings className="w-4 h-4 mr-1" />
                        {TEXT.manage[isZh ? 'zh' : 'en']}
                      </Button>
                      {app.status === 'running' ? (
                        <Button 
                          size="sm" 
                          variant="outline"
                          className="hover:bg-orange-50 hover:border-orange-300 hover:text-orange-600 transform hover:scale-105 active:scale-95 transition-all duration-200"
                        >
                          <Square className="w-4 h-4 mr-1" />
                          {TEXT.stop[isZh ? 'zh' : 'en']}
                        </Button>
                      ) : (
                        <Button 
                          size="sm" 
                          variant="outline"
                          className="hover:bg-green-50 hover:border-green-300 hover:text-green-600 transform hover:scale-105 active:scale-95 transition-all duration-200"
                        >
                          <Play className="w-4 h-4 mr-1" />
                          {TEXT.start[isZh ? 'zh' : 'en']}
                        </Button>
                      )}
                      <Button 
                        size="sm" 
                        variant="outline"
                        className="hover:bg-purple-50 hover:border-purple-300 hover:text-purple-600 transform hover:scale-105 active:scale-95 transition-all duration-200"
                      >
                        <RefreshCw className="w-4 h-4 mr-1" />
                        {TEXT.restart[isZh ? 'zh' : 'en']}
                      </Button>
                      <Button 
                        size="sm" 
                        variant="outline" 
                        className="text-red-600 hover:text-red-700 hover:bg-red-50 hover:border-red-300 transform hover:scale-105 active:scale-95 transition-all duration-200"
                      >
                        <Trash2 className="w-4 h-4 mr-1" />
                        {TEXT.delete[isZh ? 'zh' : 'en']}
                      </Button>
                    </div>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
};

export default ApplicationDeployment;
