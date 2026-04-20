import { useEffect, useState, useRef } from 'react';
import { useParams, useLocation, Link } from 'react-router-dom';
import { ArrowLeft, Download, CheckCircle, Loader2 } from 'lucide-react';
import { jobsApi } from '../api/jobs';

export default function ProcessingPage() {
  const { jobId } = useParams<{ jobId: string }>();
  const location = useLocation();
  const videoId = (location.state as { videoId?: string })?.videoId;
  const [status, setStatus] = useState<string>('queued');
  const [progress, setProgress] = useState(0);
  const [currentStep, setCurrentStep] = useState('');
  const [error, setError] = useState<string | null>(null);
  const downloadedRef = useRef(false);

  useEffect(() => {
    if (!jobId) return;

    const pollStatus = async () => {
      try {
        const job = await jobsApi.getJobStatus(jobId);
        setStatus(job.status);
        setProgress(job.progress);
        setCurrentStep(job.current_step || '');
        setError(job.error_message || null);

        // Auto-download when completed (only once)
        if (job.status === 'completed' && videoId && !downloadedRef.current) {
          downloadedRef.current = true;
          window.location.href = `/api/v1/videos/${videoId}/download`;
        }
      } catch (err) {
        console.error('Failed to fetch job status:', err);
      }
    };

    pollStatus();
    const interval = setInterval(pollStatus, 2000);
    return () => clearInterval(interval);
  }, [jobId, videoId]);

  if (!jobId) {
    return (
      <div className="min-h-[60vh] flex items-center justify-center">
        <div className="text-center">
          <div className="w-16 h-16 rounded-full bg-red-100 flex items-center justify-center mx-auto mb-4">
            <span className="text-2xl">😕</span>
          </div>
          <h2 className="text-xl font-display font-bold mb-2">无效的任务 ID</h2>
          <p className="text-muted-foreground mb-4">无法找到下载任务</p>
          <Link to="/" className="btn-primary inline-flex items-center gap-2">
            <ArrowLeft className="h-4 w-4" />
            返回首页
          </Link>
        </div>
      </div>
    );
  }

  if (status === 'completed') {
    return (
      <div className="min-h-[60vh] flex items-center justify-center">
        <div className="text-center max-w-md">
          <div className="w-20 h-20 rounded-full bg-green-100 flex items-center justify-center mx-auto mb-6 animate-float">
            <CheckCircle className="h-10 w-10 text-green-500" />
          </div>
          <h2 className="text-2xl font-display font-bold mb-2">下载完成！</h2>
          <p className="text-muted-foreground mb-6">
            视频正在下载到您的设备...
          </p>
          <div className="flex flex-col sm:flex-row items-center justify-center gap-3">
            <Link to="/" className="btn-primary inline-flex items-center gap-2">
              <Download className="h-4 w-4" />
              开始新下载
            </Link>
          </div>
        </div>
      </div>
    );
  }

  if (status === 'failed') {
    return (
      <div className="min-h-[60vh] flex items-center justify-center">
        <div className="text-center max-w-md">
          <div className="w-20 h-20 rounded-full bg-red-100 flex items-center justify-center mx-auto mb-6">
            <span className="text-4xl">😔</span>
          </div>
          <h2 className="text-2xl font-display font-bold mb-2">下载失败</h2>
          <p className="text-muted-foreground mb-2">
            下载过程中出现了问题
          </p>
          {error && (
            <p className="text-sm text-red-500 bg-red-50 px-4 py-2 rounded-lg mb-6">
              {error}
            </p>
          )}
          <div className="flex items-center justify-center gap-3">
            <Link to="/" className="btn-primary inline-flex items-center gap-2">
              <ArrowLeft className="h-4 w-4" />
              重试
            </Link>
          </div>
        </div>
      </div>
    );
  }

  // Processing state
  return (
    <div className="min-h-[60vh] flex items-center justify-center">
      <div className="text-center max-w-lg w-full px-6">
        {/* Animated icon */}
        <div className="relative w-24 h-24 mx-auto mb-8">
          <div className="absolute inset-0 bg-gradient-red rounded-2xl rotate-6 opacity-20 animate-pulse" />
          <div className="absolute inset-0 bg-gradient-red rounded-2xl -rotate-3 opacity-30 animate-pulse" style={{ animationDelay: '0.5s' }} />
          <div className="relative w-full h-full bg-gradient-red rounded-2xl flex items-center justify-center shadow-xl shadow-red-500/30">
            {status === 'processing' ? (
              <Loader2 className="h-10 w-10 text-white animate-spin" />
            ) : (
              <Download className="h-10 w-10 text-white" />
            )}
          </div>
        </div>

        <h2 className="text-2xl font-display font-bold mb-2">
          {currentStep === 'downloading' ? '正在下载视频...' : '处理中...'}
        </h2>
        <p className="text-muted-foreground mb-8">
          {currentStep === 'downloading'
            ? '正在获取您的视频，请稍候'
            : '准备下载中...'}
        </p>

        {/* Progress bar */}
        <div className="space-y-3">
          <div className="h-2 bg-secondary rounded-full overflow-hidden">
            <div
              className="h-full bg-gradient-red rounded-full transition-all duration-500 ease-out"
              style={{ width: `${progress}%` }}
            />
          </div>
          <div className="flex justify-between text-sm text-muted-foreground">
            <span className="capitalize">{currentStep === 'downloading' ? '下载中' : currentStep}</span>
            <span>{progress}%</span>
          </div>
        </div>

        {/* Help text */}
        <p className="text-xs text-muted-foreground mt-8">
          根据视频大小和网络连接，这可能需要一些时间
        </p>
      </div>
    </div>
  );
}
