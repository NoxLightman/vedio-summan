import { useEffect, useState } from 'react';
import { listCookies, deleteCookie, validateCookie, uploadCookie, type CookieInfo } from '../api/client';
import { Shield, CheckCircle, XCircle, Upload, Trash2, RefreshCw, Loader2 } from 'lucide-react';

const platformLabels: Record<string, string> = {
  youtube: 'YouTube',
  weibo: '微博',
};

const platformColors: Record<string, { bg: string; border: string; text: string }> = {
  youtube: { bg: 'bg-red-50', border: 'border-red-200', text: 'text-red-600' },
  weibo: { bg: 'bg-orange-50', border: 'border-orange-200', text: 'text-orange-600' },
};

export default function CookiePage() {
  const [cookies, setCookies] = useState<CookieInfo[]>([]);
  const [loading, setLoading] = useState(true);
  const [validatingPlatform, setValidatingPlatform] = useState<string | null>(null);
  const [validatingResult, setValidatingResult] = useState<Record<string, { valid: boolean; error?: string }>>({});
  const [uploadingPlatform, setUploadingPlatform] = useState<string | null>(null);
  const [cookieText, setCookieText] = useState<Record<string, string>>({});
  const [expandedCard, setExpandedCard] = useState<string | null>(null);

  const fetchCookies = async () => {
    try {
      const res = await listCookies();
      setCookies(res.data.cookies);
    } catch (err) {
      console.error('Failed to fetch cookies:', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchCookies();
  }, []);

  const handleValidate = async (platform: string) => {
    setValidatingPlatform(platform);
    try {
      const res = await validateCookie(platform);
      setValidatingResult((prev) => ({ ...prev, [platform]: res.data }));
    } catch (err: any) {
      setValidatingResult((prev) => ({
        ...prev,
        [platform]: { valid: false, error: err.response?.data?.error || err.message },
      }));
    } finally {
      setValidatingPlatform(null);
    }
  };

  const handleDelete = async (platform: string) => {
    if (!confirm(`确定要删除 ${platformLabels[platform]} 的 Cookie 吗？`)) return;
    try {
      await deleteCookie(platform);
      await fetchCookies();
    } catch (err) {
      alert('删除失败');
    }
  };

  const handleUpload = async (platform: string) => {
    const text = cookieText[platform]?.trim();
    if (!text) return;
    setUploadingPlatform(platform);
    try {
      await uploadCookie(platform, text);
      setCookieText((prev) => ({ ...prev, [platform]: '' }));
      setExpandedCard(null);
      await fetchCookies();
    } catch (err) {
      alert('上传失败');
    } finally {
      setUploadingPlatform(null);
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[400px]">
        <Loader2 className="w-8 h-8 animate-spin text-primary" />
      </div>
    );
  }

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      {/* Page Header */}
      <div className="mb-8">
        <div className="text-sm text-muted-foreground mb-1">设置</div>
        <h1 className="text-2xl font-bold text-foreground flex items-center gap-2">
          <Shield className="w-6 h-6 text-primary" />
          Cookie 管理
        </h1>
        <p className="text-muted-foreground text-sm mt-1">
          配置各平台的 Cookie 以便解析需要登录的链接
        </p>
      </div>

      {/* Cookie Cards */}
      <div className="space-y-4">
        {cookies.map((cookie) => {
          const colors = platformColors[cookie.platform];
          const isExpanded = expandedCard === cookie.platform;
          const isValidating = validatingPlatform === cookie.platform;
          const result = validatingResult[cookie.platform];
          const isUploading = uploadingPlatform === cookie.platform;

          return (
            <div
              key={cookie.platform}
              className={`card-premium border-2 ${isExpanded ? colors.border : 'border-border'} ${colors.bg} transition-all`}
            >
              <div className="p-6">
                <div className="flex items-start justify-between">
                  {/* Platform Info */}
                  <div className="flex items-center gap-3">
                    <div className={`w-10 h-10 rounded-lg ${colors.bg} border ${colors.border} flex items-center justify-center`}>
                      <span className={`text-lg font-bold ${colors.text}`}>
                        {cookie.platform[0].toUpperCase()}
                      </span>
                    </div>
                    <div>
                      <h3 className="font-semibold text-foreground">
                        {platformLabels[cookie.platform]}
                      </h3>
                      <p className="text-sm text-muted-foreground">
                        {cookie.exists ? cookie.file : '未配置'}
                      </p>
                    </div>
                  </div>

                  {/* Status Badge */}
                  <div className="flex items-center gap-2">
                    {cookie.exists ? (
                      <span className="flex items-center gap-1 text-sm text-green-600 bg-green-50 px-2 py-1 rounded-full">
                        <CheckCircle className="w-4 h-4" />
                        已配置
                      </span>
                    ) : (
                      <span className="flex items-center gap-1 text-sm text-gray-500 bg-gray-100 px-2 py-1 rounded-full">
                        <XCircle className="w-4 h-4" />
                        未配置
                      </span>
                    )}
                  </div>
                </div>

                {/* Cookie Details */}
                {cookie.exists && (
                  <div className="mt-3 text-xs text-muted-foreground flex gap-4">
                    {cookie.size && <span>大小: {(cookie.size / 1024).toFixed(1)} KB</span>}
                    {cookie.modified_at && (
                      <span>更新时间: {new Date(cookie.modified_at).toLocaleString('zh-CN')}</span>
                    )}
                  </div>
                )}

                {/* Validation Result */}
                {result && (
                  <div className={`mt-3 p-3 rounded-lg text-sm ${result.valid ? 'bg-green-50 text-green-700' : 'bg-red-50 text-red-700'}`}>
                    {result.valid ? '✓ Cookie 有效' : `✗ 验证失败: ${result.error || '未知错误'}`}
                  </div>
                )}

                {/* Actions */}
                <div className="mt-4 flex flex-wrap gap-2">
                  {cookie.exists && (
                    <>
                      <button
                        onClick={() => handleValidate(cookie.platform)}
                        disabled={isValidating}
                        className="btn-primary flex items-center gap-1.5 text-sm px-3 py-1.5"
                      >
                        {isValidating ? (
                          <Loader2 className="w-4 h-4 animate-spin" />
                        ) : (
                          <RefreshCw className="w-4 h-4" />
                        )}
                        验证
                      </button>
                      <button
                        onClick={() => setExpandedCard(isExpanded ? null : cookie.platform)}
                        className="flex items-center gap-1.5 text-sm px-3 py-1.5 rounded-lg border border-border bg-white hover:bg-gray-50 transition-colors"
                      >
                        <Upload className="w-4 h-4" />
                        更新
                      </button>
                      <button
                        onClick={() => handleDelete(cookie.platform)}
                        className="flex items-center gap-1.5 text-sm px-3 py-1.5 rounded-lg border border-red-200 text-red-600 hover:bg-red-50 transition-colors"
                      >
                        <Trash2 className="w-4 h-4" />
                        删除
                      </button>
                    </>
                  )}
                  {!cookie.exists && (
                    <button
                      onClick={() => setExpandedCard(isExpanded ? null : cookie.platform)}
                      className="btn-primary flex items-center gap-1.5 text-sm px-3 py-1.5"
                    >
                      <Upload className="w-4 h-4" />
                      上传 Cookie
                    </button>
                  )}
                </div>

                {/* Upload Form */}
                {isExpanded && (
                  <div className="mt-4 pt-4 border-t border-border">
                    <label className="block text-sm font-medium text-foreground mb-2">
                      粘贴 Cookie 文本
                    </label>
                    <p className="text-xs text-muted-foreground mb-2">
                      从 Cookie Editor 等扩展导出的 JSON 或 Netscape 格式文本
                    </p>
                    <textarea
                      value={cookieText[cookie.platform] || ''}
                      onChange={(e) =>
                        setCookieText((prev) => ({ ...prev, [cookie.platform]: e.target.value }))
                      }
                      placeholder="粘贴 Cookie 内容..."
                      className="input-premium w-full h-32 text-sm font-mono resize-none"
                    />
                    <div className="mt-3 flex gap-2">
                      <button
                        onClick={() => handleUpload(cookie.platform)}
                        disabled={isUploading || !cookieText[cookie.platform]?.trim()}
                        className="btn-primary flex items-center gap-1.5 text-sm px-4 py-2 disabled:opacity-50"
                      >
                        {isUploading && <Loader2 className="w-4 h-4 animate-spin" />}
                        保存
                      </button>
                      <button
                        onClick={() => setExpandedCard(null)}
                        className="text-sm px-4 py-2 rounded-lg border border-border hover:bg-gray-50 transition-colors"
                      >
                        取消
                      </button>
                    </div>
                  </div>
                )}
              </div>
            </div>
          );
        })}
      </div>

      {/* Help Text */}
      <div className="mt-8 p-4 bg-gray-50 rounded-lg border border-gray-200">
        <h4 className="font-medium text-sm text-foreground mb-2">如何获取 Cookie？</h4>
        <ol className="text-sm text-muted-foreground space-y-1 list-decimal list-inside">
          <li>安装浏览器扩展 <strong>Cookie Editor</strong> 或 <strong>EditThisCookie</strong></li>
          <li>登录 YouTube / 微博</li>
          <li>打开扩展，导出 Cookie（推荐 JSON 格式）</li>
          <li>复制内容粘贴到上方输入框</li>
        </ol>
      </div>
    </div>
  );
}