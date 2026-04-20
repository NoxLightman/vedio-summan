/**
 * Format seconds to MM:SS or HH:MM:SS
 */
export function formatTime(seconds: number): string {
  if (!seconds && seconds !== 0) return '--:--';

  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const secs = Math.floor(seconds % 60);

  if (hours > 0) {
    return `${hours}:${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
  }
  return `${minutes}:${secs.toString().padStart(2, '0')}`;
}

/**
 * Format bytes to human readable string
 */
export function formatFileSize(bytes: number): string {
  if (!bytes) return '--';

  const units = ['B', 'KB', 'MB', 'GB'];
  let unitIndex = 0;
  let size = bytes;

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024;
    unitIndex++;
  }

  return `${size.toFixed(1)} ${units[unitIndex]}`;
}

/**
 * Format date to relative time or local string
 */
export function formatDate(dateString: string): string {
  const date = new Date(dateString);
  const now = new Date();
  const diffMs = now.getTime() - date.getTime();
  const diffMins = Math.floor(diffMs / 60000);
  const diffHours = Math.floor(diffMs / 3600000);
  const diffDays = Math.floor(diffMs / 86400000);

  if (diffMins < 1) return 'Just now';
  if (diffMins < 60) return `${diffMins}m ago`;
  if (diffHours < 24) return `${diffHours}h ago`;
  if (diffDays < 7) return `${diffDays}d ago`;

  return date.toLocaleDateString();
}

/**
 * Get job status display text
 */
export function getJobStatusText(status: string): string {
  const statusMap: Record<string, string> = {
    queued: 'Queued',
    downloading: 'Downloading video...',
    extracting_audio: 'Extracting audio...',
    transcribing: 'Transcribing with Whisper...',
    summarizing: 'Generating summary with GPT...',
    storing: 'Saving results...',
    completed: 'Completed',
    failed: 'Failed',
  };

  return statusMap[status] || status;
}

/**
 * Detect video platform from URL
 */
export function detectPlatform(url: string): string {
  if (url.includes('youtube.com') || url.includes('youtu.be')) {
    return 'YouTube';
  }
  if (url.includes('bilibili.com')) {
    return 'Bilibili';
  }
  if (url.includes('weibo.com') || url.includes('video.weibo.com') || url.includes('t.cn/')) {
    return 'Weibo';
  }
  if (url.includes('vimeo.com')) {
    return 'Vimeo';
  }
  if (url.includes('douyin.com')) {
    return 'Douyin';
  }
  if (url.includes('kuaishou.com') || url.includes('ksurl')) {
    return 'Kuaishou';
  }
  if (url.includes('twitter.com') || url.includes('x.com')) {
    return 'Twitter';
  }
  if (url.includes('instagram.com')) {
    return 'Instagram';
  }
  if (url.includes('tiktok.com')) {
    return 'TikTok';
  }
  return 'Unknown';
}

/**
 * Get proxied thumbnail URL to avoid CORS issues
 */
export function getThumbnailProxyUrl(thumbnailUrl: string): string {
  if (!thumbnailUrl) return '';
  // If it's already a data URL or blob, return as-is
  if (thumbnailUrl.startsWith('data:') || thumbnailUrl.startsWith('blob:')) {
    return thumbnailUrl;
  }
  // YouTube/Bilibili thumbnails are public and support CORS, return direct URL
  // This avoids proxy issues when YouTube is blocked in certain regions
  if (thumbnailUrl.includes('ytimg.com') || thumbnailUrl.includes('bilibili.com')) {
    return thumbnailUrl;
  }
  // Use backend proxy for other URLs
  return `/api/v1/videos/proxy/thumbnail?url=${encodeURIComponent(thumbnailUrl)}`;
}
