/**
 * 购物车项组件
 * Cart Item Component
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useCartStore } from '../../stores/cartStore';
import type { CartItem as CartItemType } from '../../types/cart';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Trash2,
  Heart,
  ShoppingCart,
  Minus,
  Plus,
  Package,
  AlertCircle,
} from 'lucide-react';
import { motion } from 'framer-motion';

interface CartItemProps {
  item: CartItemType;
  isSaved?: boolean;
  onSaveForLater?: () => void;
  onMoveToCart?: () => void;
}

export function CartItem({ item, isSaved, onSaveForLater, onMoveToCart }: CartItemProps) {
  const { isZh } = useLanguage();
  const { updateQuantity, removeItem } = useCartStore();
  const [quantity, setQuantity] = useState(item.quantity.toString());

  const handleQuantityChange = (value: string) => {
    setQuantity(value);
    const numValue = parseInt(value, 10);
    if (!isNaN(numValue) && numValue >= 0) {
      updateQuantity(item.productId, numValue, item.sku);
    }
  };

  const handleIncrement = () => {
    const newQuantity = item.quantity + 1;
    if (newQuantity <= item.stock) {
      updateQuantity(item.productId, newQuantity, item.sku);
      setQuantity(newQuantity.toString());
    }
  };

  const handleDecrement = () => {
    if (item.quantity > 1) {
      const newQuantity = item.quantity - 1;
      updateQuantity(item.productId, newQuantity, item.sku);
      setQuantity(newQuantity.toString());
    }
  };

  const handleRemove = () => {
    removeItem(item.productId, item.sku);
  };

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'AIZC',
      minimumFractionDigits: 2,
    }).format(price);
  };

  const isLowStock = item.stock <= 5;
  const isOutOfStock = item.stock === 0;

  return (
    <motion.div
      layout
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, x: -100 }}
      className={`p-4 border-b border-white/5 last:border-b-0 ${
        isSaved ? 'opacity-70' : ''
      }`}
    >
      <div className="flex gap-4">
        {/* Product Image */}
        <div className="relative w-24 h-24 flex-shrink-0">
          <img
            src={item.image}
            alt={item.name}
            className="w-full h-full object-cover rounded-lg bg-slate-700"
          />
          {isOutOfStock && (
            <div className="absolute inset-0 bg-black/60 rounded-lg flex items-center justify-center">
              <span className="text-xs text-white font-medium">
                {isZh ? '缺货' : 'Out of Stock'}
              </span>
            </div>
          )}
        </div>

        {/* Product Info */}
        <div className="flex-1 min-w-0">
          <div className="flex items-start justify-between gap-2">
            <div>
              <h3 className="font-medium text-white truncate">{item.name}</h3>
              <p className="text-sm text-slate-400 mt-1">SKU: {item.sku}</p>

              {/* Specs */}
              {Object.entries(item.specs).length > 0 && (
                <div className="flex flex-wrap gap-1 mt-2">
                  {Object.entries(item.specs).map(([key, value]) => (
                    <Badge
                      key={key}
                      variant="secondary"
                      className="bg-slate-700 text-slate-300 text-xs"
                    >
                      {key}: {value}
                    </Badge>
                  ))}
                </div>
              )}

              {/* Stock Warning */}
              {isLowStock && !isOutOfStock && !isSaved && (
                <div className="flex items-center gap-1 mt-2 text-amber-400 text-sm">
                  <AlertCircle className="w-4 h-4" />
                  <span>
                    {isZh
                      ? `仅剩 ${item.stock} 件`
                      : `Only ${item.stock} left`}
                  </span>
                </div>
              )}
            </div>

            {/* Price */}
            <div className="text-right">
              <p className="font-semibold text-white">
                {formatPrice(item.price * item.quantity)}
              </p>
              <p className="text-sm text-slate-400">
                {formatPrice(item.price)} {isZh ? '/ 件' : '/ each'}
              </p>
            </div>
          </div>

          {/* Actions */}
          <div className="flex items-center justify-between mt-4">
            {!isSaved ? (
              <>
                {/* Quantity Controls */}
                <div className="flex items-center gap-2">
                  <Button
                    variant="outline"
                    size="icon"
                    className="h-8 w-8 border-white/10 text-white hover:bg-white/10"
                    onClick={handleDecrement}
                    disabled={item.quantity <= 1}
                  >
                    <Minus className="w-4 h-4" />
                  </Button>
                  <Input
                    type="number"
                    min={1}
                    max={item.stock}
                    value={quantity}
                    onChange={(e) => handleQuantityChange(e.target.value)}
                    className="w-16 h-8 text-center bg-slate-700/50 border-white/10 text-white"
                  />
                  <Button
                    variant="outline"
                    size="icon"
                    className="h-8 w-8 border-white/10 text-white hover:bg-white/10"
                    onClick={handleIncrement}
                    disabled={item.quantity >= item.stock}
                  >
                    <Plus className="w-4 h-4" />
                  </Button>
                </div>

                {/* Action Buttons */}
                <div className="flex items-center gap-2">
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={onSaveForLater}
                    className="text-slate-400 hover:text-pink-400 hover:bg-pink-500/10"
                  >
                    <Heart className="w-4 h-4 mr-1" />
                    {isZh ? '稍后' : 'Later'}
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={handleRemove}
                    className="text-slate-400 hover:text-red-400 hover:bg-red-500/10"
                  >
                    <Trash2 className="w-4 h-4 mr-1" />
                    {isZh ? '删除' : 'Remove'}
                  </Button>
                </div>
              </>
            ) : (
              <>
                {/* Saved Item Actions */}
                <div className="flex items-center gap-2">
                  <span className="text-sm text-slate-500">
                    {isZh ? '已保存' : 'Saved'}
                  </span>
                </div>
                <div className="flex items-center gap-2">
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={onMoveToCart}
                    className="text-slate-400 hover:text-orange-400 hover:bg-orange-500/10"
                  >
                    <ShoppingCart className="w-4 h-4 mr-1" />
                    {isZh ? '移回购物车' : 'Move to Cart'}
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={handleRemove}
                    className="text-slate-400 hover:text-red-400 hover:bg-red-500/10"
                  >
                    <Trash2 className="w-4 h-4 mr-1" />
                    {isZh ? '删除' : 'Remove'}
                  </Button>
                </div>
              </>
            )}
          </div>
        </div>
      </div>
    </motion.div>
  );
}
