import { Link, useLocation } from 'react-router-dom';
import { Button } from './ui/button';
import { Shield, User, Home } from 'lucide-react';
import { useLanguage } from '../context/LanguageContext';

export function LoginNavigation() {
  const { isZh } = useLanguage();
  const location = useLocation();

  const isAdminLogin = location.pathname === '/auth/admin';
  const isUserLogin = location.pathname === '/auth/login';

  return (
    <div className="flex items-center gap-4">
      {/* 用户登录按钮 */}
      <Link to="/auth/login">
        <Button
          variant={isUserLogin ? 'default' : 'outline'}
          className={`flex items-center space-x-2 ${
            isUserLogin 
              ? 'bg-blue-600 text-white hover:bg-blue-700' 
              : 'hover:bg-blue-50 hover:text-blue-600'
          }`}
        >
          <User className="w-4 h-4" />
          <span>{isZh ? '用户登录' : 'User Login'}</span>
        </Button>
      </Link>

      {/* 管理员登录按钮 */}
      <Link to="/auth/admin">
        <Button
          variant={isAdminLogin ? 'default' : 'outline'}
          className={`flex items-center space-x-2 ${
            isAdminLogin 
              ? 'bg-purple-600 text-white hover:bg-purple-700' 
              : 'hover:bg-purple-50 hover:text-purple-600'
          }`}
        >
          <Shield className="w-4 h-4" />
          <span>{isZh ? '管理员登录' : 'Admin Login'}</span>
        </Button>
      </Link>

      {/* 返回首页按钮 */}
      <Link to="/">
        <Button variant="ghost" className="flex items-center space-x-2 text-gray-600 hover:text-gray-900">
          <Home className="w-4 h-4" />
          <span>{isZh ? '返回首页' : 'Back Home'}</span>
        </Button>
      </Link>
    </div>
  );
}
