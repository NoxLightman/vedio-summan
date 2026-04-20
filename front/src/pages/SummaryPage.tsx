import { useParams, Link } from 'react-router-dom';
import { ArrowLeft, Download, CheckCircle, FileVideo } from 'lucide-react';

export default function SummaryPage() {
  const { videoId } = useParams<{ videoId: string }>();

  if (!videoId) {
    return (
      <div className="min-h-[60vh] flex items-center justify-center">
        <div className="text-center">
          <div className="w-16 h-16 rounded-full bg-red-100 flex items-center justify-center mx-auto mb-4">
            <span className="text-2xl">😕</span>
          </div>
          <h2 className="text-xl font-display font-bold mb-2">无效的视频 ID</h2>
          <p className="text-muted-foreground mb-4">无法找到该视频</p>
          <Link to="/" className="btn-primary inline-flex items-center gap-2">
            <ArrowLeft className="h-4 w-4" />
            返回首页
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-[60vh] flex items-center justify-center">
      <div className="text-center max-w-md">
        <div className="w-20 h-20 rounded-full bg-green-100 flex items-center justify-center mx-auto mb-6">
          <CheckCircle className="h-10 w-10 text-green-500" />
        </div>
        <h2 className="text-2xl font-display font-bold mb-2">视频已就绪！</h2>
        <p className="text-muted-foreground mb-6">
          您的视频已成功下载
        </p>

        <div className="flex flex-col items-center gap-4">
          <div className="p-6 bg-secondary rounded-xl w-full">
            <FileVideo className="h-12 w-12 text-red-500 mx-auto mb-3" />
            <p className="font-medium">视频 ID: {videoId.slice(0, 8)}...</p>
          </div>

          <Link to="/" className="btn-primary inline-flex items-center gap-2">
            <Download className="h-4 w-4" />
            查看全部下载
          </Link>
        </div>
      </div>
    </div>
  );
}
