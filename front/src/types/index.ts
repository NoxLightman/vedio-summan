// Video types
export interface Video {
  id: string;
  title: string;
  source_type: 'upload' | 'url';
  source_url?: string;
  file_path?: string;
  duration?: number;
  file_size?: number;
  status: 'processing' | 'completed' | 'failed';
  error_message?: string;
  created_at: string;
  updated_at: string;
}

// Job types
export interface Job {
  id: string;
  video_id: string;
  status: JobStatus;
  progress: number;
  current_step?: string;
  error_message?: string;
  started_at?: string;
  completed_at?: string;
  created_at: string;
}

export type JobStatus =
  | 'queued'
  | 'downloading'
  | 'extracting_audio'
  | 'transcribing'
  | 'summarizing'
  | 'storing'
  | 'completed'
  | 'failed';

// Chapter types
export interface Chapter {
  id: string;
  title: string;
  start_time: number;
  end_time: number;
  summary?: string;
  key_points: string[];
  order_index: number;
}

// Summary types
export interface Summary {
  video_id: string;
  title: string;
  duration?: number;
  overall_summary: string;
  chapters: Chapter[];
  created_at: string;
}

// API Response types
export interface UploadResponse {
  video_id: string;
  job_id: string;
  status: string;
  message: string;
}

export interface UrlSubmitResponse {
  video_id: string;
  job_id: string;
  status: string;
  message: string;
}

export interface VideoListResponse {
  videos: Video[];
  total: number;
}
