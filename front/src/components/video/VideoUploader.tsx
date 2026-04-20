import { useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { Upload, FileVideo, X, Loader2, Cloud } from 'lucide-react';
import { useAppStore } from '../../stores/appStore';

const ALLOWED_TYPES = ['video/mp4', 'video/avi', 'video/quicktime', 'video/x-matroska', 'video/webm'];
const MAX_SIZE = 2 * 1024 * 1024 * 1024;

const QUALITY_OPTIONS = [
  { value: 'best', label: '最佳', desc: '1080p+' },
  { value: '1080p', label: '1080p', desc: '全高清' },
  { value: '720p', label: '720p', desc: '高清' },
  { value: '480p', label: '480p', desc: '标清' },
  { value: '360p', label: '360p', desc: '省流' },
  { value: 'audio', label: '音频', desc: 'MP3' },
];

export default function VideoUploader() {
  const [file, setFile] = useState<File | null>(null);
  const [title, setTitle] = useState('');
  const [quality, setQuality] = useState('best');
  const [isDragging, setIsDragging] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const { uploadVideo, isLoading } = useAppStore();
  const navigate = useNavigate();

  const validateFile = (file: File): string | null => {
    if (!ALLOWED_TYPES.includes(file.type)) {
      return 'Invalid file type. Please upload MP4, AVI, MOV, MKV, or WebM.';
    }
    if (file.size > MAX_SIZE) {
      return 'File too large. Maximum size is 2GB.';
    }
    return null;
  };

  const handleFile = useCallback((selectedFile: File) => {
    const validationError = validateFile(selectedFile);
    if (validationError) {
      setError(validationError);
      return;
    }
    setError(null);
    setFile(selectedFile);
    if (!title) {
      setTitle(selectedFile.name.replace(/\.[^/.]+$/, ''));
    }
  }, [title]);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    const droppedFile = e.dataTransfer.files[0];
    if (droppedFile) {
      handleFile(droppedFile);
    }
  }, [handleFile]);

  const handleFileInput = (e: React.ChangeEvent<HTMLInputElement>) => {
    const selectedFile = e.target.files?.[0];
    if (selectedFile) {
      handleFile(selectedFile);
    }
  };

  const handleUpload = async () => {
    if (!file) return;

    try {
      const jobId = await uploadVideo(file, title || undefined, quality);
      navigate(`/processing/${jobId}`);
    } catch (err) {
      // Error handled by store
    }
  };

  const handleCancel = () => {
    setFile(null);
    setTitle('');
    setError(null);
  };

  return (
    <div className="card-premium p-6 relative overflow-hidden">
      {/* Decorative corner */}
      <div className="absolute top-0 right-0 w-32 h-32 bg-gradient-red opacity-5 rounded-full -translate-y-1/2 translate-x-1/2" />

      <div className="relative">
        <div className="flex items-center gap-3 mb-5">
          <div className="w-10 h-10 rounded-xl bg-gradient-red flex items-center justify-center">
            <Cloud className="h-5 w-5 text-white" />
          </div>
          <div>
            <h2 className="font-display font-semibold text-lg">上传文件</h2>
            <p className="text-sm text-muted-foreground">从本地设备选择</p>
          </div>
        </div>

        {!file ? (
          <div
            className={`border-2 border-dashed rounded-2xl p-8 text-center transition-all duration-300 ${
              isDragging
                ? 'border-red-400 bg-red-50'
                : 'border-gray-200 hover:border-red-300 hover:bg-gray-50'
            }`}
            onDragOver={(e) => {
              e.preventDefault();
              setIsDragging(true);
            }}
            onDragLeave={() => setIsDragging(false)}
            onDrop={handleDrop}
          >
            <input
              type="file"
              accept="video/*"
              onChange={handleFileInput}
              className="hidden"
              id="video-upload"
            />
            <label htmlFor="video-upload" className="cursor-pointer flex flex-col items-center gap-4">
              <div className={`w-16 h-16 rounded-2xl flex items-center justify-center transition-colors ${
                isDragging ? 'bg-red-100' : 'bg-gray-100'
              }`}>
                <Upload className={`h-8 w-8 ${isDragging ? 'text-red-500' : 'text-gray-400'}`} />
              </div>
              <div>
                <p className="font-medium text-foreground">
                  拖拽视频到这里
                </p>
                <p className="text-sm text-muted-foreground mt-1">
                  或点击浏览文件
                </p>
              </div>
              <span className="text-xs text-muted-foreground bg-secondary px-3 py-1 rounded-full">
                MP4, AVI, MOV, MKV, WebM (max 2GB)
              </span>
            </label>
          </div>
        ) : (
          <div className="space-y-4">
            <div className="flex items-center gap-4 p-4 bg-secondary rounded-xl">
              <div className="w-14 h-14 rounded-xl bg-white flex items-center justify-center shadow-sm">
                <FileVideo className="h-7 w-7 text-red-500" />
              </div>
              <div className="flex-1 min-w-0">
                <p className="font-medium truncate">{file.name}</p>
                <p className="text-sm text-muted-foreground">
                  {(file.size / (1024 * 1024)).toFixed(1)} MB
                </p>
              </div>
              <button
                onClick={handleCancel}
                className="p-2 hover:bg-gray-200 rounded-full transition-colors"
                disabled={isLoading}
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            <div>
              <label className="block text-sm font-medium mb-2">
                标题
              </label>
              <input
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="为视频取个名字"
                className="input-premium pl-4 pr-4 py-3"
                disabled={isLoading}
              />
            </div>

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

            {error && (
              <p className="text-sm text-destructive">{error}</p>
            )}

            <button
              onClick={handleUpload}
              disabled={isLoading || !file}
              className="btn-primary w-full flex items-center justify-center gap-2"
            >
              {isLoading ? (
                <>
                  <Loader2 className="h-5 w-5 animate-spin" />
                  上传中...
                </>
              ) : (
                <>
                  <Upload className="h-5 w-5" />
                  上传并下载
                </>
              )}
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
