/**
 * 配送地址表单
 * Shipping Address Form
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Card,
  CardContent,
} from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import {
  MapPin,
  Home,
  Building2,
  Briefcase,
  Plus,
  Check,
  Edit2,
} from 'lucide-react';
import { motion } from 'framer-motion';
import type { ShippingAddress } from '../../types/cart';

interface ShippingFormProps {
  initialAddress: ShippingAddress | null;
  onSubmit: (address: ShippingAddress) => void;
}

const savedAddresses: ShippingAddress[] = [
  {
    id: '1',
    name: '张三',
    phone: '138****8888',
    country: '中国',
    province: '广东省',
    city: '深圳市',
    district: '南山区',
    address: '科技园南路88号',
    zipCode: '518057',
    isDefault: true,
    label: 'home',
  },
  {
    id: '2',
    name: '李四',
    phone: '139****9999',
    country: '中国',
    province: '广东省',
    city: '深圳市',
    district: '福田区',
    address: '中心三路100号',
    zipCode: '518048',
    isDefault: false,
    label: 'work',
  },
];

const labelIcons = {
  home: Home,
  work: Briefcase,
  other: Building2,
};

const labelNames = {
  home: { zh: '家', en: 'Home' },
  work: { zh: '公司', en: 'Work' },
  other: { zh: '其他', en: 'Other' },
};

export function ShippingForm({ initialAddress, onSubmit }: ShippingFormProps) {
  const { isZh } = useLanguage();
  const [selectedAddressId, setSelectedAddressId] = useState<string | null>(
    initialAddress?.id || null
  );
  const [showNewAddressForm, setShowNewAddressForm] = useState(false);
  const [formData, setFormData] = useState<Partial<ShippingAddress>>({
    name: '',
    phone: '',
    country: '中国',
    province: '',
    city: '',
    district: '',
    address: '',
    zipCode: '',
    isDefault: false,
    label: 'home',
    ...initialAddress,
  });

  const handleSelectAddress = (address: ShippingAddress) => {
    setSelectedAddressId(address.id);
    setFormData(address);
    setShowNewAddressForm(false);
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (formData.name && formData.phone && formData.address) {
      onSubmit({
        ...formData,
        id: formData.id || Date.now().toString(),
      } as ShippingAddress);
    }
  };

  const handleNewAddress = () => {
    setSelectedAddressId(null);
    setFormData({
      name: '',
      phone: '',
      country: '中国',
      province: '',
      city: '',
      district: '',
      address: '',
      zipCode: '',
      isDefault: false,
      label: 'home',
    });
    setShowNewAddressForm(true);
  };

  return (
    <div className="space-y-6">
      {/* Saved Addresses */}
      {!showNewAddressForm && savedAddresses.length > 0 && (
        <div className="space-y-3">
          <h3 className="text-sm font-medium text-slate-400">
            {isZh ? '已保存的地址' : 'Saved Addresses'}
          </h3>
          <div className="grid gap-3">
            {savedAddresses.map((address) => {
              const Icon = labelIcons[address.label || 'home'];
              const isSelected = selectedAddressId === address.id;

              return (
                <motion.div
                  key={address.id}
                  whileHover={{ scale: 1.01 }}
                  whileTap={{ scale: 0.99 }}
                >
                  <Card
                    className={`cursor-pointer transition-colors ${
                      isSelected
                        ? 'border-orange-500 bg-orange-500/10'
                        : 'border-white/5 hover:border-white/20'
                    }`}
                    onClick={() => handleSelectAddress(address)}
                  >
                    <CardContent className="p-4">
                      <div className="flex items-start gap-3">
                        <div className="w-10 h-10 rounded-lg bg-slate-700 flex items-center justify-center flex-shrink-0">
                          <Icon className="w-5 h-5 text-slate-400" />
                        </div>
                        <div className="flex-1 min-w-0">
                          <div className="flex items-center gap-2">
                            <span className="font-medium text-white">
                              {address.name}
                            </span>
                            <Badge
                              variant="secondary"
                              className="bg-slate-700 text-slate-300 text-xs"
                            >
                              {isZh
                                ? labelNames[address.label || 'home'].zh
                                : labelNames[address.label || 'home'].en}
                            </Badge>
                            {address.isDefault && (
                              <Badge
                                variant="secondary"
                                className="bg-orange-500/20 text-orange-400 text-xs"
                              >
                                {isZh ? '默认' : 'Default'}
                              </Badge>
                            )}
                          </div>
                          <p className="text-sm text-slate-400 mt-1">
                            {address.phone}
                          </p>
                          <p className="text-sm text-slate-300 mt-2">
                            {address.province} {address.city} {address.district}
                            <br />
                            {address.address}
                          </p>
                        </div>
                        {isSelected && (
                          <div className="w-6 h-6 rounded-full bg-orange-500 flex items-center justify-center">
                            <Check className="w-4 h-4 text-white" />
                          </div>
                        )}
                      </div>
                    </CardContent>
                  </Card>
                </motion.div>
              );
            })}
          </div>

          <Button
            variant="outline"
            onClick={handleNewAddress}
            className="w-full border-dashed border-white/20 text-slate-400 hover:text-white hover:border-white/40"
          >
            <Plus className="w-4 h-4 mr-2" />
            {isZh ? '添加新地址' : 'Add New Address'}
          </Button>

          {selectedAddressId && (
            <Button
              onClick={() => {
                const address = savedAddresses.find((a) => a.id === selectedAddressId);
                if (address) onSubmit(address);
              }}
              className="w-full bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
            >
              <MapPin className="w-4 h-4 mr-2" />
              {isZh ? '使用此地址' : 'Use This Address'}
            </Button>
          )}
        </div>
      )}

      {/* New Address Form */}
      {(showNewAddressForm || savedAddresses.length === 0) && (
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-2">
              <Label htmlFor="name" className="text-slate-300">
                {isZh ? '收件人姓名' : 'Recipient Name'} *
              </Label>
              <Input
                id="name"
                value={formData.name}
                onChange={(e) =>
                  setFormData({ ...formData, name: e.target.value })
                }
                placeholder={isZh ? '请输入姓名' : 'Enter name'}
                className="bg-slate-700/50 border-white/10 text-white"
                required
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="phone" className="text-slate-300">
                {isZh ? '手机号码' : 'Phone Number'} *
              </Label>
              <Input
                id="phone"
                type="tel"
                value={formData.phone}
                onChange={(e) =>
                  setFormData({ ...formData, phone: e.target.value })
                }
                placeholder={isZh ? '请输入手机号' : 'Enter phone number'}
                className="bg-slate-700/50 border-white/10 text-white"
                required
              />
            </div>
          </div>

          <div className="grid grid-cols-3 gap-4">
            <div className="space-y-2">
              <Label className="text-slate-300">
                {isZh ? '省份' : 'Province'} *
              </Label>
              <Select
                value={formData.province}
                onValueChange={(value) =>
                  setFormData({ ...formData, province: value })
                }
              >
                <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                  <SelectValue placeholder={isZh ? '选择省份' : 'Select province'} />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-white/10">
                  <SelectItem value="广东省">广东省</SelectItem>
                  <SelectItem value="北京市">北京市</SelectItem>
                  <SelectItem value="上海市">上海市</SelectItem>
                  <SelectItem value="浙江省">浙江省</SelectItem>
                  <SelectItem value="江苏省">江苏省</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label className="text-slate-300">
                {isZh ? '城市' : 'City'} *
              </Label>
              <Select
                value={formData.city}
                onValueChange={(value) =>
                  setFormData({ ...formData, city: value })
                }
              >
                <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                  <SelectValue placeholder={isZh ? '选择城市' : 'Select city'} />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-white/10">
                  <SelectItem value="深圳市">深圳市</SelectItem>
                  <SelectItem value="广州市">广州市</SelectItem>
                  <SelectItem value="北京市">北京市</SelectItem>
                  <SelectItem value="上海市">上海市</SelectItem>
                  <SelectItem value="杭州市">杭州市</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label className="text-slate-300">
                {isZh ? '区县' : 'District'} *
              </Label>
              <Select
                value={formData.district}
                onValueChange={(value) =>
                  setFormData({ ...formData, district: value })
                }
              >
                <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                  <SelectValue placeholder={isZh ? '选择区县' : 'Select district'} />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-white/10">
                  <SelectItem value="南山区">南山区</SelectItem>
                  <SelectItem value="福田区">福田区</SelectItem>
                  <SelectItem value="罗湖区">罗湖区</SelectItem>
                  <SelectItem value="宝安区">宝安区</SelectItem>
                  <SelectItem value="龙岗区">龙岗区</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          <div className="space-y-2">
            <Label htmlFor="address" className="text-slate-300">
              {isZh ? '详细地址' : 'Street Address'} *
            </Label>
            <Input
              id="address"
              value={formData.address}
              onChange={(e) =>
                setFormData({ ...formData, address: e.target.value })
              }
              placeholder={isZh ? '请输入街道地址、门牌号' : 'Enter street address, building number'}
              className="bg-slate-700/50 border-white/10 text-white"
              required
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-2">
              <Label htmlFor="zipCode" className="text-slate-300">
                {isZh ? '邮政编码' : 'ZIP Code'}
              </Label>
              <Input
                id="zipCode"
                value={formData.zipCode}
                onChange={(e) =>
                  setFormData({ ...formData, zipCode: e.target.value })
                }
                placeholder={isZh ? '选填' : 'Optional'}
                className="bg-slate-700/50 border-white/10 text-white"
              />
            </div>

            <div className="space-y-2">
              <Label className="text-slate-300">
                {isZh ? '地址标签' : 'Address Label'}
              </Label>
              <Select
                value={formData.label}
                onValueChange={(value: 'home' | 'work' | 'other') =>
                  setFormData({ ...formData, label: value })
                }
              >
                <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-white/10">
                  <SelectItem value="home">
                    {isZh ? labelNames.home.zh : labelNames.home.en}
                  </SelectItem>
                  <SelectItem value="work">
                    {isZh ? labelNames.work.zh : labelNames.work.en}
                  </SelectItem>
                  <SelectItem value="other">
                    {isZh ? labelNames.other.zh : labelNames.other.en}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          <div className="flex items-center gap-4 pt-4">
            {showNewAddressForm && savedAddresses.length > 0 && (
              <Button
                type="button"
                variant="outline"
                onClick={() => setShowNewAddressForm(false)}
                className="border-white/10 text-white hover:bg-white/10"
              >
                {isZh ? '取消' : 'Cancel'}
              </Button>
            )}
            <Button
              type="submit"
              className="flex-1 bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
            >
              <MapPin className="w-4 h-4 mr-2" />
              {isZh ? '保存并继续' : 'Save & Continue'}
            </Button>
          </div>
        </form>
      )}
    </div>
  );
}
