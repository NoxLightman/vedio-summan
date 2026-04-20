import { useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { CheckCircle, XCircle, Loader2, Clock, Download, FileAudio, Mic, Brain, Save } from 'lucide-react';
import { useAppStore } from '../../stores/appStore';
import { jobsApi } from '../../api/jobs';
import { getJobStatusText } from '../../utils/formatters';
import type { Job } from '../../types';

interface JobStatusProps {
  jobId: string;
}

const STEP_ICONS = {
  queued: Clock,
  downloading: Download,
  extracting_audio: FileAudio,
  transcribing: Mic,
  summarizing: Brain,
  storing: Save,
  completed: CheckCircle,
  failed: XCircle,
};

const STEPS = ['queued', 'downloading', 'extracting_audio', 'transcribing', 'summarizing', 'storing'];

export default function JobStatus({ jobId }: JobStatusProps) {
  const navigate = useNavigate();
  const { fetchVideos } = useAppStore();
  const [job, setJob] = useState<Job | null>(null);
  const [error, setError] = useState<string | null>(null);
  const cleanupRef = useRef<(() => void) | null>(null);

  useEffect(() => {
    // Poll for initial job status
    const fetchJob = async () => {
      try {
        const jobData = await jobsApi.getJobStatus(jobId);
        setJob(jobData);
        setError(null);

        // If completed or failed, redirect appropriately
        if (jobData.status === 'completed') {
          await fetchVideos();
          setTimeout(() => navigate(`/summary/${jobData.video_id}`), 1500);
        } else if (jobData.status === 'failed') {
          setError(jobData.error_message || 'Processing failed');
        }
      } catch (err) {
        setError('Failed to fetch job status');
      }
    };

    fetchJob();

    // Set up SSE stream for real-time updates
    cleanupRef.current = jobsApi.streamJobStatus(
      jobId,
      (data) => {
        setJob(data);
        if (data.status === 'completed') {
          fetchVideos();
          setTimeout(() => navigate(`/summary/${data.video_id}`), 1500);
        } else if (data.status === 'failed') {
          setError((data as any).error || data.error_message || 'Processing failed');
        }
      },
      (err) => {
        console.error('SSE error:', err);
      }
    );

    return () => {
      cleanupRef.current?.();
    };
  }, [jobId]);

  if (!job) {
    return (
      <div className="flex items-center justify-center p-8">
        <Loader2 className="h-8 w-8 animate-spin text-primary" />
      </div>
    );
  }

  const currentStepIndex = STEPS.indexOf(job.status);
  const Icon = STEP_ICONS[job.status] || Clock;

  return (
    <div className="bg-card rounded-lg border p-6">
      <div className="flex items-center gap-3 mb-6">
        <Icon className={`h-6 w-6 ${job.status === 'failed' ? 'text-destructive' : 'text-primary'}`} />
        <div>
          <h2 className="text-lg font-semibold">{getJobStatusText(job.status)}</h2>
          {job.current_step && job.status !== 'completed' && job.status !== 'failed' && (
            <p className="text-sm text-muted-foreground">{job.current_step}</p>
          )}
        </div>
      </div>

      {/* Progress bar */}
      {job.status !== 'completed' && job.status !== 'failed' && (
        <div className="mb-6">
          <div className="h-2 bg-muted rounded-full overflow-hidden">
            <div
              className="h-full bg-primary transition-all duration-500"
              style={{ width: `${job.progress}%` }}
            />
          </div>
          <p className="text-sm text-muted-foreground mt-2 text-right">{job.progress}%</p>
        </div>
      )}

      {/* Step indicator */}
      {job.status !== 'completed' && job.status !== 'failed' && (
        <div className="flex items-center justify-between mb-6">
          {STEPS.map((step, index) => {
            const StepIcon = (STEP_ICONS as Record<string, typeof Clock>)[step] || Clock;
            const isCompleted = index < currentStepIndex;
            const isCurrent = index === currentStepIndex;

            return (
              <div key={step} className="flex flex-col items-center">
                <div
                  className={`w-10 h-10 rounded-full flex items-center justify-center ${
                    isCompleted
                      ? 'bg-primary text-primary-foreground'
                      : isCurrent
                      ? 'bg-primary/20 text-primary ring-2 ring-primary'
                      : 'bg-muted text-muted-foreground'
                  }`}
                >
                  <StepIcon className="h-5 w-5" />
                </div>
                <span className="text-xs mt-1 text-muted-foreground hidden sm:block">
                  {step.replace(/_/g, ' ')}
                </span>
              </div>
            );
          })}
        </div>
      )}

      {/* Error message */}
      {error && (
        <div className="bg-destructive/10 text-destructive rounded-lg p-4">
          <p className="font-medium">Error</p>
          <p className="text-sm">{error}</p>
        </div>
      )}

      {/* Success message */}
      {job.status === 'completed' && (
        <div className="bg-green-500/10 text-green-600 rounded-lg p-4">
          <p className="font-medium">Processing completed!</p>
          <p className="text-sm">Redirecting to summary...</p>
        </div>
      )}

      {/* Job info */}
      <div className="mt-6 text-sm text-muted-foreground">
        <p>Job ID: {job.id}</p>
        <p>Video ID: {job.video_id}</p>
      </div>
    </div>
  );
}
