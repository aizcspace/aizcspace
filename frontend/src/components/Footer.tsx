import { Link } from 'react-router-dom';
import { 
  Github, 
  Twitter, 
  Linkedin, 
  Mail, 
  ArrowRight,
  Heart
} from 'lucide-react';
import { useLanguage } from '../context/LanguageContext';

export function Footer() {
  const currentYear = new Date().getFullYear();
  const { isZh } = useLanguage();

  const footerLinks = {
    product: [
      { name: isZh ? 'AI工作台' : 'AI Workspace', nameEn: 'AI Workspace', href: '/ai-workspace' },
      { name: isZh ? '项目生态' : 'Project Ecosystem', nameEn: 'Project Ecosystem', href: '/projects' },
      { name: isZh ? '投资中心' : 'Investment Center', nameEn: 'Investment Center', href: '/investment' },
      { name: isZh ? '人才市场' : 'Talent Market', nameEn: 'Talent Market', href: '/talent' },
    ],
    company: [
      { name: isZh ? '关于我们' : 'About Us', nameEn: 'About Us', href: '/about' },
      { name: isZh ? '新闻动态' : 'News', nameEn: 'News', href: '/news' },
      { name: isZh ? '加入我们' : 'Careers', nameEn: 'Careers', href: '/careers' },
      { name: isZh ? '联系我们' : 'Contact Us', nameEn: 'Contact Us', href: '/contact' },
    ],
    resources: [
      { name: isZh ? '帮助中心' : 'Help Center', nameEn: 'Help Center', href: '/help' },
      { name: isZh ? 'API文档' : 'API Documentation', nameEn: 'API Documentation', href: '/docs' },
      { name: isZh ? '开发者指南' : 'Developer Guide', nameEn: 'Developer Guide', href: '/developers' },
      { name: isZh ? '社区论坛' : 'Community Forum', nameEn: 'Community Forum', href: '/community' },
    ],
    legal: [
      { name: isZh ? '隐私政策' : 'Privacy Policy', nameEn: 'Privacy Policy', href: '/privacy' },
      { name: isZh ? '服务条款' : 'Terms of Service', nameEn: 'Terms of Service', href: '/terms' },
      { name: isZh ? 'Cookie政策' : 'Cookie Policy', nameEn: 'Cookie Policy', href: '/cookies' },
      { name: isZh ? '免责声明' : 'Disclaimer', nameEn: 'Disclaimer', href: '/disclaimer' },
    ],
  };

  const socialLinks = [
    { name: 'GitHub', href: '#', icon: Github },
    { name: 'Twitter', href: '#', icon: Twitter },
    { name: 'LinkedIn', href: '#', icon: Linkedin },
    { name: 'Email', href: 'mailto:contact@aizckj.com', icon: Mail },
  ];

  return (
    <footer className="bg-gray-900 text-white">
      {/* Main Footer Content */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-6 gap-8">
          {/* Brand Section */}
          <div className="lg:col-span-2">
            <div className="flex items-center mb-6">
              <div className="w-8 h-8 bg-gradient-to-r from-blue-600 to-purple-600 rounded-lg flex items-center justify-center mr-3">
                <span className="text-white font-bold text-sm">AI</span>
              </div>
              <span className="text-2xl font-bold">{isZh ? 'AI智创空间' : 'AI Innovation Hub'}</span>
            </div>
            <p className="text-gray-300 mb-6 max-w-md">
              {isZh 
                ? '发现、参与、投资最具潜力的AI和区块链项目，构建下一代智能创新生态。从DEMO到生产级的AI自动化桥梁。'
                : 'Discover, participate, and invest in the most promising AI and blockchain projects, building the next generation of intelligent innovation ecosystem. AI automation bridge from DEMO to production level.'
              }
            </p>
            
            {/* Contact Info */}
            <div className="space-y-3">
              <div className="flex items-center text-gray-300">
                <Mail className="w-4 h-4 mr-3" />
                <span>admin@aizcspace.com</span>
              </div>
            </div>
          </div>

          {/* Product Links */}
          <div>
            <h3 className="text-lg font-semibold mb-6">{isZh ? '产品服务' : 'Products & Services'}</h3>
            <ul className="space-y-3">
              {footerLinks.product.map((link) => (
                <li key={link.name}>
                  <Link 
                    to={link.href}
                    className="text-gray-300 hover:text-white transition-colors duration-200 flex items-center group"
                  >
                    <ArrowRight className="w-3 h-3 mr-2 opacity-0 group-hover:opacity-100 transition-opacity duration-200" />
                    {link.name}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          {/* Company Links */}
          <div>
            <h3 className="text-lg font-semibold mb-6">{isZh ? '公司信息' : 'Company'}</h3>
            <ul className="space-y-3">
              {footerLinks.company.map((link) => (
                <li key={link.name}>
                  <Link 
                    to={link.href}
                    className="text-gray-300 hover:text-white transition-colors duration-200 flex items-center group"
                  >
                    <ArrowRight className="w-3 h-3 mr-2 opacity-0 group-hover:opacity-100 transition-opacity duration-200" />
                    {link.name}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          {/* Resources Links */}
          <div>
            <h3 className="text-lg font-semibold mb-6">{isZh ? '资源中心' : 'Resources'}</h3>
            <ul className="space-y-3">
              {footerLinks.resources.map((link) => (
                <li key={link.name}>
                  <Link 
                    to={link.href}
                    className="text-gray-300 hover:text-white transition-colors duration-200 flex items-center group"
                  >
                    <ArrowRight className="w-3 h-3 mr-2 opacity-0 group-hover:opacity-100 transition-opacity duration-200" />
                    {link.name}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          {/* Legal Links */}
          <div>
            <h3 className="text-lg font-semibold mb-6">{isZh ? '法律条款' : 'Legal'}</h3>
            <ul className="space-y-3">
              {footerLinks.legal.map((link) => (
                <li key={link.name}>
                  <Link 
                    to={link.href}
                    className="text-gray-300 hover:text-white transition-colors duration-200 flex items-center group"
                  >
                    <ArrowRight className="w-3 h-3 mr-2 opacity-0 group-hover:opacity-100 transition-opacity duration-200" />
                    {link.name}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        </div>

        {/* Newsletter Section */}
        <div className="mt-16 pt-8 border-t border-gray-800">
          <div className="max-w-2xl mx-auto text-center">
            <h3 className="text-2xl font-bold mb-4">{isZh ? '订阅我们的更新' : 'Subscribe to Our Updates'}</h3>
            <p className="text-gray-300 mb-8">
              {isZh ? '获取最新的AI创新动态、项目资讯和投资机会' : 'Get the latest AI innovation updates, project news, and investment opportunities'}
            </p>
            <div className="flex flex-col sm:flex-row gap-4 max-w-md mx-auto">
              <input
                type="email"
                placeholder={isZh ? '输入您的邮箱地址' : 'Enter your email address'}
                className="flex-1 px-4 py-3 rounded-lg bg-gray-800 border border-gray-700 text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              />
              <button className="px-6 py-3 bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-700 hover:to-purple-700 text-white font-medium rounded-lg transition-all duration-200 flex items-center justify-center">
                {isZh ? '订阅' : 'Subscribe'}
                <ArrowRight className="w-4 h-4 ml-2" />
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Bottom Footer */}
      <div className="border-t border-gray-800">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
          <div className="flex flex-col md:flex-row justify-between items-center">
            <div className="text-gray-400 text-sm mb-4 md:mb-0">
              © {currentYear} {isZh ? 'AI智创空间' : 'AI Innovation Hub'}. {isZh ? '保留所有权利' : 'All rights reserved'}.
            </div>
            
            {/* Social Links */}
            <div className="flex items-center space-x-6 mb-4 md:mb-0">
              {socialLinks.map((social) => {
                const Icon = social.icon;
                return (
                  <Link
                    key={social.name}
                    to={social.href}
                    className="text-gray-400 hover:text-white transition-colors duration-200"
                    aria-label={social.name}
                  >
                    <Icon className="w-5 h-5" />
                  </Link>
                );
              })}
            </div>

            {/* Made with Love */}
            <div className="flex items-center text-gray-400 text-sm">
              <span>{isZh ? '由' : 'Made with'}</span>
              <Heart className="w-4 h-4 mx-1 text-red-500" />
              <span>{isZh ? 'AI智创空间团队制作' : 'by AI Innovation Hub Team'}</span>
            </div>
          </div>
        </div>
      </div>
    </footer>
  );
}