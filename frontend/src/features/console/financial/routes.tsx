/**
 * 金融工作台路由配置
 */

import { RouteObject } from 'react-router-dom';
import FinancialWorkbenchPage from '../FinancialWorkbenchPage';

export const financialRoutes: RouteObject[] = [
  {
    path: 'financial',
    element: <FinancialWorkbenchPage />,
  },
];
