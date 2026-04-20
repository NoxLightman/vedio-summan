import { useEffect } from 'react';
import { Clock, CheckCircle, AlertCircle, Download, Globe, Upload, Star, Zap, Shield, ChevronRight } from 'lucide-react';
import { useAppStore } from '../stores/appStore';
import { formatDate } from '../utils/formatters';
import VideoUploader from '../components/video/VideoUploader';
import UrlInput from '../components/video/UrlInput';

export default function HomePage() {
  const { videos, fetchVideos } = useAppStore();

  useEffect(() => {
    fetchVideos();
  }, []);

  const processingVideos = videos.filter((v) => v.status === 'processing');
  const completedVideos = videos.filter((v) => v.status === 'completed');
  const failedVideos = videos.filter((v) => v.status === 'failed');

  return (
    <div className="min-h-screen">
      {/* Hero Section */}
      <section className="relative overflow-hidden">
        {/* Background decoration */}
        <div className="absolute inset-0 -z-10">
          <div className="absolute top-0 right-0 w-[600px] h-[600px] bg-gradient-red opacity-5 rounded-full blur-3xl -translate-y-1/2 translate-x-1/3" />
          <div className="absolute bottom-0 left-0 w-[400px] h-[400px] bg-gradient-red opacity-5 rounded-full blur-3xl translate-y-1/2 -translate-x-1/3" />
        </div>

        <div className="container mx-auto px-6 pt-12 pb-16">
          <div className="max-w-3xl mx-auto text-center">
            {/* Badge */}
            <div className="inline-flex items-center gap-2 px-4 py-2 bg-red-50 border border-red-100 rounded-full text-sm text-red-600 font-medium mb-6 animate-fade-in">
              <Star className="h-4 w-4" />
              <span>全球 10,000+ 用户信赖</span>
            </div>

            {/* Main heading */}
            <h1 className="text-5xl sm:text-6xl lg:text-7xl font-display font-bold mb-6 leading-tight">
              <span className="text-gradient">专业视频下载</span>
              <br />
              <span className="text-foreground">一键搞定</span>
            </h1>

            <p className="text-xl text-muted-foreground mb-8 max-w-xl mx-auto leading-relaxed">
              支持 YouTube、Bilibili 等 1000+ 平台。
              极速下载，隐私保护，操作简便。
            </p>

            {/* CTA buttons */}
            <div className="flex flex-col sm:flex-row items-center justify-center gap-4">
              <button className="btn-primary flex items-center gap-2 text-lg">
                <Download className="h-5 w-5" />
                免费开始下载
              </button>
              <button className="flex items-center gap-2 px-6 py-3 text-foreground font-medium hover:text-primary transition-colors group">
                查看演示
                <ChevronRight className="h-4 w-4 group-hover:translate-x-1 transition-transform" />
              </button>
            </div>
          </div>
        </div>
      </section>

      {/* Features */}
      <section className="py-12 bg-secondary/50">
        <div className="container mx-auto px-6">
          <div className="grid md:grid-cols-3 gap-6 max-w-4xl mx-auto">
            {[
              { icon: Zap, title: '极速下载', desc: '优化服务器架构，秒级响应' },
              { icon: Shield, title: '100% 隐私', desc: '无日志、无追踪，您的下载完全私密' },
              { icon: Globe, title: '全平台支持', desc: 'YouTube、Bilibili、抖音等1000+平台' },
            ].map((feature, i) => (
              <div key={i} className="flex items-start gap-4 p-6 bg-white rounded-2xl border border-border/50">
                <div className="w-12 h-12 rounded-xl bg-gradient-red flex items-center justify-center flex-shrink-0">
                  <feature.icon className="h-6 w-6 text-white" />
                </div>
                <div>
                  <h3 className="font-display font-semibold text-lg mb-1">{feature.title}</h3>
                  <p className="text-sm text-muted-foreground">{feature.desc}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Upload Section */}
      <section className="py-16">
        <div className="container mx-auto px-6">
          <div className="max-w-4xl mx-auto">
            <div className="text-center mb-10">
              <h2 className="text-3xl font-display font-bold mb-3">添加您的第一个视频</h2>
              <p className="text-muted-foreground">粘贴链接或上传文件即可开始</p>
            </div>

            <div className="grid md:grid-cols-2 gap-6">
              <VideoUploader />
              <UrlInput />
            </div>
          </div>
        </div>
      </section>

      {/* Recent Downloads */}
      {videos.length > 0 && (
        <section className="py-12 bg-secondary/30">
          <div className="container mx-auto px-6">
            <div className="max-w-4xl mx-auto">
              <div className="flex items-center justify-between mb-8">
                <div>
                  <h2 className="text-2xl font-display font-bold">最近下载</h2>
                  <p className="text-muted-foreground text-sm mt-1">共 {videos.length} 个视频</p>
                </div>
              </div>

              {/* Stats */}
              <div className="grid grid-cols-3 gap-4 mb-8">
                <div className="card-premium p-5 text-center">
                  <div className="text-3xl font-display font-bold text-red-500">{processingVideos.length}</div>
                  <div className="text-sm text-muted-foreground mt-1">处理中</div>
                </div>
                <div className="card-premium p-5 text-center">
                  <div className="text-3xl font-display font-bold text-green-500">{completedVideos.length}</div>
                  <div className="text-sm text-muted-foreground mt-1">已完成</div>
                </div>
                <div className="card-premium p-5 text-center">
                  <div className="text-3xl font-display font-bold text-gray-400">{failedVideos.length}</div>
                  <div className="text-sm text-muted-foreground mt-1">失败</div>
                </div>
              </div>

              {/* Video List */}
              <div className="space-y-3">
                {videos.slice(0, 10).map((video, index) => (
                  <div
                    key={video.id}
                    className="card-premium p-4 cursor-pointer group"
                    style={{ animationDelay: `${index * 50}ms` }}
                  >
                    <div className="flex items-center gap-4">
                      {/* Status icon */}
                      <div className="relative">
                        <div className="w-12 h-12 rounded-xl bg-secondary flex items-center justify-center">
                          {video.status === 'completed' ? (
                            <CheckCircle className="h-6 w-6 text-green-500" />
                          ) : video.status === 'failed' ? (
                            <AlertCircle className="h-6 w-6 text-gray-400" />
                          ) : (
                            <Clock className="h-6 w-6 text-red-500 animate-pulse" />
                          )}
                        </div>
                        {video.status === 'processing' && (
                          <span className="absolute -top-1 -right-1 w-3 h-3 bg-red-500 rounded-full border-2 border-white animate-ping" />
                        )}
                      </div>

                      {/* Info */}
                      <div className="flex-1 min-w-0">
                        <h3 className="font-medium truncate pr-4">{video.title}</h3>
                        <p className="text-sm text-muted-foreground mt-0.5">
                          {video.source_type === 'url' ? (
                            <span className="inline-flex items-center gap-1">
                              <Globe className="h-3 w-3" />
                              在线视频
                            </span>
                          ) : (
                            <span className="inline-flex items-center gap-1">
                              <Upload className="h-3 w-3" />
                              本地上传
                            </span>
                          )}
                          <span className="mx-2">•</span>
                          {formatDate(video.created_at)}
                        </p>
                      </div>

                      {/* Action */}
                      {video.status === 'completed' && (
                        <div className="flex items-center gap-2">
                          <span className="px-3 py-1.5 bg-green-50 text-green-600 text-sm font-medium rounded-lg">
                            就绪
                          </span>
                          <a
                            href={`/api/v1/videos/${video.id}/download`}
                            download
                            onClick={(e) => e.stopPropagation()}
                            className="p-2 bg-red-500 hover:bg-red-600 text-white rounded-lg transition-colors"
                            title="下载视频"
                          >
                            <Download className="h-4 w-4" />
                          </a>
                        </div>
                      )}
                      {video.status === 'processing' && (
                        <span className="px-3 py-1.5 bg-red-50 text-red-600 text-sm font-medium rounded-lg animate-pulse-slow">
                          下载中...
                        </span>
                      )}
                      {video.status === 'failed' && (
                        <span className="px-3 py-1.5 bg-gray-100 text-gray-500 text-sm font-medium rounded-lg">
                          失败
                        </span>
                      )}
                    </div>

                    {/* Progress bar for processing */}
                    {video.status === 'processing' && (
                      <div className="mt-4">
                        <div className="h-1.5 bg-secondary rounded-full overflow-hidden">
                          <div className="h-full bg-gradient-red rounded-full animate-shimmer" style={{ width: '60%' }} />
                        </div>
                      </div>
                    )}
                  </div>
                ))}
              </div>
            </div>
          </div>
        </section>
      )}

      {/* Footer CTA */}
      <section className="py-20 bg-gradient-dark text-white">
        <div className="container mx-auto px-6 text-center">
          <h2 className="text-3xl sm:text-4xl font-display font-bold mb-4">准备开始了吗？</h2>
          <p className="text-white/70 mb-8 max-w-md mx-auto">
            加入数千信赖 VidFlow 的用户，开始您的视频下载之旅
          </p>
          <button className="px-8 py-4 bg-white text-foreground font-semibold rounded-xl shadow-lg hover:shadow-xl transition-all hover:-translate-y-0.5">
            立即免费开始
          </button>
        </div>
      </section>
    </div>
  );
}
