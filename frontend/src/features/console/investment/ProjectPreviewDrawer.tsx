import React from 'react';
import type { InvestProject } from './api';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '../../../components/ui/dialog';
import { Button } from '../../../components/ui/button';
import { 
  ExternalLink, 
  Calendar, 
  Shield, 
  Users, 
  Globe, 
  FileText, 
  Twitter, 
  MessageCircle, 
  Bell, 
  AlertTriangle,
  BarChart3,
  Zap,
  CheckCircle
} from 'lucide-react';

export const ProjectPreviewDrawer: React.FC<{ open: boolean; onOpenChange: (b:boolean)=>void; p?: InvestProject; isZh?: boolean }>= ({ open, onOpenChange, p, isZh = true }) => {
  if (!p) return null as any;
  const T = React.useMemo(()=>{
    const zh = {
      saleType: '发行方式',
      chain: '链',
      payToken: '支付资产',
      time: '时间',
      kycYes: '需要 KYC',
      kycNo: '免 KYC',
      participants: '参与人数',
      website: '官网',
      whitepaper: '白皮书',
      risk: '风险提示：项目仍处于早期阶段，请审慎参与，注意合规与资金安全。',
      subscribe: '订阅开售/结束提醒',
      close: '关闭',
      participate: '参与',
      viewProject: '查看项目',
    };
    const en = {
      saleType: 'Sale Type',
      chain: 'Chain',
      payToken: 'Payment Token',
      time: 'Time',
      kycYes: 'KYC Required',
      kycNo: 'No KYC',
      participants: 'Participants',
      website: 'Website',
      whitepaper: 'Whitepaper',
      risk: 'Risk: Early-stage project. Participate prudently and ensure compliance & fund safety.',
      subscribe: 'Subscribe to start/end alerts',
      close: 'Close',
      participate: 'Participate',
      viewProject: 'View Project',
    };
    return isZh ? zh : en;
  }, [isZh]);
  const raised = p.raised || p.raisedAmount;
  const hardCap = p.hardCap || p.targetAmount;
  const percent = Math.min(100, Math.round((raised / Math.max(1, hardCap)) * 100));
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[720px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <div className="h-8 w-8 rounded-lg bg-gradient-to-br from-blue-500 to-indigo-500 text-white flex items-center justify-center text-sm font-bold">
              {p.symbol?.charAt(0) || p.name?.charAt(0)}
            </div>
            <div>
              <div className="text-xl font-bold">{p.name}</div>
              <div className="text-sm text-gray-500 font-mono">{p.symbol}</div>
            </div>
          </DialogTitle>
        </DialogHeader>
        <div className="space-y-4 text-sm">
          {/* 项目基本信息 */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-3 p-3 bg-gray-50 rounded-lg">
            <div className="flex items-center gap-2">
              <BarChart3 className="w-4 h-4 text-blue-600" />
              <span className="text-gray-600">{T.saleType}</span>
              <span className="font-medium">{p.saleType}</span>
            </div>
            <div className="flex items-center gap-2">
              <Zap className="w-4 h-4 text-green-600" />
              <span className="text-gray-600">{T.chain}</span>
              <span className="font-medium">{p.chainId}</span>
            </div>
            <div className="flex items-center gap-2">
              <Shield className="w-4 h-4 text-purple-600" />
              <span className="text-gray-600">{T.payToken}</span>
              <span className="font-medium">{p.paymentToken}</span>
            </div>
          </div>

          {/* 时间信息 */}
          <div className="flex items-center gap-2 p-3 bg-blue-50 rounded-lg">
            <Calendar className="w-4 h-4 text-blue-600" />
            <span className="text-gray-600">{T.time}</span>
            <div className="text-sm">
              <div className="font-medium">{new Date(p.startAt || p.startDate).toLocaleString()}</div>
              <div className="text-gray-500">~ {new Date(p.endAt || p.endDate).toLocaleString()}</div>
            </div>
          </div>

          {/* 项目描述 */}
          {p.brief && (
            <div className="p-3 bg-gray-50 rounded-lg">
              <div className="text-gray-700 leading-relaxed">{p.brief}</div>
            </div>
          )}

          {/* 进度条 */}
          <div className="p-3 bg-gradient-to-r from-blue-50 to-indigo-50 rounded-lg">
            <div className="flex items-center justify-between mb-2">
              <span className="text-sm font-medium text-gray-700">募资进度</span>
              <span className="text-sm font-bold text-blue-600">{percent}%</span>
            </div>
            <div className="w-full bg-gray-200 h-3 rounded-full overflow-hidden">
              <div 
                className="h-full bg-gradient-to-r from-blue-500 to-indigo-500 rounded-full transition-all duration-500" 
                style={{width: `${percent}%`}}
              />
            </div>
            <div className="flex justify-between text-xs text-gray-500 mt-2">
              <span>{raised.toLocaleString()}</span>
              <span>{hardCap.toLocaleString()}</span>
            </div>
          </div>

          {/* KYC和参与人数 */}
          <div className="flex items-center gap-4 p-3 bg-gray-50 rounded-lg">
            <div className="flex items-center gap-2">
              {p.kycRequired ? (
                <Shield className="w-4 h-4 text-orange-600" />
              ) : (
                <CheckCircle className="w-4 h-4 text-green-600" />
              )}
              <span className="text-sm font-medium">
                {p.kycRequired ? T.kycYes : T.kycNo}
              </span>
            </div>
            <div className="flex items-center gap-2">
              <Users className="w-4 h-4 text-blue-600" />
              <span className="text-sm font-medium">{T.participants} {p.participants}</span>
            </div>
          </div>

          {/* 社交链接 */}
          <div className="p-3 bg-gray-50 rounded-lg">
            <div className="flex flex-wrap items-center gap-3">
              {p.socialLinks?.website && (
                <a 
                  className="flex items-center gap-2 px-3 py-2 bg-white rounded-lg border border-gray-200 hover:border-blue-300 hover:bg-blue-50 transition-all duration-200" 
                  href={p.socialLinks.website} 
                  target="_blank" 
                  rel="noreferrer"
                >
                  <Globe className="w-4 h-4 text-blue-600" />
                  <span className="text-sm font-medium">{T.website}</span>
                  <ExternalLink className="w-3 h-3 text-gray-400" />
                </a>
              )}
              {p.documents?.find(d => d.type === 'whitepaper') && (
                <a 
                  className="flex items-center gap-2 px-3 py-2 bg-white rounded-lg border border-gray-200 hover:border-blue-300 hover:bg-blue-50 transition-all duration-200" 
                  href={p.documents.find(d => d.type === 'whitepaper')?.url} 
                  target="_blank" 
                  rel="noreferrer"
                >
                  <FileText className="w-4 h-4 text-green-600" />
                  <span className="text-sm font-medium">{T.whitepaper}</span>
                  <ExternalLink className="w-3 h-3 text-gray-400" />
                </a>
              )}
              {p.socialLinks?.twitter && (
                <a 
                  className="flex items-center gap-2 px-3 py-2 bg-white rounded-lg border border-gray-200 hover:border-blue-300 hover:bg-blue-50 transition-all duration-200" 
                  href={p.socialLinks.twitter} 
                  target="_blank" 
                  rel="noreferrer"
                >
                  <Twitter className="w-4 h-4 text-blue-500" />
                  <span className="text-sm font-medium">Twitter</span>
                  <ExternalLink className="w-3 h-3 text-gray-400" />
                </a>
              )}
              {p.socialLinks?.discord && (
                <a 
                  className="flex items-center gap-2 px-3 py-2 bg-white rounded-lg border border-gray-200 hover:border-blue-300 hover:bg-blue-50 transition-all duration-200" 
                  href={p.socialLinks.discord} 
                  target="_blank" 
                  rel="noreferrer"
                >
                  <MessageCircle className="w-4 h-4 text-indigo-600" />
                  <span className="text-sm font-medium">Discord</span>
                  <ExternalLink className="w-3 h-3 text-gray-400" />
                </a>
              )}
            </div>
          </div>

          {/* 风险提示 */}
          <div className="bg-amber-50 border-l-4 border-amber-400 p-4 rounded-r-lg">
            <div className="flex items-start gap-2">
              <AlertTriangle className="w-5 h-5 text-amber-600 flex-shrink-0 mt-0.5" />
              <div>
                <div className="font-medium text-amber-800 mb-1">风险提示</div>
                <div className="text-amber-700 text-sm leading-relaxed">{T.risk}</div>
              </div>
            </div>
          </div>

          {/* 订阅提醒 */}
          <div className="flex items-center gap-2 p-3 bg-gray-50 rounded-lg">
            <Bell className="w-4 h-4 text-gray-600" />
            <label className="inline-flex items-center gap-2 text-sm text-gray-700 cursor-pointer">
              <input type="checkbox" className="accent-blue-600 rounded" />
              <span>{T.subscribe}</span>
            </label>
          </div>

          {/* 操作按钮 */}
          <div className="flex justify-end gap-3 pt-4 border-t border-gray-200">
            <Button variant="outline" onClick={() => onOpenChange(false)} className="px-6">
              {T.close}
            </Button>
            {p.status==='in-progress' && (
              <Button className="px-6 bg-green-600 hover:bg-green-700">
                <Zap className="w-4 h-4 mr-2" />
                {T.participate}
              </Button>
            )}
            <Button asChild className="px-6">
              <a href={`/console/projects/${p.projectId || p.id}`} target="_blank" rel="noreferrer">
                <ExternalLink className="w-4 h-4 mr-2" />
                {T.viewProject}
              </a>
            </Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
};


