import { apiClient } from './client';
import type {
  Video,
  VideoListResponse,
  UploadResponse,
  UrlSubmitResponse,
} from '../types';

export const videosApi = {
  // Upload a local video file
  async uploadVideo(
    file: File,
    title?: string,
    quality?: string
  ): Promise<UploadResponse> {
    const formData = new FormData();
    formData.append('file', file);
    if (title) {
      formData.append('title', title);
    }
    if (quality) {
      formData.append('quality', quality);
    }

    const response = await apiClient.post<UploadResponse>(
      '/videos/upload',
      formData,
      {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      }
    );
    return response.data;
  },

  // Submit a video URL for processing
  async submitVideoUrl(
    url: string,
    title?: string,
    quality?: string
  ): Promise<UrlSubmitResponse> {
    const formData = new FormData();
    formData.append('url', url);
    if (title) {
      formData.append('title', title);
    }
    if (quality) {
      formData.append('quality', quality);
    }

    const response = await apiClient.post<UrlSubmitResponse>(
      '/videos/url',
      formData,
      {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      }
    );
    return response.data;
  },

  // List all videos
  async listVideos(
    skip = 0,
    limit = 20
  ): Promise<VideoListResponse> {
    const response = await apiClient.get<VideoListResponse>(
      '/videos',
      {
        params: { skip, limit },
      }
    );
    return response.data;
  },

  // Get video details
  async getVideo(videoId: string): Promise<Video> {
    const response = await apiClient.get<Video>(`/videos/${videoId}`);
    return response.data;
  },

  // Delete a video
  async deleteVideo(videoId: string): Promise<void> {
    await apiClient.delete(`/videos/${videoId}`);
  },
};
