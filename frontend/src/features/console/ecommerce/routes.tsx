/**
 * 电商工作台路由配置
 */

import { RouteObject } from 'react-router-dom';
import EcommerceWorkbenchPage from '../EcommerceWorkbenchPage';

export const ecommerceRoutes: RouteObject[] = [
  {
    path: 'ecommerce',
    element: <EcommerceWorkbenchPage />,
  },
];
