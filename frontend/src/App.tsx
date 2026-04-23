import { BrowserRouter as Router, Routes, Route, Navigate, useNavigate } from 'react-router-dom';
import { WagmiProvider } from 'wagmi';
import { LanguageProvider } from './context/LanguageContext';
import { config } from './lib/wagmi';
import { Navigation } from './components/Navigation';
import { Footer } from './components/Footer';
import { HomePage } from './components/HomePage';
import { LoginPage } from './features/auth/LoginPage';
import { AdminLoginPage } from './features/auth/AdminLoginPage';
import { PasswordSetupPage } from './features/auth/PasswordSetupPage';
import { AuthCallbackPage } from './features/auth/AuthCallbackPage';
import { SocialBindingPage } from './features/auth/SocialBindingPage';
import { ConsoleLayout } from './features/console/ConsoleLayout';
import { DashboardPage } from './features/console/DashboardPage';
import PersonalSettingsPage from './features/console/personal/PersonalSettingsPage';
import SimpleSettingsPage from './features/console/personal/SimpleSettingsPage';
import { AdminLayout } from './features/admin/AdminLayout';
import KnowledgePage from './features/console/knowledge/KnowledgePage';
import { KnowledgeTestPage } from './features/console/knowledge/TestPage';
import TestMarketplace from './pages/marketplace/TestMarketplace';
import { AdminDashboardPage } from './features/admin/AdminDashboardPage';
import ProjectsListPage from './features/console/projects/ProjectsListPage';
import ProjectDetailPage from './features/console/projects/ProjectDetailPage';
import CreateProjectWizard from './features/console/projects/CreateProjectWizard';
import { RepoConfigPage, WorkflowConfigPage, AgentsConfigPage, KnowledgeGraphPage, UploadDocsPage, UploadVideoPage, ParticipationNoticePage, InvestmentNoticePage } from './features/console/projects/ProjectSubpages';
import ProjectReviewListPage from './features/admin/ProjectReviewListPage';
import ProjectReviewDetailPage from './features/admin/ProjectReviewDetailPage';
import { AdminUsersPage } from './features/admin/AdminUsersPage';
import AdminTenantsPage from './features/admin/AdminTenantsPage';
import AdminOrgsPage from './features/admin/AdminOrgsPage';
import AdminModelsPage from './features/admin/AdminModelsPage';
import AdminAIModelsPage from './features/admin/AdminAIModelsPage';
import AdminExternalApiPage from './features/admin/AdminExternalApiPage';
import AdminMcpMarketPage from './features/admin/AdminMcpMarketPage';
import AdminAiAgentsPage from './features/admin/AdminAiAgentsPage';
import AdminGatewayPage from './features/admin/AdminGatewayPage';
import AdminAIZCPage from './features/admin/AdminAIZCPage';
import AdminWorkflowsPage from './features/admin/AdminWorkflowsPage';
import AdminOpenHandsPage from './features/admin/AdminOpenHandsPage';
import AdminLaunchpadPage from './features/admin/AdminLaunchpadPage';
import AdminSecurityPage from './features/admin/AdminSecurityPage';
import AdminBillingPage from './features/admin/AdminBillingPage';
import AdminMonitoringPage from './features/admin/AdminMonitoringPage';
import AdminAuditPage from './features/admin/AdminAuditPage';
import AdminSettingsPage from './features/admin/AdminSettingsPage';
import AdminTalentPage from './features/admin/AdminTalentPage';
import AdminCommunityPage from './features/admin/AdminCommunityPage';
import AdminC2MPage from './features/admin/AdminC2MPage';
import AdminAdEnginePage from './features/admin/AdminAdEnginePage';
import { AuthGuard } from './components/AuthGuard';
import { ProjectDashboardPreview } from './pages/ProjectDashboardPreview';
import { TalentMarketPreview } from './pages/TalentMarketPreview';
import { TokenEconomyPreview } from './pages/TokenEconomyPreview';
import TokenEconomyPage from './pages/TokenEconomyPage';
// import { ConsoleTokenEconomyPage } from './features/console/token-economy/ConsoleTokenEconomyPage';
import { TokenEconomyMiningPage } from './pages/TokenEconomyMiningPage';
// Import token market pages
import { TokenMarketPage, TradingPage } from './features/console/token-market';
import { OrganizationsPage } from './features/console/organizations/OrganizationsPage';
import ApiMarketPage from './features/console/api-market/ApiMarketPage';
import PublishApiPage from './features/console/api-market/PublishApiPage';
import PublishMcpPage from './features/console/mcp-market/PublishMcpPage';
import McpMarketPage from './features/console/mcp-market/McpMarketPage';
import { SkillMarketPage } from './features/console/skill-market/SkillMarketPage';
import { PublishSkillPageV2 } from './features/console/skill-market/PublishSkillPageV2';
import { TokenMarketPreview } from './pages/TokenMarketPreview';
import { AIModelMarketPreview } from './pages/AIModelMarketPreview';
import { CommunityForumPreview } from './pages/CommunityForumPreview';
import { ProjectPromotionPreview } from './pages/ProjectPromotionPreview';
import { AIFactoryPage } from './pages/aifactory';
import IntegrationsPage from './features/console/integrations/IntegrationsPage';
import IntegrationMarketPage from './features/console/integration-market/IntegrationMarketPage';
import MarketplacePage from './features/console/marketplace/MarketplacePage';
import DeployCenterPage from './features/console/deploy/DeployCenterPage';
import { CommunityPage as CommunityPageComponent } from './features/console/community/pages/CommunityPage';
import { TalentMarketPage as TalentMarketPageComponent } from './features/console/talent-market/TalentMarketPage';
import { TalentProfilePage } from './features/console/talent-market/pages/TalentProfilePage';
import { AIModelMarketPage } from './features/console/ai-model-market/AIModelMarketPage';
import { ModelDetailPage } from './features/console/ai-model-market/ModelDetailPage';
import SimpleAIModelsPage from './pages/ai-models/SimpleAIModelsPage';
import { AIModelsListPage } from './pages/ai-models/AIModelsListPage';
import { WhitepaperPage } from './pages/WhitepaperPage';
import { DocsPage } from './pages/DocsPage';
// import SimpleAIModelsPage from './pages/ai-models/SimpleAIModelsPage';
import { MinerSettingsPage } from './features/console/miner/components/MinerSettingsPage';
import { MinerAiRouterProvidersPage } from './features/console/miner/components/MinerAiRouterProvidersPage';
import { MinerAiRouterApiKeysPage } from './features/console/miner/components/MinerAiRouterApiKeysPage';
import { MinerAiRouterStatusPage } from './features/console/miner/components/MinerAiRouterStatusPage';
import { MinerAITEarningsPage } from './features/console/miner/components/MinerAITEarningsPage';
import { MinerReputationPage } from './features/console/miner/components/MinerReputationPage';
import { MinerLeaderboardPage } from './features/console/miner/components/MinerLeaderboardPage';
import { MinerPerformanceDashboard } from './features/console/miner/components/MinerPerformanceDashboard';
import { MinerUsagePage } from './features/console/miner/components/MinerUsagePage';
import { MinerLogsPage } from './features/console/miner/components/MinerLogsPage';
import { MinerConfigPage } from './features/console/miner/components/MinerConfigPage';
import { MinerPricingStrategyPage } from './features/console/miner/components/MinerPricingStrategyPage';
import { MinerQuotaManagementPage } from './features/console/miner/components/MinerQuotaManagementPage';
import { MinerTimeSlotControlPage } from './features/console/miner/components/MinerTimeSlotControlPage';
import MinerConsolePage from './features/console/miner/MinerConsolePage';
// 新增矿工中心子页面
import MinerAccountsPage from './features/console/miner/pages/MinerAccountsPage';
import MinerEarningsV2Page from './features/console/miner/pages/MinerEarningsV2Page';
import MinerVMsPage from './features/console/miner/pages/MinerVMsPage';
import MinerProxiesPage from './features/console/miner/pages/MinerProxiesPage';
import MinerSubscriptionPage from './features/console/miner/pages/MinerSubscriptionPage';
import MinerGatewayPage from './features/console/miner/pages/MinerGatewayPage';
import MinerModelMappingPage from './features/console/miner/pages/MinerModelMappingPage';
import { MinerPageWrapper } from './features/console/miner/components/MinerPageWrapper';
import FinancialWorkbenchPage from './features/console/financial/FinancialWorkbenchPage';
import { VideoWorkbenchPage } from './features/console/video/VideoWorkbenchPage';
import {
  VideoProjectList,
  VideoProjectCreate,
  VideoProjectDetail,
  TextToVideo,
  ImageToVideo,
  VideoStyleTransfer,
  AssetLibrary,
  RenderQueue,
} from './features/console/video';
import { EcommerceWorkbenchPage } from './features/console/ecommerce';
import { WorkbenchPage } from './features/console/workbench/WorkbenchPage';
import { DevWorkbenchPage } from './features/console/dev-workbench';
import { MarketingWorkbenchPage } from './features/console/marketing';
import AdSystemPage from './features/console/ad/AdSystemPage';
import './styles/globals.css';
import { CoreProvider } from '@packages/core/platform';
import type { NavigationAdapter } from '@packages/core/platform';
import WorkflowsHomePage from './features/console/workflows/WorkflowsHomePage';
// 替换为 React Flow 版本
import RfEditorPage from './features/console/workflows/RfEditorPage';
import WorkspaceHomePage from './features/console/workspace/WorkspaceHomePage';
import { OpenClawPage } from './features/console/openclaw';
// 使用 features/console/wallet/WalletPage 替代 features/wallet，因为它使用 Mock 数据更稳定
import WalletPage from './features/console/wallet/WalletPage';
// import MeetingTestPage from './pages/MeetingTestPage'; // 暂时禁用会议测试页面
import { TestPage } from './components/TestPage';
import { WalletTestPage } from './pages/WalletTestPage';
import { useEffect } from 'react';

const ProjectsPage = () => <ProjectsListPage />;
// 知识页使用真实实现
const DeployPage = () => <DeployCenterPage />;
import LaunchpadWizard from './features/launchpad';
const LaunchpadPage = () => <LaunchpadWizard />;
import InvestmentPage from './features/console/investment/InvestmentPage';
// OrganizationPage 已导入，使用真实组件
import BillingPage from './features/console/billing/BillingPage';
import RechargePage from './features/console/billing/RechargePage';
import EnhancedBillingPage from './features/console/billing/EnhancedBillingPage';
// CommunityPage 已导入，使用真实组件
// 新增高优先级页面
import { ApiKeysPage } from './features/console/api-keys/ApiKeysPage';
import { NotificationsPage } from './features/console/notifications/NotificationsPage';
import NotificationSettingsPage from './features/console/notifications/NotificationSettingsPage';
import { WalletTransactionsPage } from './features/console/wallet/WalletTransactionsPage';
// 新增P0/P1功能页面
import { UserApiKeysPage } from './features/console/user-api-keys/UserApiKeysPage';
import { ExchangeRatesPage } from './features/console/exchange-rates/ExchangeRatesPage';
import { RoutingStatsPage } from './features/console/routing-stats/RoutingStatsPage';
import { ForumPage } from './features/console/forum';
import { MonitoringPage } from './features/console/monitoring';
import SimpleMonitoringPage from './features/console/monitoring/SimpleMonitoringPage';
import { AgentEvolutionPage } from './features/console/agent-evolution';
import { SkillsEditorPage } from './features/console/skills';
// AI Agents 页面
import {
  AIAgentsPage,
  AgentDetailPage,
  AgentCompilePage,
  CreateAgentPage,
  EditAgentPage,
} from './features/console/ai-agents';

// Web 端 NavigationAdapter 实现
function WebNavigationAdapter({ children }: { children: React.ReactNode }) {
  const navigate = useNavigate();
  const adapter: NavigationAdapter = {
    push: (path, options) => navigate(path, { state: options?.state }),
    replace: (path, options) => navigate(path, { replace: true, state: options?.state }),
    back: () => navigate(-1),
  };
  return (
    <CoreProvider navigationAdapter={adapter}>
      {children}
    </CoreProvider>
  );
}

function App() {
  console.log('🚀 App组件开始渲染...');
  
  // ✅ 页面关闭/卸载时的清理逻辑
  // 注意：这不是为了清理 token（因为用户可能只是想刷新页面），而是为了清理临时状态
  // 真正的 token 清理应该在用户明确退出登录时进行
  useEffect(() => {
    // 监听页面可见性变化（用户切换标签页或最小化窗口）
    const handleVisibilityChange = () => {
      if (document.visibilityState === 'hidden') {
        // 页面隐藏时，可以做一些清理工作，但不清理 token
        // 因为用户可能只是想切换标签页
        console.log('🔍 页面已隐藏');
      }
    };
    
    // 监听页面卸载（用户关闭标签页或窗口）
    // 注意：这里不清理 token，因为：
    // 1. 用户可能只是想刷新页面
    // 2. 用户可能想保持登录状态
    // 3. 真正的退出应该通过"退出登录"按钮
    const handleBeforeUnload = () => {
      // 不清理 token，只记录日志
      console.log('🔍 页面即将卸载（可能是刷新或关闭）');
      // 如果需要清理，可以在这里添加，但不推荐
      // 因为会阻止用户保持登录状态
    };
    
    document.addEventListener('visibilitychange', handleVisibilityChange);
    window.addEventListener('beforeunload', handleBeforeUnload);
    
    return () => {
      document.removeEventListener('visibilitychange', handleVisibilityChange);
      window.removeEventListener('beforeunload', handleBeforeUnload);
    };
  }, []);
  
  try {
    return (
      <WagmiProvider config={config}>
        <LanguageProvider>
          <Router>
            <WebNavigationAdapter>
              <div className="min-h-screen flex flex-col">
                <Routes>
            {/* 公开路由 */}
            <Route path="/" element={
              <>
                <Navigation />
                <HomePage />
                <Footer />
              </>
            } />
            <Route path="/auth/login" element={<LoginPage />} />
            <Route path="/login" element={<Navigate to="/auth/login" replace />} />
            <Route path="/auth/admin" element={<AdminLoginPage />} />
            <Route path="/auth/password-setup" element={<PasswordSetupPage />} />
            <Route path="/auth/callback" element={<AuthCallbackPage />} />
            <Route path="/settings/social-binding" element={
              <AuthGuard>
                <SocialBindingPage />
              </AuthGuard>
            } />
            
            {/* 预览页面路由 */}
            <Route path="/preview/dashboard" element={
              <>
                <Navigation />
                <ProjectDashboardPreview />
                <Footer />
              </>
            } />
            <Route path="/preview/talent" element={
              <>
                <Navigation />
                <TalentMarketPreview />
                <Footer />
              </>
            } />
            <Route path="/preview/token-economy" element={
              <>
                <Navigation />
                <TokenEconomyPreview />
                <Footer />
              </>
            } />
            <Route path="/preview/token-market" element={
              <>
                <Navigation />
                <TokenMarketPreview />
                <Footer />
              </>
            } />
            <Route path="/preview/ai-model-market" element={
              <>
                <Navigation />
                <AIModelMarketPreview />
                <Footer />
              </>
            } />
            <Route path="/preview/community" element={
              <>
                <Navigation />
                <CommunityForumPreview />
                <Footer />
              </>
            } />
            <Route path="/preview/promotion" element={
              <>
                <Navigation />
                <ProjectPromotionPreview />
                <Footer />
              </>
            } />
            <Route path="/aifactory" element={
              <>
                <Navigation />
                <AIFactoryPage />
                <Footer />
              </>
            } />
            <Route path="/test/meeting" element={
              <>
                <Navigation />
                <div className="min-h-screen bg-gray-50 flex items-center justify-center">
                  <div className="text-center">
                    <h1 className="text-2xl font-bold text-gray-900 mb-4">会议测试页面暂时不可用</h1>
                    <p className="text-gray-600">区块链会议系统正在维护中</p>
                  </div>
                </div>
                <Footer />
              </>
            } />
            <Route path="/test" element={<TestPage />} />
            <Route path="/test/wallet" element={<WalletTestPage />} />
            <Route path="/test/marketplace" element={<TestMarketplace />} />

            {/* 白皮书和文档页面 */}
            <Route path="/whitepaper" element={
              <>
                <WhitepaperPage />
              </>
            } />
            <Route path="/docs" element={
              <>
                <DocsPage />
              </>
            } />

            {/* 用户控制台路由 */}
            <Route path="/console" element={
              <AuthGuard>
                <ConsoleLayout />
              </AuthGuard>
            }>
              <Route index element={<DashboardPage />} />
              <Route path="workspace" element={<WorkspaceHomePage />} />
              <Route path="workbench" element={<WorkbenchPage />} />
              <Route path="dev-workbench" element={<DevWorkbenchPage />} />
              <Route path="dashboard" element={<DashboardPage />} />
              <Route path="projects" element={<ProjectsPage />} />
              <Route path="projects/create" element={<CreateProjectWizard />} />
              <Route path="projects/:id" element={<ProjectDetailPage />} />
              {/* Projects sub pages */}
              <Route path="projects/:id/repo" element={<RepoConfigPage />} />
              <Route path="projects/:id/workflow" element={<WorkflowConfigPage />} />
              <Route path="projects/:id/agents" element={<AgentsConfigPage />} />
              <Route path="projects/:id/knowledge" element={<KnowledgeGraphPage />} />
              <Route path="projects/:id/upload-docs" element={<UploadDocsPage />} />
              <Route path="projects/:id/upload-video" element={<UploadVideoPage />} />
              <Route path="projects/:id/participation" element={<ParticipationNoticePage />} />
              <Route path="projects/:id/investment" element={<InvestmentNoticePage />} />
              <Route path="knowledge" element={<KnowledgePage />} />
              <Route path="knowledge/test" element={<KnowledgeTestPage />} />
              <Route path="personal-settings" element={<PersonalSettingsPage />} />
              <Route path="personal/settings" element={<Navigate to="/console/personal-settings" replace />} />
              <Route path="api-market" element={<ApiMarketPage />} />
              <Route path="api-market/publish" element={<PublishApiPage />} />
              <Route path="mcp-market" element={<McpMarketPage />} />
              <Route path="mcp-market/publish" element={<PublishMcpPage />} />
              <Route path="skill-market" element={<SkillMarketPage />} />
              <Route path="skill-market/publish" element={<PublishSkillPageV2 />} />
              <Route path="integrations" element={<IntegrationsPage />} />
              <Route path="integration-market" element={<IntegrationMarketPage />} />
              <Route path="marketplace" element={<MarketplacePage />} />
              <Route path="deploy" element={<DeployPage />} />
              <Route path="launchpad" element={<LaunchpadPage />} />
              <Route path="launchpad/wizard/:projectId" element={<LaunchpadPage />} />
              <Route path="investment" element={<InvestmentPage />} />
              <Route path="wallet" element={<WalletPage />} />
              <Route path="token-economy" element={<TokenEconomyPage />} />
              <Route path="token-market" element={<TokenMarketPage />} />
              <Route path="token-market/trade/:pairSymbol" element={<TradingPage />} />
              <Route path="financial" element={<FinancialWorkbenchPage />} />
              <Route path="video" element={<VideoWorkbenchPage />} />
              <Route path="video/projects" element={<VideoProjectList />} />
              <Route path="video/projects/create" element={<VideoProjectCreate />} />
              <Route path="video/projects/:id" element={<VideoProjectDetail />} />
              <Route path="video/projects/:id/ai-generate" element={<TextToVideo />} />
              <Route path="video/projects/:id/image-to-video" element={<ImageToVideo />} />
              <Route path="video/projects/:id/style-transfer" element={<VideoStyleTransfer />} />
              <Route path="video/assets" element={<AssetLibrary />} />
              <Route path="video/render-queue" element={<RenderQueue />} />
              <Route path="ecommerce" element={<EcommerceWorkbenchPage />} />
              <Route path="marketing" element={<MarketingWorkbenchPage />} />
              <Route path="ad" element={<AdSystemPage />} />
              <Route path="mining" element={<TokenEconomyMiningPage />} />
              <Route path="organization" element={<OrganizationsPage />} />
              <Route path="organizations" element={<OrganizationsPage />} />
              <Route path="community" element={<CommunityPageComponent />} />
              <Route path="forum" element={<ForumPage />} />
              <Route path="talent-market" element={<TalentMarketPageComponent />} />
              <Route path="talent-market/profile" element={<TalentProfilePage />} />
              <Route path="ai-model-market" element={<AIModelsListPage />} />
              <Route path="miner" element={<MinerConsolePage />} />
              <Route path="miner-accounts" element={<MinerAccountsPage />} />
              <Route path="miner-earnings" element={<MinerEarningsV2Page />} />
              <Route path="miner-vms" element={<MinerVMsPage />} />
              <Route path="miner-proxies" element={<MinerProxiesPage />} />
              <Route path="miner-subscription" element={<MinerSubscriptionPage />} />
              <Route path="miner-gateway" element={<MinerGatewayPage />} />
              <Route path="miner-models" element={<MinerModelMappingPage />} />
              <Route path="miner-settings" element={<MinerPageWrapper><MinerSettingsPage /></MinerPageWrapper>} />
              <Route path="miner-ai-router-providers" element={<MinerPageWrapper><MinerAiRouterProvidersPage /></MinerPageWrapper>} />
              <Route path="miner-ai-router-api-keys" element={<MinerPageWrapper><MinerAiRouterApiKeysPage /></MinerPageWrapper>} />
              <Route path="miner-ai-router-status" element={<MinerPageWrapper><MinerAiRouterStatusPage /></MinerPageWrapper>} />
              <Route path="miner-ait-earnings" element={<MinerPageWrapper><MinerAITEarningsPage /></MinerPageWrapper>} />
              <Route path="miner-usage" element={<MinerPageWrapper><MinerUsagePage /></MinerPageWrapper>} />
              <Route path="miner-logs" element={<MinerPageWrapper><MinerLogsPage /></MinerPageWrapper>} />
              <Route path="miner-config" element={<MinerPageWrapper><MinerConfigPage /></MinerPageWrapper>} />
              <Route path="miner-reputation/:minerId" element={<MinerPageWrapper><MinerReputationPage /></MinerPageWrapper>} />
              <Route path="miner-leaderboard" element={<MinerPageWrapper><MinerLeaderboardPage /></MinerPageWrapper>} />
              <Route path="miner-performance" element={<MinerPageWrapper><MinerPerformanceDashboard /></MinerPageWrapper>} />
              <Route path="miner-pricing-strategy" element={<MinerPageWrapper><MinerPricingStrategyPage /></MinerPageWrapper>} />
              <Route path="miner-quota-management" element={<MinerPageWrapper><MinerQuotaManagementPage /></MinerPageWrapper>} />
              <Route path="miner-time-slot-control" element={<MinerPageWrapper><MinerTimeSlotControlPage /></MinerPageWrapper>} />
              <Route path="billing" element={<BillingPage />} />
              <Route path="billing/recharge" element={<RechargePage />} />
              <Route path="wallet/transactions" element={<WalletTransactionsPage />} />
              <Route path="api-keys" element={<ApiKeysPage />} />
              <Route path="user-api-keys" element={<UserApiKeysPage />} />
              <Route path="exchange-rates" element={<ExchangeRatesPage />} />
              <Route path="routing-stats" element={<RoutingStatsPage />} />
              <Route path="notifications" element={<NotificationsPage />} />
              <Route path="notification-settings" element={<NotificationSettingsPage />} />
              <Route path="settings" element={<PersonalSettingsPage />} />
              <Route path="settings/*" element={<PersonalSettingsPage />} />
              <Route path="workflows" element={<WorkflowsHomePage />} />
              <Route path="workflows/edit/:id" element={<RfEditorPage />} />
              <Route path="openclaw" element={<OpenClawPage />} />
              <Route path="ai-agents" element={<AIAgentsPage />} />
              <Route path="ai-agents/create" element={<CreateAgentPage />} />
              <Route path="ai-agents/:id" element={<AgentDetailPage />} />
              <Route path="ai-agents/:id/edit" element={<EditAgentPage />} />
              <Route path="ai-agents/:id/compile" element={<AgentCompilePage />} />
              <Route path="agent-evolution" element={<AgentEvolutionPage />} />
              <Route path="agent-evolution/:agentId" element={<AgentEvolutionPage />} />
              <Route path="skills" element={<SkillsEditorPage />} />
            </Route>
            
            {/* 管理员后台路由 */}
            <Route path="/admin" element={
              <AuthGuard requireAdmin>
                <AdminLayout />
              </AuthGuard>
            }>
              <Route index element={<AdminDashboardPage />} />
              <Route path="dashboard" element={<AdminDashboardPage />} />
              <Route path="users" element={<AdminUsersPage />} />
              <Route path="users/list" element={<AdminUsersPage />} />
              <Route path="projects" element={<ProjectReviewListPage />} />
              <Route path="projects/:id/review" element={<ProjectReviewDetailPage />} />
              <Route path="tenants" element={<AdminTenantsPage />} />
              <Route path="models" element={<AdminModelsPage />} />
              <Route path="ai-models" element={<AdminAIModelsPage />} />
              <Route path="organization" element={<AdminOrgsPage />} />
              <Route path="talent" element={<AdminTalentPage />} />
              <Route path="community" element={<AdminCommunityPage />} />
              <Route path="aizc" element={<AdminAIZCPage />} />
              <Route path="workflows" element={<AdminWorkflowsPage />} />
              <Route path="openhands" element={<AdminOpenHandsPage />} />
              <Route path="ai-agents" element={<AdminAiAgentsPage />} />
              <Route path="api-market" element={<AdminExternalApiPage />} />
              <Route path="mcp-market" element={<AdminMcpMarketPage />} />
              <Route path="launchpad" element={<AdminLaunchpadPage />} />
              <Route path="security" element={<AdminSecurityPage />} />
              <Route path="billing" element={<AdminBillingPage />} />
              <Route path="monitoring" element={<SimpleMonitoringPage />} />
              <Route path="audit" element={<AdminAuditPage />} />
              <Route path="settings" element={<SimpleSettingsPage />} />
              <Route path="gateway" element={<AdminGatewayPage />} />
              <Route path="organizations" element={<AdminOrgsPage />} />
              <Route path="marketplace" element={<AdminMcpMarketPage />} />
              <Route path="miner" element={<AdminMonitoringPage />} />
              <Route path="system" element={<AdminSettingsPage />} />
              <Route path="c2m" element={<AdminC2MPage />} />
              <Route path="ad-engine" element={<AdminAdEnginePage />} />
            </Route>

            {/* 矿工端路由 - 已废弃，功能整合到控制台 */}
            {/* 重定向 */}
            <Route path="/dashboard" element={<Navigate to="/console/dashboard" replace />} />
          </Routes>
              </div>
            </WebNavigationAdapter>
          </Router>
        </LanguageProvider>
      </WagmiProvider>
    );
  } catch (error) {
    console.error('❌ App组件渲染失败:', error);
    return (
      <div className="min-h-screen flex items-center justify-center bg-red-50">
        <div className="text-center">
          <h1 className="text-2xl font-bold text-red-600 mb-4">应用加载失败</h1>
          <p className="text-red-500 mb-4">请检查控制台错误信息</p>
          <button 
            onClick={() => window.location.reload()} 
            className="bg-red-600 text-white px-4 py-2 rounded hover:bg-red-700"
          >
            重新加载
          </button>
        </div>
      </div>
    );
  }
}

export default App;