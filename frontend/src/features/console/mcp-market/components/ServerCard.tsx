import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { type McpServer } from '../adapters/mcpApi';
import { Star, Clock, Server, Shield, Zap, ExternalLink, DollarSign } from 'lucide-react';

type Props = { item: McpServer; onClick?: (id: string) => void };

const ServerCard: React.FC<Props> = ({ item, onClick }) => {
  const initials = React.useMemo(() => item.name.trim().charAt(0).toUpperCase(), [item.name]);
  const { isZh } = useLanguage();
  const displayPricing = React.useMemo(() => {
    if (!item.pricingSummary) return '';
    const v = item.pricingSummary.trim();
    if (v.toLowerCase().startsWith('free')) return isZh ? '免费' : 'Free';
    // R2R 0.2/call → R2R 0.2/次调用
    if (v.toLowerCase().includes('/call') && isZh) {
      return v.replace('/call', '/次调用');
    }
    return v;
  }, [item.pricingSummary, isZh]);
  return (
    <div
      role="button"
      tabIndex={0}
      className="group border border-gray-200 rounded-xl p-6 hover:shadow-xl transition-all duration-300 cursor-pointer bg-white focus:outline-none focus:ring-2 focus:ring-blue-500/40 hover:scale-[1.02]"
      onClick={() => onClick?.(item.id)}
      onKeyDown={(e) => { if (e.key === 'Enter' || e.key === ' ') onClick?.(item.id); }}
    >
      {/* 头部信息 */}
      <div className="flex items-start gap-4 mb-4">
        <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-indigo-600 to-purple-600 text-white text-lg font-bold flex items-center justify-center shadow-lg group-hover:shadow-xl transition-shadow">
          {initials}
        </div>
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2 mb-1">
            <h3 className="font-bold text-lg text-gray-900 truncate" title={item.name}>{item.name}</h3>
            {item.isOfficial && (
              <div className="flex items-center gap-1 px-2 py-1 bg-blue-100 text-blue-700 rounded-full text-xs font-medium">
                <Shield className="w-3 h-3" />
                {isZh ? '官方' : 'Official'}
              </div>
            )}
          </div>
          <div className="text-sm text-gray-600 mb-2">
            <span className="font-medium">{item.provider}</span>
          </div>
          {(item.transport || item.protocolVersion) && (
            <div className="flex items-center gap-3 text-xs text-gray-500">
              {item.transport && (
                <div className="flex items-center gap-1">
                  <Zap className="w-3 h-3" />
                  <span>{isZh ? `传输: ${item.transport}` : `transport: ${item.transport}`}</span>
                </div>
              )}
              {item.protocolVersion && (
                <div className="flex items-center gap-1">
                  <Server className="w-3 h-3" />
                  <span>{isZh ? `协议: ${item.protocolVersion}` : `proto: ${item.protocolVersion}`}</span>
                </div>
              )}
            </div>
          )}
        </div>
      </div>

      {/* 描述 */}
      <div className="text-sm text-gray-700 mb-4 line-clamp-2 leading-relaxed" title={item.brief}>
        {item.brief}
      </div>

      {/* 价格标签 */}
      {item.pricingSummary && (
        <div className={`inline-flex items-center gap-2 px-3 py-1.5 rounded-lg text-sm font-medium mb-4 ${
          item.pricingSummary.toLowerCase().startsWith('free') 
            ? 'bg-green-50 text-green-700 border border-green-200' 
            : 'bg-amber-50 text-amber-700 border border-amber-200'
        }`}>
          <DollarSign className="w-4 h-4" />
          {displayPricing}
        </div>
      )}

      {/* 标签 */}
      <div className="flex items-center gap-2 mb-4 flex-wrap">
        {(item.tags || []).slice(0, 4).map(tag => (
          <span key={tag} className="px-3 py-1 rounded-full bg-gray-100 text-gray-600 text-xs font-medium hover:bg-gray-200 transition-colors">
            {tag}
          </span>
        ))}
        {(item.tags || []).length > 4 && (
          <span className="px-3 py-1 rounded-full bg-blue-100 text-blue-600 text-xs font-medium">
            +{(item.tags || []).length - 4}
          </span>
        )}
      </div>

      {/* 底部信息 */}
      <div className="flex items-center justify-between pt-4 border-t border-gray-100">
        <div className="flex items-center gap-2 text-sm text-gray-600">
          <Clock className="w-4 h-4" />
          <span className="font-medium">{new Date(item.updatedAt).toLocaleDateString()}</span>
        </div>
        <div className="flex items-center gap-2">
          <div className="flex items-center gap-1 text-sm font-medium text-gray-900">
            <Star className="w-4 h-4 text-yellow-500 fill-current" />
            <span>{item.rating.toFixed(1)}</span>
          </div>
          <div className="w-8 h-8 rounded-lg bg-blue-50 text-blue-600 flex items-center justify-center group-hover:bg-blue-600 group-hover:text-white transition-all duration-200">
            <ExternalLink className="w-4 h-4" />
          </div>
        </div>
      </div>
    </div>
  );
};

export default ServerCard;


