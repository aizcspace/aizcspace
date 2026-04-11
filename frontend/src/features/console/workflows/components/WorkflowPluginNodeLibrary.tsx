/**
 * 工作流插件节点库组件
 * 显示可用的工作流插件，支持安装和添加到工作流
 */

import { useState, useEffect, useCallback } from 'react'
import { Plug, Download, Check } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  listWorkflowPlugins,
  installWorkflowPlugin,
  listInstalledWorkflowPlugins,
  type WorkflowPlugin,
} from '@/services/workflow-plugins'
import { useLanguage } from '@/context/LanguageContext'

interface WorkflowPluginNodeLibraryProps {
  onNodeSelect: (nodeType: string, data: any) => void
  onConfigureNode?: (data: any) => void
  onTestNode?: (data: any) => void
}

export default function WorkflowPluginNodeLibrary({
  onNodeSelect,
}: WorkflowPluginNodeLibraryProps) {
  const { isZh } = useLanguage()
  const [plugins, setPlugins] = useState<WorkflowPlugin[]>([])
  const [installedPlugins, setInstalledPlugins] = useState<WorkflowPlugin[]>([])
  const [loading, setLoading] = useState(false)
  const [category, setCategory] = useState<'all' | 'trigger' | 'tool'>('all')
  const [search, setSearch] = useState('')
  const [installing, setInstalling] = useState<Record<string, boolean>>({})
  const [error, setError] = useState<string | null>(null)

  const loadPlugins = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const items = await listWorkflowPlugins({
        category: category === 'all' ? undefined : category,
        search: search || undefined,
      })
      setPlugins(Array.isArray(items) ? items : [])
    } catch (err: any) {
      console.error('Failed to load plugins:', err)
      setError(err.message || (isZh ? '加载插件失败' : 'Failed to load plugins'))
      setPlugins([])
    } finally {
      setLoading(false)
    }
  }, [category, search, isZh])

  const loadInstalledPlugins = useCallback(async () => {
    try {
      const items = await listInstalledWorkflowPlugins()
      setInstalledPlugins(Array.isArray(items) ? items : [])
    } catch (err: any) {
      console.error('Failed to load installed plugins:', err)
      setInstalledPlugins([])
    }
  }, [])

  // 加载插件列表
  useEffect(() => {
    loadPlugins()
    loadInstalledPlugins()
  }, [loadPlugins, loadInstalledPlugins])

  const handleInstall = async (plugin: WorkflowPlugin) => {
    setInstalling(prev => ({ ...prev, [plugin.unique_identifier]: true }))
    try {
      const result = await installWorkflowPlugin(plugin.unique_identifier)
      if (result.success) {
        await loadInstalledPlugins()
        await loadPlugins()
      } else {
        alert(result.message || (isZh ? '安装失败' : 'Installation failed'))
      }
    } catch (error: any) {
      alert(error.message || (isZh ? '安装失败' : 'Installation failed'))
    } finally {
      setInstalling(prev => ({ ...prev, [plugin.unique_identifier]: false }))
    }
  }

  const isInstalled = (plugin: WorkflowPlugin) => {
    return installedPlugins.some(
      p => p.unique_identifier === plugin.unique_identifier
    )
  }

  const handleAddTriggerPlugin = (plugin: WorkflowPlugin, event: any) => {
    onNodeSelect('plugin.trigger', {
      pluginId: plugin.plugin_id,
      pluginUniqueIdentifier: plugin.unique_identifier,
      pluginName: plugin.name,
      triggerName: event.name,
      config: {
        pluginId: plugin.plugin_id,
        pluginUniqueIdentifier: plugin.unique_identifier,
        pluginName: plugin.name,
        triggerName: event.name,
        parameters: {},
      },
    })
  }

  const handleAddTool = (plugin: WorkflowPlugin) => {
    const tool = plugin.manifest?.tool
    if (!tool) return

    onNodeSelect('plugin.tool', {
      pluginId: plugin.plugin_id,
      pluginUniqueIdentifier: plugin.unique_identifier,
      pluginName: plugin.name,
      toolName: tool.name,
      config: {
        pluginId: plugin.plugin_id,
        pluginUniqueIdentifier: plugin.unique_identifier,
        pluginName: plugin.name,
        toolName: tool.name,
        parameters: {},
      },
    })
  }

  const filteredPlugins = plugins.filter(p => {
    if (category !== 'all' && p.category !== category) return false
    if (search && !p.name.toLowerCase().includes(search.toLowerCase())) return false
    return true
  })

  return (
    <div className="px-2 py-2 h-full flex flex-col relative">
      {/* 搜索和筛选 */}
      <div className="mb-2 space-y-2">
        <Input
          placeholder={isZh ? '搜索插件...' : 'Search plugins...'}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="h-8 text-xs"
        />
        <Select value={category} onValueChange={(v: any) => setCategory(v)}>
          <SelectTrigger className="h-8 text-xs">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
            <SelectItem value="trigger">{isZh ? '触发器' : 'Trigger'}</SelectItem>
            <SelectItem value="tool">{isZh ? '工具' : 'Tool'}</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {/* 插件列表 */}
      <div className="flex-1 overflow-auto space-y-2">
        {error && (
          <div className="text-center py-4 text-red-500 text-xs bg-red-50 rounded p-2">
            {error}
          </div>
        )}
        {loading ? (
          <div className="text-center py-8 text-gray-500 text-xs">
            {isZh ? '加载中...' : 'Loading...'}
          </div>
        ) : filteredPlugins.length === 0 ? (
          <div className="text-center py-8 text-gray-500 text-xs">
            {isZh ? '未找到插件' : 'No plugins found'}
          </div>
        ) : (
          filteredPlugins.map((plugin) => {
            const installed = isInstalled(plugin)
            const isInstallingPlugin = installing[plugin.unique_identifier]

            return (
              <div
                key={plugin.unique_identifier}
                className="border rounded-lg p-2 space-y-2 bg-white"
              >
                <div className="flex items-start gap-2">
                  <Plug className="w-4 h-4 text-purple-600 mt-0.5 flex-shrink-0" />
                  <div className="flex-1 min-w-0">
                    <div className="font-medium text-xs truncate">{isZh ? plugin.name : (plugin.nameEn || plugin.name)}</div>
                    <div className="text-[10px] text-gray-500 truncate">
                      {plugin.author} · v{plugin.version}
                    </div>
                  </div>
                  {installed && (
                    <Check className="w-4 h-4 text-green-600 flex-shrink-0" />
                  )}
                </div>

                {/* 触发器插件 */}
                {plugin.manifest?.trigger?.events && Array.isArray(plugin.manifest.trigger.events) && plugin.manifest.trigger.events.length > 0 && (
                  <div className="space-y-1">
                    <div className="text-[10px] font-medium text-gray-600">
                      {isZh ? '触发器事件：' : 'Trigger Events:'}
                    </div>
                    {plugin.manifest.trigger.events.map((event: any) => (
                      <Button
                        key={event.name || Math.random()}
                        size="sm"
                        variant="outline"
                        className="w-full h-7 text-xs justify-start"
                        onClick={() => handleAddTriggerPlugin(plugin, event)}
                        disabled={!installed}
                      >
                        <span className="truncate">{isZh ? (event.display_name || event.name) : (event.display_name_en || event.display_name || event.name || 'Unknown')}</span>
                      </Button>
                    ))}
                  </div>
                )}

                {/* 工具插件 */}
                {plugin.manifest?.tool && (
                  <Button
                    size="sm"
                    variant="outline"
                    className="w-full h-7 text-xs"
                    onClick={() => handleAddTool(plugin)}
                    disabled={!installed}
                  >
                    {isZh ? '添加工具' : 'Add Tool'}
                  </Button>
                )}

                {/* 安装按钮 */}
                {!installed && (
                  <Button
                    size="sm"
                    variant="default"
                    className="w-full h-7 text-xs"
                    onClick={() => handleInstall(plugin)}
                    disabled={isInstallingPlugin}
                  >
                    {isInstallingPlugin ? (
                      <span>{isZh ? '安装中...' : 'Installing...'}</span>
                    ) : (
                      <>
                        <Download className="w-3 h-3 mr-1" />
                        {isZh ? '安装' : 'Install'}
                      </>
                    )}
                  </Button>
                )}
              </div>
            )
          })
        )}
      </div>
    </div>
  )
}

