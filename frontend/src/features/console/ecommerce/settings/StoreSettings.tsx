/**
 * 店铺设置组件
 * Store Settings Component
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/hooks/use-toast';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Badge } from '@/components/ui/badge';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Store,
  Mail,
  Phone,
  MapPin,
  Truck,
  CreditCard,
  Bell,
  FileText,
  Save,
  Upload,
  Globe,
  Clock,
  Package,
  Percent,
  Receipt,
} from 'lucide-react';
import type { StoreSettings as StoreSettingsType } from '../types/store';

export function StoreSettings() {
  const { isZh } = useLanguage();
  const { toast } = useToast();

  const [settings, setSettings] = useState<StoreSettingsType>({
    general: {
      storeName: isZh ? '我的店铺' : 'My Store',
      storeDescription: '',
      defaultLanguage: 'zh-CN',
      supportedLanguages: ['zh-CN', 'en-US'],
      defaultCurrency: 'CNY',
      supportedCurrencies: ['CNY', 'USD'],
      timezone: 'Asia/Shanghai',
      weightUnit: 'kg',
      dimensionUnit: 'cm',
      dateFormat: 'YYYY-MM-DD',
      timeFormat: '24h',
    },
    contact: {
      email: 'contact@example.com',
      phone: '',
      socialLinks: {},
    },
    shipping: {
      originAddress: {
        street: '',
        city: '',
        state: '',
        zipCode: '',
        country: 'CN',
      },
      shippingMethods: [],
      defaultShippingMethod: '',
      calculateTax: true,
      taxBasedOn: 'shipping',
      taxDisplay: 'incl',
    },
    payment: {
      currency: 'CNY',
      currencySymbol: '¥',
      currencyPosition: 'before',
      decimalSeparator: '.',
      thousandSeparator: ',',
      decimals: 2,
      methods: [],
      taxSettings: {
        enabled: true,
        pricesIncludeTax: true,
        taxRates: [],
      },
      invoiceSettings: {
        enabled: true,
        prefix: 'INV-',
        suffix: '',
        padding: 6,
        nextNumber: 1,
        template: 'default',
      },
    },
    notification: {
      orderConfirmation: true,
      orderShipped: true,
      orderDelivered: true,
      lowStock: true,
      newReview: true,
      newCustomer: false,
      abandonedCart: true,
      emailTemplates: [],
    },
    legal: {
      gdprEnabled: true,
      cookieConsent: true,
    },
  });

  const [isSaving, setIsSaving] = useState(false);

  const handleSave = async () => {
    setIsSaving(true);
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1500));
    setIsSaving(false);
    toast({
      title: isZh ? '设置已保存' : 'Settings Saved',
      description: isZh ? '所有更改已成功保存' : 'All changes have been saved successfully',
    });
  };

  const updateGeneral = (updates: Partial<StoreSettingsType['general']>) => {
    setSettings(prev => ({ ...prev, general: { ...prev.general, ...updates } }));
  };

  const updateContact = (updates: Partial<StoreSettingsType['contact']>) => {
    setSettings(prev => ({ ...prev, contact: { ...prev.contact, ...updates } }));
  };

  const updateShipping = (updates: Partial<StoreSettingsType['shipping']>) => {
    setSettings(prev => ({ ...prev, shipping: { ...prev.shipping, ...updates } }));
  };

  const updatePayment = (updates: Partial<StoreSettingsType['payment']>) => {
    setSettings(prev => ({ ...prev, payment: { ...prev.payment, ...updates } }));
  };

  const updateNotification = (updates: Partial<StoreSettingsType['notification']>) => {
    setSettings(prev => ({ ...prev, notification: { ...prev.notification, ...updates } }));
  };

  const updateLegal = (updates: Partial<StoreSettingsType['legal']>) => {
    setSettings(prev => ({ ...prev, legal: { ...prev.legal, ...updates } }));
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold text-white">
          {isZh ? '店铺设置' : 'Store Settings'}
        </h2>
        <Button
          onClick={handleSave}
          disabled={isSaving}
          className="bg-orange-500 hover:bg-orange-600"
        >
          <Save className="w-4 h-4 mr-2" />
          {isSaving ? (isZh ? '保存中...' : 'Saving...') : (isZh ? '保存设置' : 'Save Settings')}
        </Button>
      </div>

      <Tabs defaultValue="general" className="w-full">
        <TabsList className="bg-slate-800/50 border-white/10">
          <TabsTrigger value="general" className="data-[state=active]:bg-orange-500">
            <Store className="w-4 h-4 mr-2" />
            {isZh ? '基本信息' : 'General'}
          </TabsTrigger>
          <TabsTrigger value="contact" className="data-[state=active]:bg-orange-500">
            <Mail className="w-4 h-4 mr-2" />
            {isZh ? '联系方式' : 'Contact'}
          </TabsTrigger>
          <TabsTrigger value="shipping" className="data-[state=active]:bg-orange-500">
            <Truck className="w-4 h-4 mr-2" />
            {isZh ? '配送设置' : 'Shipping'}
          </TabsTrigger>
          <TabsTrigger value="payment" className="data-[state=active]:bg-orange-500">
            <CreditCard className="w-4 h-4 mr-2" />
            {isZh ? '支付设置' : 'Payment'}
          </TabsTrigger>
          <TabsTrigger value="notification" className="data-[state=active]:bg-orange-500">
            <Bell className="w-4 h-4 mr-2" />
            {isZh ? '通知设置' : 'Notifications'}
          </TabsTrigger>
          <TabsTrigger value="legal" className="data-[state=active]:bg-orange-500">
            <FileText className="w-4 h-4 mr-2" />
            {isZh ? '法律合规' : 'Legal'}
          </TabsTrigger>
        </TabsList>

        <ScrollArea className="h-[calc(100vh-350px)]">
          {/* General Settings */}
          <TabsContent value="general" className="mt-6 space-y-4">
            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white text-base">
                  {isZh ? '基本信息' : 'General Information'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '店铺名称' : 'Store Name'}</Label>
                  <Input
                    value={settings.general.storeName}
                    onChange={(e) => updateGeneral({ storeName: e.target.value })}
                    className="bg-slate-700/50 border-white/10 text-white"
                  />
                </div>

                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '店铺描述' : 'Store Description'}</Label>
                  <textarea
                    value={settings.general.storeDescription}
                    onChange={(e) => updateGeneral({ storeDescription: e.target.value })}
                    className="w-full h-20 px-3 py-2 bg-slate-700/50 border border-white/10 rounded-md text-white text-sm resize-none focus:outline-none focus:ring-2 focus:ring-orange-500/50"
                    placeholder={isZh ? '简要描述您的店铺' : 'Briefly describe your store'}
                  />
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '默认语言' : 'Default Language'}</Label>
                    <Select
                      value={settings.general.defaultLanguage}
                      onValueChange={(value) => updateGeneral({ defaultLanguage: value })}
                    >
                      <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="zh-CN">简体中文</SelectItem>
                        <SelectItem value="en-US">English</SelectItem>
                        <SelectItem value="ja-JP">日本語</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '默认货币' : 'Default Currency'}</Label>
                    <Select
                      value={settings.general.defaultCurrency}
                      onValueChange={(value) => updateGeneral({ defaultCurrency: value })}
                    >
                      <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="CNY">CNY (¥)</SelectItem>
                        <SelectItem value="USD">USD ($)</SelectItem>
                        <SelectItem value="EUR">EUR (€)</SelectItem>
                        <SelectItem value="JPY">JPY (¥)</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>

                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '时区' : 'Timezone'}</Label>
                  <Select
                    value={settings.general.timezone}
                    onValueChange={(value) => updateGeneral({ timezone: value })}
                  >
                    <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="Asia/Shanghai">Asia/Shanghai (GMT+8)</SelectItem>
                      <SelectItem value="America/New_York">America/New_York (GMT-5)</SelectItem>
                      <SelectItem value="Europe/London">Europe/London (GMT+0)</SelectItem>
                      <SelectItem value="Asia/Tokyo">Asia/Tokyo (GMT+9)</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* Contact Settings */}
          <TabsContent value="contact" className="mt-6 space-y-4">
            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white text-base">
                  {isZh ? '联系方式' : 'Contact Information'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '联系邮箱' : 'Contact Email'}</Label>
                  <Input
                    type="email"
                    value={settings.contact.email}
                    onChange={(e) => updateContact({ email: e.target.value })}
                    className="bg-slate-700/50 border-white/10 text-white"
                  />
                </div>

                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '联系电话' : 'Contact Phone'}</Label>
                  <Input
                    value={settings.contact.phone}
                    onChange={(e) => updateContact({ phone: e.target.value })}
                    className="bg-slate-700/50 border-white/10 text-white"
                  />
                </div>

                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '社交媒体链接' : 'Social Media Links'}</Label>
                  <div className="grid grid-cols-2 gap-4">
                    <Input
                      placeholder="Facebook"
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                    <Input
                      placeholder="Twitter"
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                    <Input
                      placeholder="Instagram"
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                    <Input
                      placeholder="Telegram"
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* Shipping Settings */}
          <TabsContent value="shipping" className="mt-6 space-y-4">
            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white text-base">
                  {isZh ? '发货地址' : 'Shipping Origin'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '街道地址' : 'Street Address'}</Label>
                    <Input
                      value={settings.shipping.originAddress.street}
                      onChange={(e) =>
                        updateShipping({
                          originAddress: { ...settings.shipping.originAddress, street: e.target.value },
                        })
                      }
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '城市' : 'City'}</Label>
                    <Input
                      value={settings.shipping.originAddress.city}
                      onChange={(e) =>
                        updateShipping({
                          originAddress: { ...settings.shipping.originAddress, city: e.target.value },
                        })
                      }
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                </div>

                <div className="grid grid-cols-3 gap-4">
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '省份/州' : 'State/Province'}</Label>
                    <Input
                      value={settings.shipping.originAddress.state}
                      onChange={(e) =>
                        updateShipping({
                          originAddress: { ...settings.shipping.originAddress, state: e.target.value },
                        })
                      }
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '邮编' : 'ZIP Code'}</Label>
                    <Input
                      value={settings.shipping.originAddress.zipCode}
                      onChange={(e) =>
                        updateShipping({
                          originAddress: { ...settings.shipping.originAddress, zipCode: e.target.value },
                        })
                      }
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '国家' : 'Country'}</Label>
                    <Select
                      value={settings.shipping.originAddress.country}
                      onValueChange={(value) =>
                        updateShipping({
                          originAddress: { ...settings.shipping.originAddress, country: value },
                        })
                      }
                    >
                      <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="CN">中国</SelectItem>
                        <SelectItem value="US">United States</SelectItem>
                        <SelectItem value="JP">Japan</SelectItem>
                        <SelectItem value="GB">United Kingdom</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
              </CardContent>
            </Card>

            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white text-base">
                  {isZh ? '税费设置' : 'Tax Settings'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <Label className="text-white">{isZh ? '计算税费' : 'Calculate Tax'}</Label>
                  <Switch
                    checked={settings.shipping.calculateTax}
                    onCheckedChange={(checked) => updateShipping({ calculateTax: checked })}
                  />
                </div>

                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <Label className="text-white">{isZh ? '价格含税' : 'Prices Include Tax'}</Label>
                  <Switch
                    checked={settings.payment.taxSettings.pricesIncludeTax}
                    onCheckedChange={(checked) =>
                      updatePayment({
                        taxSettings: { ...settings.payment.taxSettings, pricesIncludeTax: checked },
                      })
                    }
                  />
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* Payment Settings */}
          <TabsContent value="payment" className="mt-6 space-y-4">
            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white text-base">
                  {isZh ? '货币设置' : 'Currency Settings'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '货币符号' : 'Currency Symbol'}</Label>
                    <Input
                      value={settings.payment.currencySymbol}
                      onChange={(e) => updatePayment({ currencySymbol: e.target.value })}
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '小数位数' : 'Decimal Places'}</Label>
                    <Input
                      type="number"
                      value={settings.payment.decimals}
                      onChange={(e) => updatePayment({ decimals: parseInt(e.target.value) })}
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                </div>
              </CardContent>
            </Card>

            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white text-base">
                  {isZh ? '发票设置' : 'Invoice Settings'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <Label className="text-white">{isZh ? '启用发票' : 'Enable Invoices'}</Label>
                  <Switch
                    checked={settings.payment.invoiceSettings.enabled}
                    onCheckedChange={(checked) =>
                      updatePayment({
                        invoiceSettings: { ...settings.payment.invoiceSettings, enabled: checked },
                      })
                    }
                  />
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '发票前缀' : 'Invoice Prefix'}</Label>
                    <Input
                      value={settings.payment.invoiceSettings.prefix}
                      onChange={(e) =>
                        updatePayment({
                          invoiceSettings: { ...settings.payment.invoiceSettings, prefix: e.target.value },
                        })
                      }
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-white">{isZh ? '起始编号' : 'Starting Number'}</Label>
                    <Input
                      type="number"
                      value={settings.payment.invoiceSettings.nextNumber}
                      onChange={(e) =>
                        updatePayment({
                          invoiceSettings: { ...settings.payment.invoiceSettings, nextNumber: parseInt(e.target.value) },
                        })
                      }
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* Notification Settings */}
          <TabsContent value="notification" className="mt-6 space-y-4">
            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white text-base">
                  {isZh ? '邮件通知' : 'Email Notifications'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                {[
                  { key: 'orderConfirmation', label: isZh ? '订单确认' : 'Order Confirmation' },
                  { key: 'orderShipped', label: isZh ? '订单发货' : 'Order Shipped' },
                  { key: 'orderDelivered', label: isZh ? '订单送达' : 'Order Delivered' },
                  { key: 'lowStock', label: isZh ? '库存不足' : 'Low Stock Alert' },
                  { key: 'newReview', label: isZh ? '新评价' : 'New Review' },
                  { key: 'newCustomer', label: isZh ? '新客户' : 'New Customer' },
                  { key: 'abandonedCart', label: isZh ? '购物车放弃' : 'Abandoned Cart' },
                ].map((item) => (
                  <div
                    key={item.key}
                    className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg"
                  >
                    <Label className="text-white">{item.label}</Label>
                    <Switch
                      checked={settings.notification[item.key as keyof typeof settings.notification] as boolean}
                      onCheckedChange={(checked) =>
                        updateNotification({ [item.key]: checked })
                      }
                    />
                  </div>
                ))}
              </CardContent>
            </Card>
          </TabsContent>

          {/* Legal Settings */}
          <TabsContent value="legal" className="mt-6 space-y-4">
            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader>
                <CardTitle className="text-white text-base">
                  {isZh ? '合规设置' : 'Compliance Settings'}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <div>
                    <Label className="text-white">GDPR</Label>
                    <p className="text-sm text-gray-400">
                      {isZh ? '启用GDPR合规功能' : 'Enable GDPR compliance features'}
                    </p>
                  </div>
                  <Switch
                    checked={settings.legal.gdprEnabled}
                    onCheckedChange={(checked) => updateLegal({ gdprEnabled: checked })}
                  />
                </div>

                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <div>
                    <Label className="text-white">{isZh ? 'Cookie同意' : 'Cookie Consent'}</Label>
                    <p className="text-sm text-gray-400">
                      {isZh ? '显示Cookie同意弹窗' : 'Show cookie consent banner'}
                    </p>
                  </div>
                  <Switch
                    checked={settings.legal.cookieConsent}
                    onCheckedChange={(checked) => updateLegal({ cookieConsent: checked })}
                  />
                </div>
              </CardContent>
            </Card>
          </TabsContent>
        </ScrollArea>
      </Tabs>
    </div>
  );
}
