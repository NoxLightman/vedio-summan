import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Download, Loader2, Youtube, Globe, Link, Link2, Type, Image, Search, AlertCircle, Upload, CheckCircle } from 'lucide-react';
import { useAppStore } from '../../stores/appStore';
import { detectPlatform, getThumbnailProxyUrl } from '../../utils/formatters';

const QUALITY_OPTIONS = [
  { value: 'best', label: '最佳质量', desc: '1080p+ (如可用)' },
  { value: '1080p', label: '1080p', desc: '全高清' },
  { value: '720p', label: '720p', desc: '高清' },
  { value: '480p', label: '480p', desc: '标清' },
  { value: '360p', label: '360p', desc: '省流量' },
  { value: 'audio', label: '仅音频', desc: 'MP3 音频' },
];

interface VideoInfo {
  title: string;
  thumbnail: string;
  thumbnail_id: string;
  duration: number;
}

export default function UrlInput() {
  const [url, setUrl] = useState('');
  const [title, setTitle] = useState('');
  const [quality, setQuality] = useState('best');
  const [error, setError] = useState<string | null>(null);
  const [cookieHelp, setCookieHelp] = useState<{file: string; dir: string; instructions: string; platform?: string} | null>(null);
  const [uploadingCookie, setUploadingCookie] = useState(false);
  const [cookieUploadSuccess, setCookieUploadSuccess] = useState(false);
  const [videoInfo, setVideoInfo] = useState<VideoInfo | null>(null);
  const [fetchingInfo, setFetchingInfo] = useState(false);
  const [isParsed, setIsParsed] = useState(false);

  const { submitVideoUrl, isLoading } = useAppStore();
  const navigate = useNavigate();

  const validateUrl = (url: string): boolean => {
    try {
      new URL(url);
      return true;
    } catch {
      return false;
    }
  };

  const platform = url ? detectPlatform(url) : null;
  const isUrlValid = url.length > 0 && validateUrl(url);

  const handleParse = async () => {
    if (!isUrlValid) {
      setError('请输入有效的链接');
      return;
    }

    setFetchingInfo(true);
    setError(null);
    setCookieHelp(null);
    try {
      const res = await fetch(`/api/v1/videos/info?url=${encodeURIComponent(url)}`);
      const data = await res.json();

      if (res.status === 401 && data.error === 'cookie_required') {
        // Show cookie setup help
        const cookieFile = data.cookie_file || 'youtube_cookies.txt';
        const platformName = cookieFile.replace('_cookies.txt', '');
        setCookieHelp({
          file: cookieFile,
          dir: data.cookies_dir || '',
          instructions: data.instructions || '',
          platform: platformName,
        });
        setError(data.message || '需要设置 Cookie 才能解析此链接');
        return;
      }

      if (res.ok) {
        setVideoInfo(data);
        if (data.title) {
          setTitle(data.title);
        }
        setIsParsed(true);
      } else {
        setError(data.error || '解析失败，请检查链接是否有效');
      }
    } catch {
      setError('解析失败，请检查链接是否有效');
    } finally {
      setFetchingInfo(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    try {
      const { video_id, job_id } = await submitVideoUrl(url, title || undefined, quality);
      navigate(`/processing/${job_id}`, { state: { videoId: video_id } });
    } catch (err) {
      // Error handled by store
    }
  };

  const handleReset = () => {
    setUrl('');
    setTitle('');
    setQuality('best');
    setVideoInfo(null);
    setIsParsed(false);
    setError(null);
    setCookieHelp(null);
    setCookieUploadSuccess(false);
  };

  return (
    <div className="card-premium p-6 relative overflow-hidden">
      {/* Decorative corner */}
      <div className="absolute top-0 right-0 w-32 h-32 bg-gradient-dark opacity-5 rounded-full -translate-y-1/2 translate-x-1/2" />

      <div className="relative">
        <div className="flex items-center gap-3 mb-5">
          <div className="w-10 h-10 rounded-xl bg-gradient-dark flex items-center justify-center">
            <Link className="h-5 w-5 text-white" />
          </div>
          <div>
            <h2 className="font-display font-semibold text-lg">链接下载</h2>
            <p className="text-sm text-muted-foreground">粘贴视频链接</p>
          </div>
        </div>

        <div className="space-y-4">
          {/* URL Input */}
          <div>
            <label className="block text-sm font-medium mb-2">
              视频链接
            </label>
            <div className="relative">
              <input
                type="text"
                value={url}
                onChange={(e) => {
                  setUrl(e.target.value);
                  setIsParsed(false);
                  setVideoInfo(null);
                }}
                placeholder="https://www.youtube.com/watch?v=..."
                className="input-premium"
                disabled={isLoading}
              />
              <Link2 className="absolute left-4 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400 pointer-events-none z-10" />
            </div>

            {platform && platform !== 'Unknown' && (
              <div className="mt-2 flex items-center gap-2">
                <span className="inline-flex items-center gap-1.5 px-3 py-1 bg-secondary rounded-lg text-sm">
                  {platform === 'YouTube' ? (
                    <>
                      <Youtube className="h-3.5 w-3.5 text-red-600" />
                      <span>YouTube</span>
                    </>
                  ) : platform === 'Bilibili' ? (
                    <>
                      <span className="text-pink-500 font-medium">B站</span>
                      <span>Bilibili</span>
                    </>
                  ) : platform === 'Weibo' ? (
                    <>
                      <span className="text-red-500 font-bold">W</span>
                      <span>Weibo</span>
                    </>
                  ) : (
                    <>
                      <Globe className="h-3.5 w-3.5" />
                      <span>{platform}</span>
                    </>
                  )}
                </span>
                <span className="text-xs text-muted-foreground">已检测到平台</span>
              </div>
            )}
          </div>

          {/* Parse Button - shows when URL is valid but not parsed */}
          {!isParsed && (
            <button
              type="button"
              onClick={handleParse}
              disabled={!isUrlValid || fetchingInfo}
              className="btn-primary w-full flex items-center justify-center gap-2"
            >
              {fetchingInfo ? (
                <>
                  <Loader2 className="h-5 w-5 animate-spin" />
                  解析中...
                </>
              ) : (
                <>
                  <Search className="h-5 w-5" />
                  解析链接
                </>
              )}
            </button>
          )}

          {/* Video Preview - shows after parsing */}
          {isParsed && (
            <>
              {/* Thumbnail */}
              <div className="relative">
                {videoInfo?.thumbnail || videoInfo?.thumbnail_id ? (
                  <div className="relative rounded-xl overflow-hidden">
                    <img
                      src={videoInfo.thumbnail_id
                        ? `/api/v1/videos/thumbnail/${videoInfo.thumbnail_id}`
                        : getThumbnailProxyUrl(videoInfo.thumbnail)}
                      alt="Video thumbnail"
                      className="w-full h-48 object-cover"
                      onError={(e) => {
                        (e.target as HTMLImageElement).style.display = 'none';
                      }}
                    />
                    {videoInfo.duration > 0 && (
                      <div className="absolute bottom-2 right-2 px-2 py-1 bg-black/70 text-white text-xs rounded">
                        {Math.floor(videoInfo.duration / 60)}:{String(Math.floor(videoInfo.duration % 60)).padStart(2, '0')}
                      </div>
                    )}
                  </div>
                ) : (
                  <div className="flex items-center justify-center h-48 bg-secondary rounded-xl">
                    <Image className="h-12 w-12 text-muted-foreground" />
                  </div>
                )}
              </div>

              {/* Title */}
              <div>
                <label className="block text-sm font-medium mb-2">
                  标题
                </label>
                <div className="relative">
                  <input
                    type="text"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    placeholder="为下载取个名字"
                    className="input-premium"
                    disabled={isLoading}
                  />
                  <Type className="absolute left-4 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400 pointer-events-none z-10" />
                </div>
              </div>

              {/* Quality Options */}
              <div>
                <label className="block text-sm font-medium mb-2">
                  下载质量
                </label>
                <div className="grid grid-cols-3 gap-2">
                  {QUALITY_OPTIONS.map((option) => (
                    <button
                      key={option.value}
                      type="button"
                      onClick={() => setQuality(option.value)}
                      disabled={isLoading}
                      className={`px-3 py-2.5 rounded-xl text-sm font-medium transition-all flex flex-col items-center justify-center h-14 ${
                        quality === option.value
                          ? 'bg-gradient-red text-white shadow-lg shadow-red-500/30'
                          : 'bg-secondary hover:bg-secondary/80 text-foreground'
                      }`}
                    >
                      <span>{option.label}</span>
                      <span className={`text-xs mt-0.5 ${
                        quality === option.value ? 'text-white/70' : 'text-muted-foreground'
                      }`}>
                        {option.desc}
                      </span>
                    </button>
                  ))}
                </div>
              </div>

              {/* Action Buttons */}
              <div className="flex gap-3">
                <button
                  type="button"
                  onClick={handleReset}
                  disabled={isLoading}
                  className="flex-1 px-4 py-3 bg-secondary hover:bg-secondary/80 rounded-xl font-medium transition-all"
                >
                  取消
                </button>
                <button
                  type="submit"
                  onClick={handleSubmit}
                  disabled={isLoading || !isUrlValid}
                  className="btn-primary flex-1 flex items-center justify-center gap-2"
                >
                  {isLoading ? (
                    <>
                      <Loader2 className="h-5 w-5 animate-spin" />
                      处理中...
                    </>
                  ) : (
                    <>
                      <Download className="h-5 w-5" />
                      下载视频
                    </>
                  )}
                </button>
              </div>
            </>
          )}

          {error && (
            <p className="text-sm text-destructive flex items-center gap-1.5">
              <span className="w-1 h-1 bg-destructive rounded-full" />
              {error}
            </p>
          )}

          {/* Cookie Setup Help */}
          {cookieHelp && !cookieUploadSuccess && (
            <div className="mt-3 p-4 bg-amber-500/10 border border-amber-500/20 rounded-xl">
              <div className="flex items-start gap-3">
                <AlertCircle className="h-5 w-5 text-amber-500 mt-0.5 flex-shrink-0" />
                <div className="flex-1">
                  <p className="text-sm font-medium text-amber-500 mb-2">需要设置 Cookie 才能解析此链接</p>
                  <div className="text-xs text-muted-foreground space-y-2">
                    <p>使用浏览器扩展（如 EditThisCookie 或 Cookie Editor）导出 Cookie，支持文件上传或直接粘贴文本：</p>

                    {/* File Upload */}
                    <div className="flex items-center gap-2 mt-3">
                      <input
                        type="file"
                        accept=".txt,.json"
                        id="cookie-file"
                        className="hidden"
                        onChange={async (e) => {
                          const file = e.target.files?.[0];
                          if (!file) return;

                          const isYouTube = platform === 'YouTube' || url.includes('youtube.com') || url.includes('youtu.be');
                          const platformName = isYouTube ? 'youtube' : 'weibo';

                          setUploadingCookie(true);
                          try {
                            const formData = new FormData();
                            formData.append('platform', platformName);
                            formData.append('cookie', file);

                            const res = await fetch('/api/v1/videos/cookie', {
                              method: 'POST',
                              body: formData,
                            });

                            if (res.ok) {
                              setCookieUploadSuccess(true);
                              setCookieHelp(null);
                              handleParse();
                            } else {
                              const data = await res.json();
                              setError(data.error || 'Cookie 上传失败');
                            }
                          } catch {
                            setError('Cookie 上传失败');
                          } finally {
                            setUploadingCookie(false);
                          }
                        }}
                      />
                      <label
                        htmlFor="cookie-file"
                        className="flex items-center gap-2 px-4 py-2 bg-amber-500/20 hover:bg-amber-500/30 text-amber-500 rounded-lg cursor-pointer transition-colors"
                      >
                        {uploadingCookie ? (
                          <>
                            <Loader2 className="h-4 w-4 animate-spin" />
                            上传中...
                          </>
                        ) : (
                          <>
                            <Upload className="h-4 w-4" />
                            选择文件
                          </>
                        )}
                      </label>
                      <span className="text-xs text-muted-foreground">.txt 或 .json</span>
                    </div>

                    {/* Divider */}
                    <div className="flex items-center gap-3 mt-3">
                      <div className="flex-1 h-px bg-amber-500/20" />
                      <span className="text-xs text-amber-500/60">或</span>
                      <div className="flex-1 h-px bg-amber-500/20" />
                    </div>

                    {/* Text Paste */}
                    <div className="mt-2">
                      <textarea
                        id="cookie-text"
                        placeholder="在此粘贴 Cookie 文本（从 Cookie Editor 导出的 JSON 或 Netscape 格式）..."
                        className="w-full h-24 px-3 py-2 bg-background border border-amber-500/30 rounded-lg text-xs placeholder:text-muted-foreground focus:outline-none focus:border-amber-500/50 resize-none"
                        onBlur={(e) => {
                          const text = e.target.value.trim();
                          if (text.length > 10) {
                            const isYouTube = platform === 'YouTube' || url.includes('youtube.com') || url.includes('youtu.be');
                            const platformName = isYouTube ? 'youtube' : 'weibo';

                            setUploadingCookie(true);
                            fetch('/api/v1/videos/cookie', {
                              method: 'POST',
                              body: new URLSearchParams({
                                platform: platformName,
                                cookie_text: text,
                              }),
                            }).then((res) => {
                              if (res.ok) {
                                setCookieUploadSuccess(true);
                                setCookieHelp(null);
                                handleParse();
                              } else {
                                setError('Cookie 粘贴失败');
                              }
                              setUploadingCookie(false);
                            }).catch(() => {
                              setError('Cookie 粘贴失败');
                              setUploadingCookie(false);
                            });
                          }
                        }}
                      />
                      <p className="text-xs text-muted-foreground/70 mt-1">粘贴后点击其他区域触发上传</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          )}

          {/* Cookie Upload Success */}
          {cookieUploadSuccess && (
            <div className="mt-3 p-4 bg-green-500/10 border border-green-500/20 rounded-xl">
              <div className="flex items-center gap-2">
                <CheckCircle className="h-5 w-5 text-green-500" />
                <p className="text-sm font-medium text-green-500">Cookie 上传成功，可以重新解析了</p>
              </div>
            </div>
          )}
        </div>

        {/* Supported platforms hint */}
        <div className="mt-4 pt-4 border-t border-border">
          <p className="text-xs text-muted-foreground text-center">
            支持 YouTube、Bilibili、抖音等 1000+ 平台
          </p>
        </div>
      </div>
    </div>
  );
}
