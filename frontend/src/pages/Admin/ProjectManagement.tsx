import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Plus, Save, AlertCircle } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'

interface FundingRound {
  name: string
  min_ait: number
  max_ait: number
  token_price_ait: number
  discount_percent: number
  vesting_months: number
  cliff_months: number
}

export function ProjectManagement() {
  const queryClient = useQueryClient()
  const [projectData, setProjectData] = useState({
    project_id: '',
    name: '',
    description: '',
    token_symbol: '',
    total_supply: 0,
    investor_allocation_percent: 30,
    team_allocation_percent: 50,
    community_allocation_percent: 20,
    funding_target_ait: 0,
    rounds: [
      {
        name: 'Seed',
        min_ait: 0,
        max_ait: 20000,
        token_price_ait: 0.0667,
        discount_percent: 50,
        vesting_months: 12,
        cliff_months: 0,
      },
      {
        name: 'Private',
        min_ait: 20001,
        max_ait: 60000,
        token_price_ait: 0.0833,
        discount_percent: 20,
        vesting_months: 6,
        cliff_months: 0,
      },
      {
        name: 'Public',
        min_ait: 60001,
        max_ait: 100000,
        token_price_ait: 0.1,
        discount_percent: 0,
        vesting_months: 3,
        cliff_months: 0,
      },
    ] as FundingRound[],
  })

  const createProjectMutation = useMutation({
    mutationFn: async () => {
      const response = await fetch('/api/v1/admin/projects', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('adminToken')}`,
        },
        body: JSON.stringify(projectData),
      })
      if (!response.ok) throw new Error('Failed to create project')
      return response.json()
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-projects'] })
      alert('项目创建成功!')
      // 重置表单
      setProjectData({
        project_id: '',
        name: '',
        description: '',
        token_symbol: '',
        total_supply: 0,
        investor_allocation_percent: 30,
        team_allocation_percent: 50,
        community_allocation_percent: 20,
        funding_target_ait: 0,
        rounds: projectData.rounds,
      })
    },
  })

  const updateRound = (index: number, field: keyof FundingRound, value: any) => {
    const newRounds = [...projectData.rounds]
    newRounds[index] = { ...newRounds[index], [field]: value }
    setProjectData({ ...projectData, rounds: newRounds })
  }

  const addRound = () => {
    setProjectData({
      ...projectData,
      rounds: [
        ...projectData.rounds,
        {
          name: '',
          min_ait: 0,
          max_ait: 0,
          token_price_ait: 0,
          discount_percent: 0,
          vesting_months: 0,
          cliff_months: 0,
        },
      ],
    })
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Plus className="w-5 h-5" />
            创建新项目
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-6">
          {/* 基本信息 */}
          <div className="space-y-4">
            <h3 className="text-lg font-semibold">基本信息</h3>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <Label htmlFor="project_id">项目 ID *</Label>
                <Input
                  id="project_id"
                  value={projectData.project_id}
                  onChange={(e) => setProjectData({ ...projectData, project_id: e.target.value })}
                  placeholder="defi-trading-bot"
                />
              </div>
              <div>
                <Label htmlFor="name">项目名称 *</Label>
                <Input
                  id="name"
                  value={projectData.name}
                  onChange={(e) => setProjectData({ ...projectData, name: e.target.value })}
                  placeholder="DeFi Trading Bot"
                />
              </div>
            </div>

            <div>
              <Label htmlFor="description">项目描述</Label>
              <Textarea
                id="description"
                rows={3}
                value={projectData.description}
                onChange={(e) => setProjectData({ ...projectData, description: e.target.value })}
                placeholder="AI-powered DeFi trading automation platform..."
              />
            </div>
          </div>

          {/* 代币信息 */}
          <div className="space-y-4">
            <h3 className="text-lg font-semibold">代币配置</h3>
            <div className="grid grid-cols-3 gap-4">
              <div>
                <Label htmlFor="token_symbol">代币符号 *</Label>
                <Input
                  id="token_symbol"
                  value={projectData.token_symbol}
                  onChange={(e) => setProjectData({ ...projectData, token_symbol: e.target.value })}
                  placeholder="DTB"
                />
              </div>
              <div>
                <Label htmlFor="total_supply">总发行量 *</Label>
                <Input
                  id="total_supply"
                  type="number"
                  value={projectData.total_supply}
                  onChange={(e) => setProjectData({ ...projectData, total_supply: parseFloat(e.target.value) })}
                  placeholder="10000000"
                />
              </div>
              <div>
                <Label htmlFor="funding_target">融资目标 (AIT) *</Label>
                <Input
                  id="funding_target"
                  type="number"
                  value={projectData.funding_target_ait}
                  onChange={(e) => setProjectData({ ...projectData, funding_target_ait: parseFloat(e.target.value) })}
                  placeholder="100000"
                />
              </div>
            </div>

            <div className="grid grid-cols-3 gap-4">
              <div>
                <Label>投资者分配 (%)</Label>
                <Input
                  type="number"
                  value={projectData.investor_allocation_percent}
                  onChange={(e) => setProjectData({ ...projectData, investor_allocation_percent: parseFloat(e.target.value) })}
                />
              </div>
              <div>
                <Label>团队分配 (%)</Label>
                <Input
                  type="number"
                  value={projectData.team_allocation_percent}
                  onChange={(e) => setProjectData({ ...projectData, team_allocation_percent: parseFloat(e.target.value) })}
                />
              </div>
              <div>
                <Label>社区分配 (%)</Label>
                <Input
                  type="number"
                  value={projectData.community_allocation_percent}
                  onChange={(e) => setProjectData({ ...projectData, community_allocation_percent: parseFloat(e.target.value) })}
                />
              </div>
            </div>

            <Alert>
              <AlertCircle className="h-4 w-4" />
              <AlertDescription className="text-xs">
                总分配比例: {projectData.investor_allocation_percent + projectData.team_allocation_percent + projectData.community_allocation_percent}%
                (应等于 100%)
              </AlertDescription>
            </Alert>
          </div>

          {/* 融资轮次 */}
          <div className="space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="text-lg font-semibold">融资轮次配置</h3>
              <Button onClick={addRound} variant="outline" size="sm">
                <Plus className="w-4 h-4 mr-2" />
                添加轮次
              </Button>
            </div>

            {projectData.rounds.map((round, idx) => (
              <Card key={idx} className="p-4">
                <div className="grid grid-cols-7 gap-3">
                  <div>
                    <Label>轮次名称</Label>
                    <Input
                      value={round.name}
                      onChange={(e) => updateRound(idx, 'name', e.target.value)}
                      placeholder="Seed"
                    />
                  </div>
                  <div>
                    <Label>最小金额</Label>
                    <Input
                      type="number"
                      value={round.min_ait}
                      onChange={(e) => updateRound(idx, 'min_ait', parseFloat(e.target.value))}
                    />
                  </div>
                  <div>
                    <Label>最大金额</Label>
                    <Input
                      type="number"
                      value={round.max_ait}
                      onChange={(e) => updateRound(idx, 'max_ait', parseFloat(e.target.value))}
                    />
                  </div>
                  <div>
                    <Label>代币价格</Label>
                    <Input
                      type="number"
                      step="0.0001"
                      value={round.token_price_ait}
                      onChange={(e) => updateRound(idx, 'token_price_ait', parseFloat(e.target.value))}
                    />
                  </div>
                  <div>
                    <Label>折扣 (%)</Label>
                    <Input
                      type="number"
                      value={round.discount_percent}
                      onChange={(e) => updateRound(idx, 'discount_percent', parseFloat(e.target.value))}
                    />
                  </div>
                  <div>
                    <Label>归属期 (月)</Label>
                    <Input
                      type="number"
                      value={round.vesting_months}
                      onChange={(e) => updateRound(idx, 'vesting_months', parseInt(e.target.value))}
                    />
                  </div>
                  <div>
                    <Label>悬崖期 (月)</Label>
                    <Input
                      type="number"
                      value={round.cliff_months}
                      onChange={(e) => updateRound(idx, 'cliff_months', parseInt(e.target.value))}
                    />
                  </div>
                </div>
              </Card>
            ))}
          </div>

          {/* 提交按钮 */}
          <Button
            onClick={() => createProjectMutation.mutate()}
            className="w-full h-12"
            disabled={createProjectMutation.isPending}
          >
            <Save className="w-4 h-4 mr-2" />
            {createProjectMutation.isPending ? '创建中...' : '创建项目'}
          </Button>
        </CardContent>
      </Card>
    </div>
  )
}

export default ProjectManagement
