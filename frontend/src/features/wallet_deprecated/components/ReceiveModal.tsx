import React, { useState } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { 
  ArrowDownToLine, 
  Copy, 
  Download,
  Share2,
  CheckCircle
} from 'lucide-react';
import { useLanguage } from '@/context/LanguageContext';

interface ReceiveModalProps {
  open: boolean;
  onClose: () => void;
  address: string;
}

const ReceiveModal: React.FC<ReceiveModalProps> = ({ open, onClose, address }) => {
  const { isZh } = useLanguage();
  const [copied, setCopied] = useState(false);
  const [selectedToken, setSelectedToken] = useState('ETH');
  const [amount, setAmount] = useState('');

  if (!open) return null;

  const copyToClipboard = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch (err) {
      console.error('Failed to copy:', err);
    }
  };

  const shareAddress = async () => {
    if (navigator.share) {
      try {
        await navigator.share({
          title: isZh ? '我的钱包地址' : 'My Wallet Address',
          text: address,
        });
      } catch (err) {
        console.error('Failed to share:', err);
      }
    } else {
      copyToClipboard(address);
    }
  };

  const qrData = (() => {
    const payload = { address, token: selectedToken, amount: amount || undefined } as any;
    return JSON.stringify(payload);
  })();
  const qrUrl = `https://api.qrserver.com/v1/create-qr-code/?size=240x240&data=${encodeURIComponent(qrData)}`;

  const downloadQR = () => {
    try {
      const link = document.createElement('a');
      link.href = qrUrl;
      link.download = `wallet-${address.slice(0,6)}.png`;
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
    } catch (err) {
      console.error('Failed to download QR:', err);
    }
  };

  const generatePaymentLink = () => {
    const baseUrl = window.location.origin;
    const params = new URLSearchParams({
      address,
      token: selectedToken,
      ...(amount && { amount }),
    });
    return `${baseUrl}/receive?${params.toString()}`;
  };

  const paymentLink = generatePaymentLink();

  return (
    <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4">
      <Card className="w-full max-w-md">
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="flex items-center space-x-2">
              <ArrowDownToLine className="h-5 w-5" />
              <span>{isZh ? '接收代币' : 'Receive Tokens'}</span>
            </CardTitle>
            <Button variant="ghost" size="sm" onClick={onClose}>
              ×
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <Tabs defaultValue="address" className="space-y-4">
            <TabsList className="grid w-full grid-cols-2">
              <TabsTrigger value="address">
                {isZh ? '地址' : 'Address'}
              </TabsTrigger>
              <TabsTrigger value="qr">
                {isZh ? '二维码' : 'QR Code'}
              </TabsTrigger>
            </TabsList>

            <TabsContent value="address" className="space-y-4">
              <div className="text-center">
                <div className="w-16 h-16 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center text-white font-bold text-xl mx-auto mb-4">
                  {address.slice(2, 4).toUpperCase()}
                </div>
                <h3 className="font-medium mb-2">
                  {isZh ? '您的钱包地址' : 'Your Wallet Address'}
                </h3>
                <p className="text-sm text-gray-600 mb-4">
                  {isZh ? '分享此地址以接收代币' : 'Share this address to receive tokens'}
                </p>
              </div>

              <div className="space-y-2">
                <Label>{isZh ? '钱包地址' : 'Wallet Address'}</Label>
                <div className="flex items-center space-x-2">
                  <Input
                    value={address}
                    readOnly
                    className="font-mono text-sm"
                  />
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => copyToClipboard(address)}
                  >
                    {copied ? (
                      <CheckCircle className="h-4 w-4 text-green-500" />
                    ) : (
                      <Copy className="h-4 w-4" />
                    )}
                  </Button>
                </div>
              </div>

              <div className="flex space-x-2">
                <Button
                  variant="outline"
                  onClick={shareAddress}
                  className="flex-1"
                >
                  <Share2 className="h-4 w-4 mr-2" />
                  {isZh ? '分享' : 'Share'}
                </Button>
                <Button
                  variant="outline"
                  onClick={downloadQR}
                  className="flex-1"
                >
                  <Download className="h-4 w-4 mr-2" />
                  {isZh ? '下载' : 'Download'}
                </Button>
              </div>
            </TabsContent>

            <TabsContent value="qr" className="space-y-4">
              <div className="text-center">
                <div className="w-48 h-48 bg-gray-100 rounded-lg flex items-center justify-center mx-auto mb-4">
                  <img src={qrUrl} alt="qr" className="w-48 h-48 object-contain" />
                </div>
                <p className="text-sm text-gray-600 mb-4">
                  {isZh ? '扫描二维码以获取钱包地址' : 'Scan QR code to get wallet address'}
                </p>
              </div>

              <div className="space-y-4">
                <div className="space-y-2">
                  <Label>{isZh ? '代币类型' : 'Token Type'}</Label>
                  <select
                    value={selectedToken}
                    onChange={(e) => setSelectedToken(e.target.value)}
                    className="w-full px-3 py-2 border border-gray-300 rounded-md text-sm"
                  >
                    <option value="ETH">ETH</option>
                    <option value="AIZC">AIZC</option>
                    <option value="USDC">USDC</option>
                    <option value="ARB">ARB</option>
                  </select>
                </div>

                <div className="space-y-2">
                  <Label>{isZh ? '金额 (可选)' : 'Amount (Optional)'}</Label>
                  <Input
                    type="number"
                    placeholder="0.0"
                    value={amount}
                    onChange={(e) => setAmount(e.target.value)}
                  />
                </div>

                <div className="space-y-2">
                  <Label>{isZh ? '支付链接' : 'Payment Link'}</Label>
                  <div className="flex items-center space-x-2">
                    <Input
                      value={paymentLink}
                      readOnly
                      className="font-mono text-xs"
                    />
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => copyToClipboard(paymentLink)}
                    >
                      <Copy className="h-4 w-4" />
                    </Button>
                  </div>
                </div>
              </div>
            </TabsContent>
          </Tabs>

          <div className="mt-6 p-4 bg-yellow-50 rounded-lg">
            <div className="flex items-start space-x-2">
              <div className="w-5 h-5 bg-yellow-500 rounded-full flex items-center justify-center text-white text-xs font-bold">
                !
              </div>
              <div className="text-sm text-yellow-800">
                <p className="font-medium mb-1">
                  {isZh ? '安全提醒' : 'Security Notice'}
                </p>
                <p>
                  {isZh 
                    ? '请确保只向此地址发送支持的代币。发送不支持的代币可能导致资金丢失。'
                    : 'Please ensure you only send supported tokens to this address. Sending unsupported tokens may result in loss of funds.'
                  }
                </p>
              </div>
            </div>
          </div>

          <div className="mt-4">
            <Button onClick={onClose} className="w-full">
              {isZh ? '关闭' : 'Close'}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
};

export default ReceiveModal;
