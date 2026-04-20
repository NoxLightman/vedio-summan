import { apiClient } from './client';
import type { Job } from '../types';

export const jobsApi = {
  // Get job status
  async getJobStatus(jobId: string): Promise<Job> {
    const response = await apiClient.get<Job>(`/jobs/${jobId}`);
    return response.data;
  },

  // Stream job status updates (SSE)
  streamJobStatus(
    jobId: string,
    onMessage: (data: Job) => void,
    onError?: (error: Error) => void
  ): () => void {
    const eventSource = new EventSource(
      `${apiClient.defaults.baseURL}/jobs/${jobId}/stream`
    );

    eventSource.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        if (data.error) {
          onError?.(new Error(data.error));
        } else {
          onMessage(data as Job);
        }
      } catch (e) {
        onError?.(e as Error);
      }
    };

    eventSource.onerror = () => {
      onError?.(new Error('SSE connection error'));
      eventSource.close();
    };

    // Return cleanup function
    return () => {
      eventSource.close();
    };
  },
};
