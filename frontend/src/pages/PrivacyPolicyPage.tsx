import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import React from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Shield, Lock, Eye, Download, Mail, AlertCircle } from 'lucide-react';

/**
 * 隐私政策页面
 * 符合GDPR和中国个人信息保护法要求
 */
export default function PrivacyPolicyPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['privacypolicys'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/privacypolicys');
      return response.data;
    }
  });

  const lastUpdated = '2025-12-30';

  const sections = [
    {
      id: 'overview',
      title: '1. 概述',
      icon: Shield,
      content: `
        欢迎使用AI Innovation Hub(以下简称"本平台"或"我们")。我们深知个人信息对您的重要性,
        并会尽全力保护您的个人信息安全可靠。我们承诺,我们将按法律法规要求,采取相应安全保护措施来保护您的个人信息。

        本隐私政策适用于AI Innovation Hub提供的所有产品和服务。请您在使用我们的产品或服务前,
        仔细阅读并充分理解本政策,在确认充分理解并同意后使用相关产品或服务。

        **重要提示**:

        **账户信息**:
        - 注册时: 邮箱地址、用户名、密码(加密存储)
        - 个人资料: 姓名、公司、职位、头像、个人简介
        - 联系方式: 电话号码(可选)

        **使用信息**:
        - 日志信息: IP地址、设备信息、浏览器类型、操作系统
        - 使用数据: 登录时间、功能使用记录、API调用记录
        - 性能数据: 页面加载时间、错误日志

        **业务数据**:
        - 项目数据: 您创建的项目、工作流、知识库内容
        - 交易数据: 订阅信息、支付记录、发票信息
        - 通信数据: 您与我们的客服沟通记录

        **自动收集的信息**:
        - Cookie和类似技术
        - 设备标识符
        - 地理位置信息(需授权)

        ### 2.2 信息使用目的

        - **提供服务**: 账户管理、身份验证、功能实现
        - **改进服务**: 性能优化、错误修复、新功能开发
        - **安全保护**: 欺诈检测、安全审计、滥用防范
        - **客户支持**: 响应咨询、解决问题、提供帮助
        - **合规要求**: 遵守法律法规、履行合同义务
        - **营销推广**: 产品更新、活动通知(需获得同意)

        ### 2.3 法律依据(GDPR)

        我们基于以下法律依据处理您的个人信息:
        - **合同履行**: 提供您请求的服务
        - **合法权益**: 改进服务、防止欺诈
        - **同意**: 营销活动、可选功能
        - **法律义务**: 遵守适用法律
      `
    },
    {
      id: 'info-storage',
      title: '3. 我们如何存储和保护您的信息',
      icon: Lock,
      content: `
        ### 3.1 存储位置

        - 主要数据中心: 中国大陆/美国(根据您的选择)
        - 备份数据中心: 多地域灾备
        - 云服务提供商: AWS/阿里云(符合当地数据保护法规)

        ### 3.2 存储期限

        - **账户数据**: 账户存续期间
        - **使用日志**: 90天
        - **交易记录**: 5年(税务要求)
        - **已删除数据**: 30天内永久删除

        ### 3.3 安全措施

        **技术措施**:
        - 数据加密: 传输加密(TLS 1.3)、存储加密(AES-256)
        - 访问控制: 基于角色的权限管理、多因素认证
        - 安全审计: 日志记录、异常检测、定期审查
        - 漏洞管理: 定期安全扫描、渗透测试

        **组织措施**:
        - 员工培训: 定期安全意识培训
        - 访问限制: 最小权限原则、审批流程
        - 保密协议: 所有员工签署保密协议
        - 应急响应: 数据泄露应急预案

        ### 3.4 数据备份

        - 自动备份: 每日凌晨2点
        - 备份保留: 30天
        - 异地存储: 多可用区冗余
        - 恢复演练: 季度演练
      `
    },
    {
      id: 'info-sharing',
      title: '4. 我们如何共享、转让、公开披露您的信息',
      icon: AlertCircle,
      content: `
        ### 4.1 共享

        我们不会与任何第三方公司、组织和个人共享您的个人信息,除非:

        **服务提供商**:
        - 云服务: AWS、阿里云(基础设施)
        - 支付服务: Stripe、支付宝(支付处理)
        - 邮件服务: SendGrid(邮件发送)
        - 分析服务: Google Analytics(可选,需同意)

        所有第三方服务商均已签署数据处理协议,承诺按照本隐私政策处理您的信息。

        **法律要求**:
        - 遵守法律法规、法院命令
        - 保护国家安全、公共安全
        - 保护我们或他人的合法权益

        **企业合作**:
        - 经您明确同意的合作方
        - 合作项目中必要的数据共享(需获得您的同意)

        ### 4.2 转让

        我们不会将您的个人信息转让给任何公司、组织和个人,除非:
        - 获得您的明确同意
        - 涉及合并、收购或破产清算(会提前通知您)

        ### 4.3 公开披露

        我们不会公开披露您的个人信息,除非:
        - 获得您的明确同意
        - 基于法律规定或合理依据
        - 您自主选择公开的信息(如公开的个人资料)
      `
    },
    {
      id: 'your-rights',
      title: '5. 您的权利',
      icon: Shield,
      content: `
        根据适用的数据保护法律,您拥有以下权利:

        ### 5.1 访问权

        您有权访问我们持有的关于您的个人信息。
        - 登录账户 → 设置 → 个人信息
        - 或发送请求至: privacy@aiinnovationhub.com

        ### 5.2 更正权

        您有权更正不准确或不完整的个人信息。
        - 可直接在账户设置中修改
        - 或联系客服协助修改

        ### 5.3 删除权("被遗忘权")

        您有权要求删除您的个人信息,如果:
        - 信息处理不再必要
        - 您撤回同意
        - 信息处理不合法

        **删除流程**:
        1. 登录账户 → 设置 → 账户管理 → 删除账户
        2. 或提交删除请求至: privacy@aiinnovationhub.com
        3. 我们将在30天内完成删除(法律要求保留的除外)

        ### 5.4 限制处理权

        您有权要求限制对您个人信息的处理。

        ### 5.5 数据可携带权

        您有权以结构化、通用格式获取您的数据。
        - 格式: JSON、CSV、PDF
        - 申请方式: privacy@aiinnovationhub.com
        - 响应时间: 30天内

        ### 5.6 反对权

        您有权反对基于合法权益的数据处理。

        ### 5.7 撤回同意权

        您有权随时撤回您的同意(不影响撤回前的处理)。
        - 登录账户 → 设置 → 隐私设置
        - 管理您的同意偏好

        ### 5.8 投诉权

        如您认为我们侵犯了您的隐私权,您可以:
        - 联系我们: privacy@aiinnovationhub.com
        - 向数据保护机构投诉(GDPR适用地区)
        - 向网信办投诉(中国大陆)
      `
    },
    {
      id: 'children',
      title: '6. 未成年人保护',
      icon: Shield,
      content: `
        我们的服务面向企业用户,不面向18岁以下的未成年人。

        - 我们不会故意收集未成年人的个人信息
        - 如发现收集了未成年人信息,我们会立即删除
        - 如您是未成年人的监护人,发现未成年人向我们提供了个人信息,请联系我们

        联系方式: privacy@aiinnovationhub.com
      `
    },
    {
      id: 'cookies',
      title: '7. Cookie和类似技术',
      icon: Eye,
      content: `
        ### 7.1 我们使用的Cookie

        **必要Cookie**: 身份验证、会话管理、安全保护
        **功能Cookie**: 记住您的偏好设置
        **分析Cookie**: 了解用户行为、改进服务(需同意)
        **营销Cookie**: 个性化推荐(需同意)

        ### 7.2 管理Cookie

        您可以通过以下方式管理Cookie:
        - 浏览器设置: 禁用或删除Cookie
        - 我们的Cookie设置: 登录 → 设置 → 隐私设置

        **注意**: 禁用必要Cookie可能影响网站功能。

        ### 7.3 第三方Cookie

        我们使用的第三方服务可能设置Cookie:
        - Google Analytics(可选)
        - Stripe(支付处理)

        您可以访问这些服务的隐私政策了解详情。
      `
    },
    {
      id: 'international',
      title: '8. 跨境数据传输',
      icon: Lock,
      content: `
        如您使用我们的国际服务,您的数据可能被传输到其他国家/地区。

        ### 8.1 传输保护措施

        - 标准合同条款(SCC)
        - 数据处理协议(DPA)
        - 隐私盾认证(Privacy Shield,如适用)
        - 充分性认定(Adequacy Decision)

        ### 8.2 传输目的地

        - 美国: AWS数据中心
        - 欧盟: AWS欧洲区
        - 中国: 阿里云

        ### 8.3 您的控制

        您可以选择数据存储位置:
        - 注册时选择
        - 或在设置中修改
      `
    },
    {
      id: 'updates',
      title: '9. 本政策如何更新',
      icon: AlertCircle,
      content: `
        我们可能适时修订本隐私政策的条款:

        ### 9.1 更新原因

        - 业务调整
        - 法律法规变化
        - 安全需要
        - 功能更新

        ### 9.2 通知方式

        **重大变更**:
        - 网站公告
        - 邮件通知
        - 站内消息
        - 弹窗提示

        **次要变更**:
        - 更新"最后更新日期"
        - 在隐私政策页面说明

        ### 9.3 生效时间

        - 重大变更: 发布30天后生效
        - 次要变更: 发布即生效

        ### 9.4 您的选择

        如您不同意更新后的政策:
        - 可选择停止使用服务
        - 可选择删除账户
        - 更新前的版本继续适用于已收集的数据
      `
    },
    {
      id: 'contact',
      title: '10. 如何联系我们',
      icon: Mail,
      content: `
        如您对本隐私政策有任何疑问、意见或建议,请通过以下方式联系我们:

        ### 联系方式

        **数据保护官(DPO)**:
        - 邮箱: privacy@aiinnovationhub.com
        - 地址: [公司地址]
        - 电话: [联系电话]

        **客户服务**:
        - 邮箱: support@aiinnovationhub.com
        - 在线客服: 登录后点击右下角客服图标

        ### 响应时间

        - 一般咨询: 3个工作日内
        - 权利请求: 30天内(GDPR要求)
        - 紧急情况: 24小时内

        ### 投诉渠道

        如您认为我们未能妥善处理您的请求:

        **GDPR适用地区**:
        - 欧盟数据保护委员会
        - 各成员国数据保护机构

        **中国大陆**:
        - 国家网信办
        - 省级网信办

        我们承诺认真对待每一份隐私相关的反馈,并持续改进我们的隐私保护措施。
      `
    }
  ];

  const handleDownloadPDF = () => {
    // TODO: 实现PDF下载功能
    alert('PDF下载功能即将推出');
  };

  const handlePrint = () => {
    window.print();
  };

  
  if (isLoading)  {
    return (
      <div className="space-y-4 p-6">
        <Skeleton className="h-8 w-[250px]" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-3/4" />
      </div>
    );
  }


  return (
    <div className="container mx-auto py-8 px-4 max-w-5xl">
      {/* 页眉 */}
      <div className="mb-8">
        <h1 className="text-4xl font-bold mb-2">隐私政策</h1>
        <p className="text-muted-foreground">
          最后更新: {lastUpdated} | 生效日期: {lastUpdated}
        </p>
        <div className="flex gap-2 mt-4">
          <Button variant="outline" size="sm" onClick={handleDownloadPDF}>
            <Download className="w-4 h-4 mr-2" />
            下载PDF
          </Button>
          <Button variant="outline" size="sm" onClick={handlePrint}>
            打印
          </Button>
        </div>
      </div>

      {/* 重要提示 */}
      <Card className="mb-6 border-amber-200 bg-amber-50">
        <CardContent className="pt-6">
          <div className="flex gap-3">
            <AlertCircle className="w-5 h-5 text-amber-600 flex-shrink-0 mt-0.5" />
            <div>
              <h3 className="font-semibold text-amber-900 mb-2">重要提示</h3>
              <p className="text-sm text-amber-800">
                请您仔细阅读本隐私政策。本政策描述了我们如何收集、使用、存储和保护您的个人信息。
                使用我们的服务即表示您同意本政策。如有任何疑问,请联系 privacy@aiinnovationhub.com
              </p>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 目录 */}
      <Card className="mb-6">
        <CardHeader>
          <CardTitle>目录</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
            {sections.map((section, index) => (
              <a
                key={section.id}
                href={`#${section.id}`}
                className="flex items-center gap-2 p-2 rounded hover:bg-accent transition-colors"
              >
                <section.icon className="w-4 h-4 text-muted-foreground" />
                <span className="text-sm">{section.title}</span>
              </a>
            ))}
          </div>
        </CardContent>
      </Card>

      {/* 内容章节 */}
      {sections.map((section, index) => (
        <Card key={section.id} id={section.id} className="mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-3">
              <section.icon className="w-6 h-6 text-primary" />
              {section.title}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="prose prose-sm max-w-none">
              {section.content.split('\n').map((line, i) => {
                // 处理标题
                if (line.trim().startsWith('###')) {
                  return (
                    <h3 key={i} className="text-lg font-semibold mt-6 mb-3">
                      {line.replace(/###/g, '').trim()}
                    </h3>
                  );
                }
                // 处理加粗
                if (line.trim().startsWith('**') && line.trim().endsWith('**')) {
                  return (
                    <h4 key={i} className="font-semibold mt-4 mb-2">
                      {line.replace(/\*\*/g, '')}
                    </h4>
                  );
                }
                // 处理列表
                if (line.trim().startsWith('- ')) {
                  return (
                    <li key={i} className="ml-4">
                      {line.replace(/^- /, '')}
                    </li>
                  );
                }
                // 普通段落
                if (line.trim()) {
                  return (
                    <p key={i} className="mb-3 text-muted-foreground leading-relaxed">
                      {line}
                    </p>
                  );
                }
                return null;
              })}
            </div>
          </CardContent>
          {index < sections.length - 1 && <Separator />}
        </Card>
      ))}

      {/* 页脚 */}
      <Card className="mt-8">
        <CardContent className="pt-6">
          <div className="text-center">
            <p className="text-sm text-muted-foreground mb-4">
              本隐私政策是AI Innovation Hub与您之间的重要法律文件。
              如您对本政策有任何疑问,请随时联系我们。
            </p>
            <div className="flex justify-center gap-4">
              <Button variant="outline" asChild>
                <a href="mailto:privacy@aiinnovationhub.com">
                  <Mail className="w-4 h-4 mr-2" />
                  联系我们
                </a>
              </Button>
              <Button variant="outline" asChild>
                <a href="/terms">查看服务条款</a>
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 版权信息 */}
      <div className="text-center mt-8 text-sm text-muted-foreground">
        <p>© 2025 AI Innovation Hub. All rights reserved.</p>
        <p className="mt-2">
          本隐私政策受中华人民共和国法律管辖(GDPR适用地区除外)
        </p>
      </div>
    </div>
  );
}
