import { Link } from 'react-router-dom';
import { Zap, Download, Settings } from 'lucide-react';

export default function Header() {
  return (
    <header className="sticky top-0 z-50 glass border-b border-border/50">
      <div className="container mx-auto px-6">
        <div className="flex items-center justify-between h-16">
          {/* Logo */}
          <Link to="/" className="flex items-center gap-3 group">
            <div className="w-10 h-10 rounded-xl bg-gradient-red flex items-center justify-center shadow-lg shadow-red-500/30 group-hover:shadow-red-500/50 group-hover:scale-105 transition-all duration-300">
              <Download className="h-5 w-5 text-white" />
            </div>
            <div>
              <span className="font-display font-bold text-xl tracking-tight">VidFlow</span>
              <span className="hidden sm:block text-xs text-muted-foreground -mt-1">视频下载器</span>
            </div>
          </Link>

          {/* Nav */}
          <nav className="flex items-center gap-4">
            <Link
              to="/"
              className="px-4 py-2 text-sm font-medium text-muted-foreground hover:text-foreground transition-colors rounded-lg hover:bg-secondary"
            >
              我的下载
            </Link>
            <Link
              to="/cookies"
              className="px-4 py-2 text-sm font-medium text-muted-foreground hover:text-foreground transition-colors rounded-lg hover:bg-secondary flex items-center gap-1.5"
            >
              <Settings className="h-4 w-4" />
              Cookie 设置
            </Link>
            <div className="h-6 w-px bg-border" />
            <button className="btn-primary !px-5 !py-2.5 !text-sm !rounded-lg !shadow-md">
              <Zap className="h-4 w-4 inline mr-1.5" />
              高级版
            </button>
          </nav>
        </div>
      </div>
    </header>
  );
}
