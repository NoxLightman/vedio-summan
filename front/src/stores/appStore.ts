import { create } from 'zustand';
import type { Video, Job, Summary } from '../types';
import { videosApi } from '../api/videos';
import { jobsApi } from '../api/jobs';
import { summariesApi } from '../api/summaries';

interface AppState {
  // Videos
  videos: Video[];
  currentVideo: Video | null;

  // Jobs
  currentJob: Job | null;

  // Summary
  currentSummary: Summary | null;

  // UI State
  isLoading: boolean;
  error: string | null;

  // Actions
  uploadVideo: (file: File, title?: string, quality?: string) => Promise<string>;
  submitVideoUrl: (url: string, title?: string, quality?: string) => Promise<{ video_id: string; job_id: string }>;
  fetchVideos: () => Promise<void>;
  fetchJobStatus: (jobId: string) => Promise<void>;
  fetchSummary: (videoId: string) => Promise<void>;
  clearError: () => void;
  setCurrentVideo: (video: Video | null) => void;
}

export const useAppStore = create<AppState>((set, get) => ({
  // Initial state
  videos: [],
  currentVideo: null,
  currentJob: null,
  currentSummary: null,
  isLoading: false,
  error: null,

  // Upload video
  uploadVideo: async (file: File, title?: string, quality?: string) => {
    set({ isLoading: true, error: null });
    try {
      const response = await videosApi.uploadVideo(file, title, quality);
      set({ isLoading: false });
      // Refresh videos list
      await get().fetchVideos();
      return response.job_id;
    } catch (error: any) {
      set({
        isLoading: false,
        error: error.response?.data?.detail || 'Upload failed',
      });
      throw error;
    }
  },

  // Submit video URL
  submitVideoUrl: async (url: string, title?: string, quality?: string) => {
    set({ isLoading: true, error: null });
    try {
      const response = await videosApi.submitVideoUrl(url, title, quality);
      set({ isLoading: false });
      // Refresh videos list
      await get().fetchVideos();
      return { video_id: response.video_id, job_id: response.job_id };
    } catch (error: any) {
      set({
        isLoading: false,
        error: error.response?.data?.detail || 'URL submission failed',
      });
      throw error;
    }
  },

  // Fetch videos list
  fetchVideos: async () => {
    try {
      const response = await videosApi.listVideos();
      set({ videos: response.videos });
    } catch (error: any) {
      set({
        error: error.response?.data?.detail || 'Failed to fetch videos',
      });
    }
  },

  // Fetch job status
  fetchJobStatus: async (jobId: string) => {
    try {
      const job = await jobsApi.getJobStatus(jobId);
      set({ currentJob: job });
    } catch (error: any) {
      set({
        error: error.response?.data?.detail || 'Failed to fetch job status',
      });
    }
  },

  // Fetch summary
  fetchSummary: async (videoId: string) => {
    set({ isLoading: true, error: null });
    try {
      const summary = await summariesApi.getSummary(videoId);
      set({ currentSummary: summary, isLoading: false });
    } catch (error: any) {
      set({
        isLoading: false,
        error: error.response?.data?.detail || 'Failed to fetch summary',
      });
    }
  },

  // Clear error
  clearError: () => set({ error: null }),

  // Set current video
  setCurrentVideo: (video: Video | null) => set({ currentVideo: video }),
}));
