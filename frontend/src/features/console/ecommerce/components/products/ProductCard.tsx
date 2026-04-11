/**
 * 商品卡片组件
 * Product Card Component
 */

import { useLanguage } from '@/context/LanguageContext';
import { useCartStore } from '../../stores/cartStore';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import {
  ShoppingCart,
  Star,
  Heart,
  Eye,
  Check,
} from 'lucide-react';
import { motion } from 'framer-motion';
import { useState } from 'react';
import type { Product } from '../../types';

interface ProductCardProps {
  product: Product;
  viewMode?: 'grid' | 'list';
  onClick?: () => void;
}

export function ProductCard({ product, viewMode = 'grid', onClick }: ProductCardProps) {
  const { isZh } = useLanguage();
  const { addItem } = useCartStore();
  const [isAdding, setIsAdding] = useState(false);
  const [isLiked, setIsLiked] = useState(false);

  const handleAddToCart = (e: React.MouseEvent) => {
    e.stopPropagation();
    setIsAdding(true);

    addItem({
      id: `${product.id}-${product.sku}`,
      productId: product.id,
      name: product.name,
      description: product.description,
      price: product.price,
      originalPrice: product.originalPrice,
      quantity: 1,
      image: product.images[0] || '/placeholder-product.jpg',
      sku: product.sku,
      specs: {},
      stock: product.stock,
      category: product.category?.name,
      tags: product.tags,
      addedAt: new Date().toISOString(),
    });

    setTimeout(() => setIsAdding(false), 1000);
  };

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'AIZC',
      minimumFractionDigits: 2,
    }).format(price);
  };

  const discount = product.originalPrice
    ? Math.round(((product.originalPrice - product.price) / product.originalPrice) * 100)
    : 0;

  // 计算折扣（几折），如 85折、5折
  const discountLabel = product.originalPrice
    ? `${Math.round((product.price / product.originalPrice) * 10)}折`
    : '';

  if (viewMode === 'list') {
    return (
      <motion.div
        layout
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        whileHover={{ y: -2 }}
      >
        <Card
          className="bg-slate-800/50 border-white/5 hover:border-orange-500/30 transition-colors cursor-pointer overflow-hidden"
          onClick={onClick}
        >
          <CardContent className="p-0">
            <div className="flex">
              {/* Image - 高度控制 */}
              <div className="relative w-48 h-[180px] flex-shrink-0">
                <img
                  src={product.images[0] || '/placeholder-product.jpg'}
                  alt={product.name}
                  className="w-full h-full object-cover"
                />
                {discount > 0 && (
                  <div className="absolute top-2 left-2 bg-red-500 text-white px-2 py-1 rounded text-xs font-bold">
                    {discountLabel}
                  </div>
                )}
                {product.status === 'out_of_stock' && (
                  <div className="absolute inset-0 bg-black/60 flex items-center justify-center">
                    <Badge variant="secondary" className="bg-slate-700">
                      {isZh ? '缺货' : 'Out of Stock'}
                    </Badge>
                  </div>
                )}
              </div>

              {/* Content */}
              <div className="flex-1 p-4 flex flex-col">
                <div className="flex-1">
                  <div className="flex items-start justify-between">
                    <div>
                      <h3 className="font-semibold text-white text-lg">{product.name}</h3>
                      <p className="text-sm text-slate-400 mt-1 line-clamp-2">
                        {product.description}
                      </p>
                    </div>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={(e) => {
                        e.stopPropagation();
                        setIsLiked(!isLiked);
                      }}
                      className={isLiked ? 'text-red-400' : 'text-slate-400'}
                    >
                      <Heart className={`w-5 h-5 ${isLiked ? 'fill-current' : ''}`} />
                    </Button>
                  </div>

                  {/* Tags */}
                  <div className="flex flex-wrap gap-2 mt-3">
                    {product.tags.slice(0, 3).map((tag) => (
                      <Badge key={tag} variant="secondary" className="bg-slate-700 text-slate-300">
                        {tag}
                      </Badge>
                    ))}
                  </div>

                  {/* Rating */}
                  <div className="flex items-center gap-2 mt-3">
                    <Star className="w-4 h-4 text-yellow-400 fill-yellow-400" />
                    <span className="text-white font-medium">{product.rating}</span>
                    <span className="text-slate-400">({product.reviewCount})</span>
                    <span className="text-slate-500">|</span>
                    <span className="text-slate-400">{product.sales} {isZh ? '已售' : 'sold'}</span>
                  </div>
                </div>

                {/* Price & Action */}
                <div className="flex items-end justify-between mt-4">
                  <div>
                    <div className="flex items-baseline gap-2">
                      <span className="text-2xl font-bold text-white">
                        {formatPrice(product.price)}
                      </span>
                      {product.originalPrice && (
                        <span className="text-sm text-slate-500 line-through">
                          {formatPrice(product.originalPrice)}
                        </span>
                      )}
                    </div>
                    <p className="text-sm text-slate-400 mt-1">
                      {isZh ? '库存' : 'Stock'}: {product.stock}
                    </p>
                  </div>

                  <Button
                    onClick={handleAddToCart}
                    disabled={product.status === 'out_of_stock' || isAdding}
                    className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
                  >
                    {isAdding ? (
                      <Check className="w-4 h-4" />
                    ) : (
                      <>
                        <ShoppingCart className="w-4 h-4 mr-2" />
                        {isZh ? '加入购物车' : 'Add to Cart'}
                      </>
                    )}
                  </Button>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>
      </motion.div>
    );
  }

  // Grid View
  return (
    <motion.div
      layout
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      whileHover={{ y: -4 }}
    >
      <Card
        className="bg-slate-800/50 border-white/5 hover:border-orange-500/30 transition-colors cursor-pointer overflow-hidden group"
        onClick={onClick}
      >
        <CardContent className="p-0">
          {/* Image - 高度控制为最大200px */}
          <div className="relative h-[200px] overflow-hidden">
            <img
              src={product.images[0] || '/placeholder-product.jpg'}
              alt={product.name}
              className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
            />
            {discount > 0 && (
              <div className="absolute top-2 left-2 bg-red-500 text-white px-2 py-1 rounded text-xs font-bold">
                {discountLabel}
              </div>
            )}
            {product.status === 'out_of_stock' && (
              <div className="absolute inset-0 bg-black/60 flex items-center justify-center">
                <Badge variant="secondary" className="bg-slate-700">
                  {isZh ? '缺货' : 'Out of Stock'}
                </Badge>
              </div>
            )}
            {/* Quick Actions */}
            <div className="absolute top-2 right-2 flex flex-col gap-2 opacity-0 group-hover:opacity-100 transition-opacity">
              <Button
                variant="secondary"
                size="icon"
                className="w-8 h-8 bg-slate-800/80 hover:bg-slate-700"
                onClick={(e) => {
                  e.stopPropagation();
                  setIsLiked(!isLiked);
                }}
              >
                <Heart className={`w-4 h-4 ${isLiked ? 'text-red-400 fill-current' : 'text-white'}`} />
              </Button>
              <Button
                variant="secondary"
                size="icon"
                className="w-8 h-8 bg-slate-800/80 hover:bg-slate-700"
                onClick={(e) => e.stopPropagation()}
              >
                <Eye className="w-4 h-4 text-white" />
              </Button>
            </div>
          </div>

          {/* Content */}
          <div className="p-4">
            <h3 className="font-medium text-white line-clamp-1">{product.name}</h3>
            <p className="text-sm text-slate-400 mt-1 line-clamp-1">{product.description}</p>

            {/* Rating */}
            <div className="flex items-center gap-2 mt-2">
              <Star className="w-3 h-3 text-yellow-400 fill-yellow-400" />
              <span className="text-sm text-white">{product.rating}</span>
              <span className="text-xs text-slate-500">({product.reviewCount})</span>
            </div>

            {/* Price & Action */}
            <div className="flex items-center justify-between mt-3">
              <div>
                <span className="text-lg font-bold text-white">{formatPrice(product.price)}</span>
                {product.originalPrice && (
                  <span className="text-xs text-slate-500 line-through ml-2">
                    {formatPrice(product.originalPrice)}
                  </span>
                )}
              </div>
              <Button
                size="sm"
                onClick={handleAddToCart}
                disabled={product.status === 'out_of_stock' || isAdding}
                className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
              >
                {isAdding ? (
                  <Check className="w-4 h-4" />
                ) : (
                  <ShoppingCart className="w-4 h-4" />
                )}
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>
    </motion.div>
  );
}
