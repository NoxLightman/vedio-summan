import { apiClient } from './client';
import type { Summary } from '../types';

export const summariesApi = {
  // Get summary for a video
  async getSummary(videoId: string): Promise<Summary> {
    const response = await apiClient.get<Summary>(
      `/summaries/${videoId}`
    );
    return response.data;
  },
};
