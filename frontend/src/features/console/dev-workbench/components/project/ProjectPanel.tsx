import { useState } from 'react';
import {
  FolderOpen,
  Plus,
  Star,
  Clock,
  Settings,
  Package,
  Terminal,
  ChevronRight,
  ExternalLink,
  MoreHorizontal,
  Search,
  Filter,
  Grid,
  List,
  Trash2,
  Edit,
  Copy,
  Check,
  X,
  Smartphone,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useDevWorkbenchStore } from '../../stores/devWorkbenchStore';
import { VPhoneControlCard } from '../../../vphone/components/VPhoneControlCard';
import type { Project, Dependency, Environment } from '../../types';

const PROJECT_TEMPLATES = [
  { id: 'react-ts', name: 'React + TypeScript', icon: '⚛️', type: 'typescript' as const },
  { id: 'nextjs', name: 'Next.js', icon: '▲', type: 'typescript' as const },
  { id: 'vue', name: 'Vue 3', icon: '💚', type: 'typescript' as const },
  { id: 'node', name: 'Node.js', icon: '🟢', type: 'javascript' as const },
  { id: 'python', name: 'Python', icon: '🐍', type: 'python' as const },
  { id: 'go', name: 'Go', icon: '🔵', type: 'go' as const },
  { id: 'rust', name: 'Rust', icon: '🦀', type: 'rust' as const },
  { id: 'empty', name: 'Empty Project', icon: '📁', type: 'other' as const },
];

// Mock project data (will be replaced by TanStack Query hooks later)
const mockCurrentProject: Project = {
  id: '1',
  name: 'gaas-frontend',
  description: 'GAAS Platform Frontend Application',
  path: '/project',
  type: 'typescript',
  dependencies: [
    { name: 'react', version: '^18.2.0', isDev: false },
    { name: 'react-dom', version: '^18.2.0', isDev: false },
    { name: 'typescript', version: '^5.0.0', isDev: true },
  ],
  devDependencies: [
    { name: '@types/react', version: '^18.2.0', isDev: true },
    { name: 'vite', version: '^4.0.0', isDev: true },
  ],
  scripts: {
    dev: 'vite',
    build: 'tsc && vite build',
    preview: 'vite preview',
  },
  createdAt: new Date('2024-01-01'),
  lastOpened: new Date(),
  isFavorite: true,
};

const mockRecentProjects: Project[] = [
  mockCurrentProject,
];

const mockEnvironments: Environment[] = [
  {
    id: '1',
    name: 'Development',
    variables: [
      { key: 'NODE_ENV', value: 'development', isSecret: false },
      { key: 'API_URL', value: 'http://localhost:3001', isSecret: false },
    ],
    isActive: true,
  },
  {
    id: '2',
    name: 'Production',
    variables: [
      { key: 'NODE_ENV', value: 'production', isSecret: false },
      { key: 'API_KEY', value: 'sk-***', isSecret: true },
    ],
    isActive: false,
  },
];

export function ProjectPanel() {
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [searchQuery, setSearchQuery] = useState('');
  const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);
  const [newProjectName, setNewProjectName] = useState('');
  const [selectedTemplate, setSelectedTemplate] = useState(PROJECT_TEMPLATES[0]);
  const [activeTab, setActiveTab] = useState('projects');

  const [currentProject] = useState<Project | null>(mockCurrentProject);
  const [recentProjects, setRecentProjects] = useState<Project[]>(mockRecentProjects);
  const [environments, setEnvironments] = useState<Environment[]>(mockEnvironments);

  const {
    activeEnvironmentId,
    setActiveEnvironment,
  } = useDevWorkbenchStore();

  const filteredProjects = recentProjects.filter(
    (project) =>
      project.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      project.description.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const handleCreateProject = () => {
    if (newProjectName.trim()) {
      console.log('Creating project:', newProjectName, selectedTemplate.type, selectedTemplate.id);
      setNewProjectName('');
      setIsCreateDialogOpen(false);
    }
  };

  const handleRemoveRecentProject = (projectId: string) => {
    setRecentProjects((prev) => prev.filter((p) => p.id !== projectId));
  };

  const handleAddEnvironmentVariable = (environmentId: string, key: string, value: string, isSecret = false) => {
    setEnvironments((prev) =>
      prev.map((env) =>
        env.id === environmentId
          ? { ...env, variables: [...env.variables, { key, value, isSecret }] }
          : env
      )
    );
  };

  const handleRemoveEnvironmentVariable = (environmentId: string, key: string) => {
    setEnvironments((prev) =>
      prev.map((env) =>
        env.id === environmentId
          ? { ...env, variables: env.variables.filter((v) => v.key !== key) }
          : env
      )
    );
  };

  const getProjectIcon = (type: string) => {
    const icons: Record<string, string> = {
      typescript: '🔷',
      javascript: '🟨',
      python: '🐍',
      go: '🔵',
      rust: '🦀',
      other: '📁',
    };
    return icons[type] || '📁';
  };

  const ProjectCard = ({ project }: { project: Project }) => (
    <div
      className={`p-4 rounded-lg border cursor-pointer transition-all hover:shadow-lg ${
        currentProject?.id === project.id
          ? 'bg-blue-500/10 border-blue-500/30'
          : 'bg-slate-800/50 border-slate-700 hover:border-slate-600'
      }`}
      onClick={() => console.log('Opening project:', project.id)}
    >
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <span className="text-2xl">{getProjectIcon(project.type)}</span>
          <div>
            <h4 className="font-medium text-slate-200">{project.name}</h4>
            <p className="text-xs text-slate-500 mt-0.5 line-clamp-1">{project.description}</p>
          </div>
        </div>
        <DropdownMenu>
          <DropdownMenuTrigger asChild onClick={(e) => e.stopPropagation()}>
            <Button variant="ghost" size="sm" className="h-7 w-7 p-0">
              <MoreHorizontal className="w-4 h-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onClick={() => console.log('Opening project:', project.id)}>
              <FolderOpen className="w-4 h-4 mr-2" />
              Open
            </DropdownMenuItem>
            <DropdownMenuItem>
              <Star className="w-4 h-4 mr-2" />
              {project.isFavorite ? 'Unfavorite' : 'Favorite'}
            </DropdownMenuItem>
            <DropdownMenuItem>
              <Edit className="w-4 h-4 mr-2" />
              Rename
            </DropdownMenuItem>
            <DropdownMenuItem className="text-red-400" onClick={() => handleRemoveRecentProject(project.id)}>
              <Trash2 className="w-4 h-4 mr-2" />
              Remove
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
      <div className="flex items-center gap-2 mt-3">
        <Badge variant="outline" className="text-xs">
          {project.type}
        </Badge>
        <span className="text-xs text-slate-500">
          {new Date(project.lastOpened).toLocaleDateString()}
        </span>
      </div>
    </div>
  );

  const ProjectListItem = ({ project }: { project: Project }) => (
    <div
      className={`flex items-center gap-3 p-3 rounded-lg border cursor-pointer transition-all ${
        currentProject?.id === project.id
          ? 'bg-blue-500/10 border-blue-500/30'
          : 'bg-slate-800/50 border-slate-700 hover:border-slate-600'
      }`}
      onClick={() => console.log('Opening project:', project.id)}
    >
      <span className="text-xl">{getProjectIcon(project.type)}</span>
      <div className="flex-1 min-w-0">
        <h4 className="font-medium text-slate-200">{project.name}</h4>
        <p className="text-xs text-slate-500 truncate">{project.description}</p>
      </div>
      <Badge variant="outline" className="text-xs">
        {project.type}
      </Badge>
      <span className="text-xs text-slate-500">
        {new Date(project.lastOpened).toLocaleDateString()}
      </span>
    </div>
  );

  const DependencyList = ({ dependencies, title }: { dependencies: Dependency[]; title: string }) => (
    <div className="space-y-2">
      <h4 className="text-sm font-medium text-slate-300">{title}</h4>
      <div className="space-y-1">
        {dependencies.map((dep) => (
          <div
            key={dep.name}
            className="flex items-center justify-between p-2 rounded bg-slate-800/50"
          >
            <div className="flex items-center gap-2">
              <Package className="w-4 h-4 text-slate-400" />
              <span className="text-sm text-slate-300">{dep.name}</span>
            </div>
            <div className="flex items-center gap-2">
              <span className="text-xs text-slate-500 font-mono">{dep.version}</span>
              {dep.outdated && (
                <Badge variant="outline" className="text-xs text-yellow-400">
                  Update available
                </Badge>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  );

  const EnvironmentPanel = () => {
    const [newVarKey, setNewVarKey] = useState('');
    const [newVarValue, setNewVarValue] = useState('');
    const [isSecret, setIsSecret] = useState(false);

    const activeEnv = environments.find((e) => e.id === activeEnvironmentId);

    const handleAddVariable = () => {
      if (newVarKey.trim() && activeEnvironmentId) {
        handleAddEnvironmentVariable(activeEnvironmentId, newVarKey, newVarValue, isSecret);
        setNewVarKey('');
        setNewVarValue('');
        setIsSecret(false);
      }
    };

    return (
      <div className="space-y-4">
        <div className="flex items-center gap-2">
          {environments.map((env) => (
            <Button
              key={env.id}
              variant={activeEnvironmentId === env.id ? 'default' : 'outline'}
              size="sm"
              onClick={() => setActiveEnvironment(env.id)}
            >
              {env.name}
            </Button>
          ))}
        </div>

        {activeEnv && (
          <>
            <div className="flex gap-2">
              <Input
                placeholder="KEY"
                value={newVarKey}
                onChange={(e) => setNewVarKey(e.target.value)}
                className="flex-1 bg-slate-800 border-slate-700"
              />
              <Input
                placeholder="VALUE"
                type={isSecret ? 'password' : 'text'}
                value={newVarValue}
                onChange={(e) => setNewVarValue(e.target.value)}
                className="flex-1 bg-slate-800 border-slate-700"
              />
              <Button variant="outline" size="sm" onClick={() => setIsSecret(!isSecret)}>
                {isSecret ? '🔒' : '🔓'}
              </Button>
              <Button size="sm" onClick={handleAddVariable}>
                <Plus className="w-4 h-4" />
              </Button>
            </div>

            <div className="space-y-2">
              {activeEnv.variables.map((variable) => (
                <div
                  key={variable.key}
                  className="flex items-center justify-between p-2 rounded bg-slate-800/50"
                >
                  <div className="flex items-center gap-2">
                    <span className="text-sm font-medium text-slate-300">{variable.key}</span>
                    {variable.isSecret && <span className="text-xs">🔒</span>}
                  </div>
                  <div className="flex items-center gap-2">
                    <span className="text-sm text-slate-500">
                      {variable.isSecret ? '••••••••' : variable.value}
                    </span>
                    <Button
                      variant="ghost"
                      size="sm"
                      className="h-6 w-6 p-0"
                      onClick={() => handleRemoveEnvironmentVariable(activeEnv.id, variable.key)}
                    >
                      <X className="w-3 h-3" />
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          </>
        )}
      </div>
    );
  };

  return (
    <div className="h-full flex flex-col bg-slate-900 border-l border-slate-800">
      <Tabs value={activeTab} onValueChange={setActiveTab} className="flex-1 flex flex-col">
        <TabsList className="w-full justify-start rounded-none border-b border-slate-800 bg-slate-900/50 p-0 h-10">
          <TabsTrigger value="projects" className="rounded-none data-[state=active]:bg-slate-800">
            <FolderOpen className="w-4 h-4 mr-2" />
            Projects
          </TabsTrigger>
          <TabsTrigger value="dependencies" className="rounded-none data-[state=active]:bg-slate-800">
            <Package className="w-4 h-4 mr-2" />
            Dependencies
          </TabsTrigger>
          <TabsTrigger value="environment" className="rounded-none data-[state=active]:bg-slate-800">
            <Settings className="w-4 h-4 mr-2" />
            Environment
          </TabsTrigger>
          <TabsTrigger value="vphone" className="rounded-none data-[state=active]:bg-slate-800">
            <Smartphone className="w-4 h-4 mr-2" />
            VPhone
          </TabsTrigger>
        </TabsList>

        <TabsContent value="projects" className="flex-1 flex flex-col m-0 p-0">
          <div className="flex items-center justify-between p-3 border-b border-slate-800">
            <div className="flex items-center gap-2 flex-1">
              <Search className="w-4 h-4 text-slate-500" />
              <Input
                placeholder="Search projects..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="flex-1 bg-slate-800 border-slate-700 h-8"
              />
            </div>
            <div className="flex items-center gap-2 ml-2">
              <Button
                variant="ghost"
                size="sm"
                className={viewMode === 'grid' ? 'bg-slate-800' : ''}
                onClick={() => setViewMode('grid')}
              >
                <Grid className="w-4 h-4" />
              </Button>
              <Button
                variant="ghost"
                size="sm"
                className={viewMode === 'list' ? 'bg-slate-800' : ''}
                onClick={() => setViewMode('list')}
              >
                <List className="w-4 h-4" />
              </Button>
              <Dialog open={isCreateDialogOpen} onOpenChange={setIsCreateDialogOpen}>
                <DialogTrigger asChild>
                  <Button size="sm">
                    <Plus className="w-4 h-4 mr-2" />
                    New Project
                  </Button>
                </DialogTrigger>
                <DialogContent className="bg-slate-900 border-slate-700">
                  <DialogHeader>
                    <DialogTitle>Create New Project</DialogTitle>
                    <DialogDescription>
                      Choose a template and name for your new project.
                    </DialogDescription>
                  </DialogHeader>
                  <div className="space-y-4 py-4">
                    <Input
                      placeholder="Project name"
                      value={newProjectName}
                      onChange={(e) => setNewProjectName(e.target.value)}
                      className="bg-slate-800 border-slate-700"
                    />
                    <div className="grid grid-cols-2 gap-2">
                      {PROJECT_TEMPLATES.map((template) => (
                        <button
                          key={template.id}
                          className={`flex items-center gap-2 p-3 rounded-lg border text-left transition-colors ${
                            selectedTemplate.id === template.id
                              ? 'bg-blue-500/20 border-blue-500/30'
                              : 'bg-slate-800/50 border-slate-700 hover:border-slate-600'
                          }`}
                          onClick={() => setSelectedTemplate(template)}
                        >
                          <span className="text-xl">{template.icon}</span>
                          <span className="text-sm text-slate-200">{template.name}</span>
                        </button>
                      ))}
                    </div>
                  </div>
                  <DialogFooter>
                    <Button variant="outline" onClick={() => setIsCreateDialogOpen(false)}>
                      Cancel
                    </Button>
                    <Button onClick={handleCreateProject} disabled={!newProjectName.trim()}>
                      Create
                    </Button>
                  </DialogFooter>
                </DialogContent>
              </Dialog>
            </div>
          </div>

          <ScrollArea className="flex-1">
            <div className="p-3">
              {viewMode === 'grid' ? (
                <div className="grid grid-cols-2 gap-3">
                  {filteredProjects.map((project) => (
                    <ProjectCard key={project.id} project={project} />
                  ))}
                </div>
              ) : (
                <div className="space-y-2">
                  {filteredProjects.map((project) => (
                    <ProjectListItem key={project.id} project={project} />
                  ))}
                </div>
              )}
            </div>
          </ScrollArea>
        </TabsContent>

        <TabsContent value="dependencies" className="flex-1 m-0 p-0">
          <ScrollArea className="h-full">
            <div className="p-4 space-y-6">
              {currentProject ? (
                <>
                  <DependencyList dependencies={currentProject.dependencies} title="Dependencies" />
                  <DependencyList dependencies={currentProject.devDependencies} title="Dev Dependencies" />
                </>
              ) : (
                <div className="text-center py-8 text-slate-500">
                  <Package className="w-12 h-12 mx-auto mb-4 opacity-50" />
                  <p>Open a project to view dependencies</p>
                </div>
              )}
            </div>
          </ScrollArea>
        </TabsContent>

        <TabsContent value="environment" className="flex-1 m-0 p-0">
          <ScrollArea className="h-full">
            <div className="p-4">
              <EnvironmentPanel />
            </div>
          </ScrollArea>
        </TabsContent>

        <TabsContent value="vphone" className="flex-1 m-0 p-0">
          <ScrollArea className="h-full">
            <div className="p-4">
              <VPhoneControlCard
                workbenchType="dev"
                projectId={currentProject?.id || 'default'}
                isZh={true}
              />
            </div>
          </ScrollArea>
        </TabsContent>
      </Tabs>
    </div>
  );
}

export default ProjectPanel;
