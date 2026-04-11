import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useProducts, useDeleteProduct } from '../../hooks/useProducts';
import { useEcommerceStore } from '../../stores';
import type { Product, ProductStatus } from '../../types';
import {
  Search,
  Plus,
  Edit,
  Trash2,
  MoreHorizontal,
  Package,
  Star,
  TrendingUp,
  Filter,
  ChevronLeft,
  ChevronRight,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';

interface ProductListProps {
  onEdit: (product: Product) => void;
  onCreate: () => void;
}

const statusConfig: Record<ProductStatus, { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }> = {
  active: { label: '在售', variant: 'default' },
  inactive: { label: '下架', variant: 'secondary' },
  draft: { label: '草稿', variant: 'outline' },
  out_of_stock: { label: '缺货', variant: 'destructive' },
};

export function ProductList({ onEdit, onCreate }: ProductListProps) {
  const { isZh } = useLanguage();
  const { productFilters, setProductFilters } = useEcommerceStore();
  const [page, setPage] = useState(1);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [productToDelete, setProductToDelete] = useState<Product | null>(null);

  const { data, isLoading } = useProducts(productFilters, page, 10);
  const deleteProduct = useDeleteProduct();

  const handleSearch = (value: string) => {
    setProductFilters({ search: value });
    setPage(1);
  };

  const handleStatusFilter = (value: string) => {
    setProductFilters({ status: value as ProductStatus });
    setPage(1);
  };

  const handleDeleteClick = (product: Product) => {
    setProductToDelete(product);
    setDeleteDialogOpen(true);
  };

  const confirmDelete = () => {
    if (productToDelete) {
      deleteProduct.mutate(productToDelete.id);
      setDeleteDialogOpen(false);
      setProductToDelete(null);
    }
  };

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'CNY',
    }).format(price);
  };

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold text-white">
            {isZh ? '商品管理' : 'Products'}
          </h2>
          <p className="text-gray-400 text-sm mt-1">
            {isZh ? '管理您的商品库存和定价' : 'Manage your product inventory and pricing'}
          </p>
        </div>
        <Button
          onClick={onCreate}
          className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
        >
          <Plus className="w-4 h-4 mr-2" />
          {isZh ? '添加商品' : 'Add Product'}
        </Button>
      </div>

      {/* Filters */}
      <div className="flex items-center gap-4">
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
          <Input
            placeholder={isZh ? '搜索商品名称...' : 'Search products...'}
            value={productFilters.search || ''}
            onChange={(e) => handleSearch(e.target.value)}
            className="pl-10 bg-slate-800/50 border-white/10 text-white"
          />
        </div>
        <Select
          value={productFilters.status || 'all'}
          onValueChange={handleStatusFilter}
        >
          <SelectTrigger className="w-40 bg-slate-800/50 border-white/10 text-white">
            <Filter className="w-4 h-4 mr-2" />
            <SelectValue placeholder={isZh ? '状态筛选' : 'Filter by status'} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{isZh ? '全部状态' : 'All Statuses'}</SelectItem>
            <SelectItem value="active">{isZh ? '在售' : 'Active'}</SelectItem>
            <SelectItem value="inactive">{isZh ? '下架' : 'Inactive'}</SelectItem>
            <SelectItem value="draft">{isZh ? '草稿' : 'Draft'}</SelectItem>
            <SelectItem value="out_of_stock">{isZh ? '缺货' : 'Out of Stock'}</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-4 gap-4">
        <div className="bg-slate-800/50 rounded-lg p-4 border border-white/5">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-lg bg-blue-500/20 flex items-center justify-center">
              <Package className="w-5 h-5 text-blue-400" />
            </div>
            <div>
              <p className="text-gray-400 text-sm">{isZh ? '总商品数' : 'Total Products'}</p>
              <p className="text-2xl font-bold text-white">{data?.pagination.total || 0}</p>
            </div>
          </div>
        </div>
        <div className="bg-slate-800/50 rounded-lg p-4 border border-white/5">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-lg bg-green-500/20 flex items-center justify-center">
              <TrendingUp className="w-5 h-5 text-green-400" />
            </div>
            <div>
              <p className="text-gray-400 text-sm">{isZh ? '在售商品' : 'Active'}</p>
              <p className="text-2xl font-bold text-white">
                {data?.products.filter((p) => p.status === 'active').length || 0}
              </p>
            </div>
          </div>
        </div>
        <div className="bg-slate-800/50 rounded-lg p-4 border border-white/5">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-lg bg-yellow-500/20 flex items-center justify-center">
              <Star className="w-5 h-5 text-yellow-400" />
            </div>
            <div>
              <p className="text-gray-400 text-sm">{isZh ? '平均评分' : 'Avg Rating'}</p>
              <p className="text-2xl font-bold text-white">
                {data?.products.length
                  ? (data.products.reduce((sum, p) => sum + p.rating, 0) / data.products.length).toFixed(1)
                  : '0.0'}
              </p>
            </div>
          </div>
        </div>
        <div className="bg-slate-800/50 rounded-lg p-4 border border-white/5">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-lg bg-purple-500/20 flex items-center justify-center">
              <Package className="w-5 h-5 text-purple-400" />
            </div>
            <div>
              <p className="text-gray-400 text-sm">{isZh ? '总销量' : 'Total Sales'}</p>
              <p className="text-2xl font-bold text-white">
                {data?.products.reduce((sum, p) => sum + p.sales, 0) || 0}
              </p>
            </div>
          </div>
        </div>
      </div>

      {/* Products Table */}
      <div className="bg-slate-800/50 rounded-lg border border-white/5 overflow-hidden">
        <Table>
          <TableHeader>
            <TableRow className="border-white/5 hover:bg-transparent">
              <TableHead className="text-gray-400">{isZh ? '商品信息' : 'Product'}</TableHead>
              <TableHead className="text-gray-400">{isZh ? '价格' : 'Price'}</TableHead>
              <TableHead className="text-gray-400">{isZh ? '库存' : 'Stock'}</TableHead>
              <TableHead className="text-gray-400">{isZh ? '销量' : 'Sales'}</TableHead>
              <TableHead className="text-gray-400">{isZh ? '状态' : 'Status'}</TableHead>
              <TableHead className="text-gray-400 text-right">{isZh ? '操作' : 'Actions'}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              Array.from({ length: 5 }).map((_, i) => (
                <TableRow key={i} className="border-white/5">
                  <TableCell><Skeleton className="h-12 w-full" /></TableCell>
                  <TableCell><Skeleton className="h-4 w-20" /></TableCell>
                  <TableCell><Skeleton className="h-4 w-16" /></TableCell>
                  <TableCell><Skeleton className="h-4 w-16" /></TableCell>
                  <TableCell><Skeleton className="h-6 w-20" /></TableCell>
                  <TableCell><Skeleton className="h-8 w-8 ml-auto" /></TableCell>
                </TableRow>
              ))
            ) : data?.products.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} className="text-center py-12 text-gray-400">
                  {isZh ? '暂无商品' : 'No products found'}
                </TableCell>
              </TableRow>
            ) : (
              data?.products.map((product) => (
                <TableRow key={product.id} className="border-white/5 hover:bg-white/5">
                  <TableCell>
                    <div className="flex items-center gap-3">
                      <img
                        src={product.images[0]}
                        alt={product.name}
                        className="w-12 h-12 rounded-lg object-cover bg-slate-700"
                      />
                      <div>
                        <p className="font-medium text-white">{product.name}</p>
                        <p className="text-sm text-gray-400">{product.sku}</p>
                      </div>
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="space-y-1">
                      <p className="font-medium text-white">{formatPrice(product.price)}</p>
                      {product.originalPrice && (
                        <p className="text-sm text-gray-500 line-through">
                          {formatPrice(product.originalPrice)}
                        </p>
                      )}
                    </div>
                  </TableCell>
                  <TableCell>
                    <p className={`font-medium ${product.stock < 10 ? 'text-red-400' : 'text-white'}`}>
                      {product.stock}
                    </p>
                  </TableCell>
                  <TableCell>
                    <p className="text-white">{product.sales}</p>
                  </TableCell>
                  <TableCell>
                    <Badge variant={statusConfig[product.status].variant}>
                      {statusConfig[product.status].label}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-right">
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon" className="text-gray-400 hover:text-white">
                          <MoreHorizontal className="w-4 h-4" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" className="bg-slate-800 border-white/10">
                        <DropdownMenuItem
                          onClick={() => onEdit(product)}
                          className="text-white hover:bg-white/10 cursor-pointer"
                        >
                          <Edit className="w-4 h-4 mr-2" />
                          {isZh ? '编辑' : 'Edit'}
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          onClick={() => handleDeleteClick(product)}
                          className="text-red-400 hover:bg-red-500/10 cursor-pointer"
                        >
                          <Trash2 className="w-4 h-4 mr-2" />
                          {isZh ? '删除' : 'Delete'}
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>

        {/* Pagination */}
        {data && data.pagination.totalPages > 1 && (
          <div className="flex items-center justify-between px-4 py-4 border-t border-white/5">
            <p className="text-sm text-gray-400">
              {isZh
                ? `显示 ${(page - 1) * 10 + 1} - ${Math.min(page * 10, data.pagination.total)} 条，共 ${data.pagination.total} 条`
                : `Showing ${(page - 1) * 10 + 1} - ${Math.min(page * 10, data.pagination.total)} of ${data.pagination.total}`}
            </p>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                disabled={page === 1}
                className="border-white/10 text-white hover:bg-white/10"
              >
                <ChevronLeft className="w-4 h-4" />
              </Button>
              <span className="text-sm text-gray-400">
                {page} / {data.pagination.totalPages}
              </span>
              <Button
                variant="outline"
                size="sm"
                onClick={() => setPage((p) => Math.min(data.pagination.totalPages, p + 1))}
                disabled={page === data.pagination.totalPages}
                className="border-white/10 text-white hover:bg-white/10"
              >
                <ChevronRight className="w-4 h-4" />
              </Button>
            </div>
          </div>
        )}
      </div>

      {/* Delete Confirmation Dialog */}
      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent className="bg-slate-800 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">
              {isZh ? '确认删除' : 'Confirm Delete'}
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh
                ? `确定要删除商品 "${productToDelete?.name}" 吗？此操作无法撤销。`
                : `Are you sure you want to delete "${productToDelete?.name}"? This action cannot be undone.`}
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2 mt-4">
            <Button
              variant="outline"
              onClick={() => setDeleteDialogOpen(false)}
              className="border-white/10 text-white hover:bg-white/10"
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              onClick={confirmDelete}
              className="bg-red-500 hover:bg-red-600"
            >
              {isZh ? '删除' : 'Delete'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
