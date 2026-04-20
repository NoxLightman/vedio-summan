import { useEffect, useState } from 'react';
import { ChevronDown, ChevronUp, Copy, Check, Clock, Play } from 'lucide-react';
import { useAppStore } from '../../stores/appStore';
import { formatTime } from '../../utils/formatters';
import type { Chapter } from '../../types';

interface SummaryViewerProps {
  videoId: string;
}

export default function SummaryViewer({ videoId }: SummaryViewerProps) {
  const { fetchSummary, currentSummary, isLoading, error } = useAppStore();
  const [expandedChapters, setExpandedChapters] = useState<Set<string>>(new Set());
  const [copiedId, setCopiedId] = useState<string | null>(null);

  useEffect(() => {
    fetchSummary(videoId);
  }, [videoId]);

  const toggleChapter = (chapterId: string) => {
    const newExpanded = new Set(expandedChapters);
    if (newExpanded.has(chapterId)) {
      newExpanded.delete(chapterId);
    } else {
      newExpanded.add(chapterId);
    }
    setExpandedChapters(newExpanded);
  };

  const copyToClipboard = async (text: string, id: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopiedId(id);
      setTimeout(() => setCopiedId(null), 2000);
    } catch (err) {
      console.error('Failed to copy:', err);
    }
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center p-8">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-destructive/10 text-destructive rounded-lg p-4">
        <p className="font-medium">Error loading summary</p>
        <p className="text-sm">{error}</p>
      </div>
    );
  }

  if (!currentSummary) {
    return (
      <div className="text-center p-8 text-muted-foreground">
        <p>No summary available</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Video Info */}
      <div className="bg-card rounded-lg border p-6">
        <h1 className="text-2xl font-bold mb-2">{currentSummary.title}</h1>
        {currentSummary.duration && (
          <p className="text-muted-foreground flex items-center gap-2">
            <Clock className="h-4 w-4" />
            Duration: {formatTime(currentSummary.duration)}
          </p>
        )}
      </div>

      {/* Overall Summary */}
      <div className="bg-card rounded-lg border p-6">
        <h2 className="text-lg font-semibold mb-4">Overall Summary</h2>
        <div className="flex gap-2">
          <p className="text-muted-foreground leading-relaxed flex-1">
            {currentSummary.overall_summary}
          </p>
          <button
            onClick={() => copyToClipboard(currentSummary.overall_summary, 'overall')}
            className="p-2 hover:bg-muted rounded-full"
          >
            {copiedId === 'overall' ? (
              <Check className="h-4 w-4 text-green-500" />
            ) : (
              <Copy className="h-4 w-4" />
            )}
          </button>
        </div>
      </div>

      {/* Chapters */}
      <div className="space-y-4">
        <h2 className="text-lg font-semibold">Chapters</h2>
        {currentSummary.chapters.map((chapter) => (
          <ChapterCard
            key={chapter.id}
            chapter={chapter}
            isExpanded={expandedChapters.has(chapter.id)}
            onToggle={() => toggleChapter(chapter.id)}
            onCopy={copyToClipboard}
            copiedId={copiedId}
          />
        ))}
      </div>
    </div>
  );
}

interface ChapterCardProps {
  chapter: Chapter;
  isExpanded: boolean;
  onToggle: () => void;
  onCopy: (text: string, id: string) => void;
  copiedId: string | null;
}

function ChapterCard({ chapter, isExpanded, onToggle, onCopy, copiedId }: ChapterCardProps) {
  return (
    <div className="bg-card rounded-lg border overflow-hidden">
      {/* Chapter Header */}
      <button
        onClick={onToggle}
        className="w-full flex items-center gap-4 p-4 text-left hover:bg-muted/50 transition-colors"
      >
        {/* Timestamp badge */}
        <div className="flex items-center gap-1 px-2 py-1 bg-primary/10 text-primary rounded text-sm font-mono">
          <Play className="h-3 w-3" />
          {formatTime(chapter.start_time)}
        </div>

        {/* Title */}
        <div className="flex-1">
          <h3 className="font-medium">{chapter.title}</h3>
          <p className="text-sm text-muted-foreground">
            {formatTime(chapter.start_time)} - {formatTime(chapter.end_time)}
          </p>
        </div>

        {/* Expand/Collapse */}
        {isExpanded ? (
          <ChevronUp className="h-5 w-5 text-muted-foreground" />
        ) : (
          <ChevronDown className="h-5 w-5 text-muted-foreground" />
        )}
      </button>

      {/* Chapter Content */}
      {isExpanded && (
        <div className="px-4 pb-4 border-t pt-4">
          {/* Summary */}
          {chapter.summary && (
            <div className="mb-4">
              <div className="flex items-center justify-between mb-2">
                <h4 className="text-sm font-medium text-muted-foreground">Summary</h4>
                <button
                  onClick={() => onCopy(chapter.summary!, `summary-${chapter.id}`)}
                  className="p-1 hover:bg-muted rounded"
                >
                  {copiedId === `summary-${chapter.id}` ? (
                    <Check className="h-3 w-3 text-green-500" />
                  ) : (
                    <Copy className="h-3 w-3" />
                  )}
                </button>
              </div>
              <p className="text-sm leading-relaxed">{chapter.summary}</p>
            </div>
          )}

          {/* Key Points */}
          {chapter.key_points && chapter.key_points.length > 0 && (
            <div>
              <h4 className="text-sm font-medium text-muted-foreground mb-2">Key Points</h4>
              <ul className="space-y-2">
                {chapter.key_points.map((point, index) => (
                  <li key={index} className="group flex items-start gap-2 text-sm">
                    <span className="text-primary font-medium">•</span>
                    <span className="flex-1">{point}</span>
                    <button
                      onClick={() => onCopy(point, `point-${chapter.id}-${index}`)}
                      className="p-1 hover:bg-muted rounded opacity-0 group-hover:opacity-100 transition-opacity"
                    >
                      {copiedId === `point-${chapter.id}-${index}` ? (
                        <Check className="h-3 w-3 text-green-500" />
                      ) : (
                        <Copy className="h-3 w-3" />
                      )}
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
