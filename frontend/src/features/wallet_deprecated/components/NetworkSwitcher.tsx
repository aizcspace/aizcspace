import React from 'react';
import { useAccount, useSwitchChain } from 'wagmi';
// no button used here
import { 
  Select, 
  SelectContent, 
  SelectItem, 
  SelectTrigger, 
  SelectValue 
} from '@/components/ui/select';
import { 
  Wifi, 
  WifiOff,
  CheckCircle,
  AlertCircle
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';
import { WALLET_TEXT } from '@/texts/wallet';
import { arbitrum, arbitrumSepolia } from 'wagmi/chains';

const NetworkSwitcher: React.FC = () => {
  const { isZh } = useLanguage();
  const { chainId } = useAccount();
  const { switchChain, isPending } = useSwitchChain();

  const networks = [
    {
      id: arbitrum.id,
      name: 'Arbitrum One',
      shortName: 'Arbitrum',
      color: 'bg-blue-500',
      isTestnet: false,
    },
    {
      id: arbitrumSepolia.id,
      name: 'Arbitrum Sepolia',
      shortName: 'Sepolia',
      color: 'bg-orange-500',
      isTestnet: true,
    },
  ];

  const currentNetwork = networks.find(network => network.id === chainId);
  const isConnected = !!chainId;

  const handleNetworkChange = (newChainId: string) => {
    switchChain({ chainId: parseInt(newChainId) });
  };

  const getNetworkStatus = () => {
    if (!isConnected) {
      return {
        icon: <WifiOff className="h-4 w-4 text-red-500" />,
        text: isZh ? '未连接' : 'Disconnected',
        color: 'text-red-500',
      };
    }

    if (isPending) {
      return {
        icon: <AlertCircle className="h-4 w-4 text-yellow-500 animate-pulse" />,
        text: isZh ? '切换中...' : 'Switching...',
        color: 'text-yellow-500',
      };
    }

    return {
      icon: <CheckCircle className="h-4 w-4 text-green-500" />,
      text: isZh ? '已连接' : 'Connected',
      color: 'text-green-500',
    };
  };

  const status = getNetworkStatus();

  return (
    <div className="flex items-center gap-3">
      <div className="flex items-center gap-2">
        <Wifi className="h-4 w-4" />
        <span className="text-sm font-medium">{isZh ? WALLET_TEXT.network.zh : WALLET_TEXT.network.en}</span>
        <div className={`flex items-center gap-1 ${status.color}`}>
          {status.icon}
          <span className="text-xs whitespace-nowrap">{status.text}</span>
        </div>
      </div>

      <Select
        value={chainId?.toString() || ''}
        onValueChange={handleNetworkChange}
        disabled={isPending}
      >
        <SelectTrigger className="w-44">
          <SelectValue placeholder={isZh ? WALLET_TEXT.selectNetwork.zh : WALLET_TEXT.selectNetwork.en}>
            {currentNetwork && (
              <div className="flex items-center space-x-2">
                <div className={`w-3 h-3 rounded-full ${currentNetwork.color}`} />
                <span className="truncate max-w-[120px]">{currentNetwork.name}</span>
                {currentNetwork.isTestnet && (
                  <span className="text-[10px] bg-orange-100 text-orange-800 px-1.5 py-0.5 rounded">
                    {isZh ? '测试网' : 'Testnet'}
                  </span>
                )}
              </div>
            )}
          </SelectValue>
        </SelectTrigger>
        <SelectContent>
          {networks.map((network) => (
            <SelectItem key={network.id} value={network.id.toString()}>
              <div className="flex items-center space-x-2">
                <div className={`w-3 h-3 rounded-full ${network.color}`} />
                <span>{network.name}</span>
                {network.isTestnet && (
                  <span className="text-xs bg-orange-100 text-orange-800 px-2 py-0.5 rounded">
                    {isZh ? '测试网' : 'Testnet'}
                  </span>
                )}
              </div>
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      {!isConnected && (
        <div className="text-xs text-red-500 whitespace-nowrap">
          {isZh ? WALLET_TEXT.connectToViewNetwork.zh : WALLET_TEXT.connectToViewNetwork.en}
        </div>
      )}
    </div>
  );
};

export default NetworkSwitcher;
